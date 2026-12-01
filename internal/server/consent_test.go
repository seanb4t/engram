// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"pgregory.net/rapid"
)

func testConsentSigner(tb testing.TB, now func() time.Time) *consentSigner {
	tb.Helper()
	s, err := newConsentSigner([]byte("0123456789abcdef0123456789abcdef"), now)
	if err != nil {
		tb.Fatalf("newConsentSigner: %v", err)
	}
	return s
}

func TestPropertyConsentRequestState(t *testing.T) {
	binding := rapid.Custom(func(t *rapid.T) consentBinding {
		return consentBinding{
			Tool:     rapid.SampledFrom([]string{"archive_memory", "restore_memory", "delete_memory", "delete_all"}).Draw(t, "tool"),
			Owner:    rapid.SampledFrom([]string{"", "alice", "bob"}).Draw(t, "owner"),
			ArgsHash: rapid.SampledFrom([]string{"h1", "h2", "h3"}).Draw(t, "argsHash"),
			Targets:  rapid.SampledFrom([]string{"t1", "t2"}).Draw(t, "targets"),
		}
	})
	t.Run("binding and expiry", func(t *testing.T) { rapid.Check(t, checkConsentBindingAndExpiry(binding)) })
	t.Run("distinct id lists hash differently", func(t *testing.T) { rapid.Check(t, checkConsentArgsHash) })
}

func checkConsentBindingAndExpiry(binding *rapid.Generator[consentBinding]) func(*rapid.T) {
	return func(t *rapid.T) {
		now := time.Unix(rapid.Int64Range(0, 1<<40).Draw(t, "issuedAt"), 0).UTC()
		clock := now
		s, err := newConsentSigner([]byte("0123456789abcdef0123456789abcdef"), func() time.Time { return clock })
		if err != nil {
			t.Fatalf("newConsentSigner: %v", err)
		}
		issued := binding.Draw(t, "issued")
		// Half the draws present the issued binding, the rest change one field.
		presented := issued
		switch rapid.SampledFrom([]string{"same", "same", "same", "same", "tool", "owner", "args", "targets"}).Draw(t, "change") {
		case "tool":
			presented.Tool += "x"
		case "owner":
			presented.Owner += "x"
		case "args":
			presented.ArgsHash += "x"
		case "targets":
			presented.Targets += "x"
		}
		requestID, state, err := s.issue(issued)
		if err != nil {
			t.Fatalf("issue: %v", err)
		}
		age := rapid.OneOf(
			rapid.SampledFrom([]time.Duration{0, consentStateTTL - 1, consentStateTTL, consentStateTTL + 1}),
			rapid.Custom(func(t *rapid.T) time.Duration {
				return time.Duration(rapid.Int64Range(0, int64(2*consentStateTTL)).Draw(t, "ns"))
			}),
		).Draw(t, "age")
		clock = now.Add(age)

		gotID, got := s.verify(state, presented)
		want := consentStateInvalid
		if issued == presented {
			want = consentStateValid
			if age >= consentStateTTL {
				want = consentStateExpired
			}
		}
		if got != want {
			t.Fatalf("verify(%+v issued %+v, age %v) = %v, want %v", presented, issued, age, got, want)
		}
		if got != consentStateInvalid && gotID != requestID {
			t.Fatalf("verify returned request id %q, issued %q", gotID, requestID)
		}
	}
}

func checkConsentArgsHash(t *rapid.T) {
	ids := rapid.SliceOfN(rapid.String(), 0, 4)
	a, b := ids.Draw(t, "a"), ids.Draw(t, "b")
	ha, err := consentHash(archiveArgs{IDs: a})
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	hb, err := consentHash(archiveArgs{IDs: b})
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !slices.Equal(a, b) && ha == hb {
		t.Fatalf("distinct id lists %q and %q share hash %s", a, b, ha)
	}
}

// trailingBitTwin returns a different string that a lenient base64 decoder
// maps to the same bytes as state, or "" if state has no spare trailing bits.
func trailingBitTwin(state string) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	want, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil {
		return ""
	}
	for _, c := range alphabet {
		twin := state[:len(state)-1] + string(c)
		got, err := base64.RawURLEncoding.DecodeString(twin)
		if twin != state && err == nil && slices.Equal(got, want) {
			return twin
		}
	}
	return ""
}

