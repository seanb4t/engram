// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"testing"
	"time"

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
		issued, presented := binding.Draw(t, "issued"), binding.Draw(t, "presented")
		requestID, state, err := s.issue(issued)
		if err != nil {
			t.Fatalf("issue: %v", err)
		}
		age := time.Duration(rapid.Int64Range(0, int64(2*consentStateTTL)).Draw(t, "age"))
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