func FuzzConsentRequestState(f *testing.F) {
	now := time.Unix(1_000_000, 0).UTC()
	s := testConsentSigner(f, func() time.Time { return now })
	// The state is built by hand, with a fixed request id: every fuzz worker
	// process runs this setup, and they must all agree on the genuine string.
	binding := consentBinding{Tool: "delete_all", Owner: "alice", ArgsHash: "h"}
	sign := func() string {
		payload, err := json.Marshal(consentState{consentBinding: binding, Request: "consent-fixed", Expires: now.Add(consentStateTTL).UnixNano()})
		if err != nil {
			f.Fatalf("marshal: %v", err)
		}
		return base64.RawURLEncoding.EncodeToString(append(payload, s.tag(payload)...))
	}
	state := sign()
	// Pad the tool name until the encoding has spare trailing bits to flip.
	for trailingBitTwin(state) == "" {
		binding.Tool += "x"
		state = sign()
	}
	f.Add(state)
	f.Add(trailingBitTwin(state))
	f.Add(state + "\n")
	f.Add(state[:len(state)/2] + "\r\n" + state[len(state)/2:])
	f.Add("")
	f.Add("!!!!")
	f.Fuzz(func(t *testing.T, in string) {
		_, got := s.verify(in, binding)
		if in != state && got != consentStateInvalid {
			t.Fatalf("mutated state verified: %q", in)
		}
		if in == state && got != consentStateValid {
			t.Fatalf("genuine state rejected: %v", got)
		}
	})
}

// A state whose signed payload was edited, with the tag left as it was, never
// verifies: only the tag stands between a client and a forged consent.
func TestConsentRejectsEditedPayload(t *testing.T) {
	now := time.Unix(1_000_000, 0).UTC()
	s := testConsentSigner(t, func() time.Time { return now })
	binding := consentBinding{Tool: "delete_memory", Owner: "alice", ArgsHash: "a", Targets: "t"}
	_, state, err := s.issue(binding)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	payload, tag := raw[:len(raw)-sha256.Size], raw[len(raw)-sha256.Size:]
	var st consentState
	if err := json.Unmarshal(payload, &st); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for name, edit := range map[string]func(*consentState){
		"targets": func(st *consentState) { st.Targets = "other" },
		"expires": func(st *consentState) { st.Expires += int64(time.Hour) },
	} {
		edited := st
		edit(&edited)
		body, err := json.Marshal(edited)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		forged := base64.RawURLEncoding.EncodeToString(append(body, tag...))
		if _, got := s.verify(forged, edited.consentBinding); got != consentStateInvalid {
			t.Errorf("edited %s verified: %v", name, got)
		}
	}
}

// Each part of a call changes its binding, and id order does not.
func TestConsentCallBinding(t *testing.T) {
	base := consentCall{tool: "archive_memory", owner: "alice", args: archiveArgs{IDs: []string{"a"}}, targets: []string{"1", "2"}}
	of := func(c consentCall) consentBinding {
		b, err := c.binding()
		if err != nil {
			t.Fatalf("binding: %v", err)
		}
		return b
	}
	for name, change := range map[string]func(*consentCall){
		"tool":    func(c *consentCall) { c.tool = "restore_memory" },
		"owner":   func(c *consentCall) { c.owner = "bob" },
		"args":    func(c *consentCall) { c.args = archiveArgs{IDs: []string{"a", "b"}} },
		"targets": func(c *consentCall) { c.targets = []string{"1"} },
	} {
		changed := base
		change(&changed)
		if of(changed) == of(base) {
			t.Errorf("changing the %s keeps the binding", name)
		}
	}
	reordered := base
	reordered.targets = []string{"2", "1"}
	if of(reordered) != of(base) {
		t.Error("target order changes the binding")
	}
}

func TestSupportsFormElicitation(t *testing.T) {
	form, url := &mcp.FormElicitationCapabilities{}, &mcp.URLElicitationCapabilities{}
	for name, tc := range map[string]struct {
		caps *mcp.ClientCapabilities
		want bool
	}{
		"no capabilities": {nil, false},
		"no elicitation":  {&mcp.ClientCapabilities{}, false},
		"empty object":    {&mcp.ClientCapabilities{Elicitation: &mcp.ElicitationCapabilities{}}, true},
		"form":            {&mcp.ClientCapabilities{Elicitation: &mcp.ElicitationCapabilities{Form: form}}, true},
		"url":             {&mcp.ClientCapabilities{Elicitation: &mcp.ElicitationCapabilities{URL: url}}, false},
		"form and url":    {&mcp.ClientCapabilities{Elicitation: &mcp.ElicitationCapabilities{Form: form, URL: url}}, true},
	} {
		if got := supportsFormElicitation(tc.caps); got != tc.want {
			t.Errorf("%s = %v, want %v", name, got, tc.want)
		}
	}
}
