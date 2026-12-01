// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/seanb4t/engram/internal/store"
)

// gateStore records the writes the gated tools make, and can fail the reads
// the gate makes before them.
type gateStore struct {
	memStore
	resolveErr, previewErr error

	mu     sync.Mutex
	writes []string
}

func (g *gateStore) wrote(name string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.writes = append(g.writes, name)
}

func (g *gateStore) writeLog() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return strings.Join(g.writes, ",")
}

func (g *gateStore) ResolvePointID(ctx context.Context, id string) (string, error) {
	if g.resolveErr != nil {
		return "", g.resolveErr
	}
	return g.memStore.ResolvePointID(ctx, id)
}

func (g *gateStore) PreviewArchive(ctx context.Context, id string, subj store.Subject) (store.ArchiveResult, store.Memory, error) {
	if g.previewErr != nil {
		return store.ArchiveResult{}, store.Memory{}, g.previewErr
	}
	return g.memStore.PreviewArchive(ctx, id, subj)
}

func (g *gateStore) PreviewRestore(ctx context.Context, id string, subj store.Subject) (store.ArchiveResult, store.Memory, error) {
	if g.previewErr != nil {
		return store.ArchiveResult{}, store.Memory{}, g.previewErr
	}
	return g.memStore.PreviewRestore(ctx, id, subj)
}

func (g *gateStore) PreviewDelete(ctx context.Context, id string, subj store.Subject) (store.Memory, error) {
	if g.previewErr != nil {
		return store.Memory{}, g.previewErr
	}
	return g.memStore.PreviewDelete(ctx, id, subj)
}

func (g *gateStore) PreviewDeleteAll(ctx context.Context, scope string, subj store.Subject) ([]string, error) {
	if g.previewErr != nil {
		return nil, g.previewErr
	}
	return g.memStore.PreviewDeleteAll(ctx, scope, subj)
}

func (g *gateStore) ArchiveAs(ctx context.Context, id string, subj store.Subject) (store.ArchiveResult, error) {
	g.wrote("ArchiveAs")
	return g.memStore.ArchiveAs(ctx, id, subj)
}

func (g *gateStore) RestoreAs(ctx context.Context, id string, subj store.Subject) (store.ArchiveResult, error) {
	g.wrote("RestoreAs")
	return g.memStore.RestoreAs(ctx, id, subj)
}

func (g *gateStore) Delete(ctx context.Context, id string, subj store.Subject) error {
	g.wrote("Delete")
	return g.memStore.Delete(ctx, id, subj)
}

func (g *gateStore) DeleteAll(ctx context.Context, scope string, subj store.Subject) error {
	g.wrote("DeleteAll")
	return g.memStore.DeleteAll(ctx, scope, subj)
}

func (e *consentEnv) wrapStore() *gateStore {
	g := &gateStore{memStore: e.d.st}
	e.d.st = g
	return g
}

func gatedArgs(e *consentEnv, tool string, m store.Memory) map[string]any {
	switch tool {
	case "delete_memory":
		return map[string]any{"id": m.ID}
	case "delete_all":
		return map[string]any{"scope": e.scope}
	}
	return ids(m)
}

func answer(id, action string) mcp.InputResponseMap {
	return mcp.InputResponseMap{id: &mcp.ElicitResult{Action: action}}
}

// A call that would change nothing must not reach a write: a record that
// arrives after the preview would be changed with no form.
func TestConsentNothingToChangeNeverWrites(t *testing.T) {
	for _, tc := range []struct {
		tool string
		seed seedOpts
	}{
		{tool: "archive_memory", seed: seedOpts{owner: "alice", archived: true}},
		{tool: "restore_memory", seed: seedOpts{owner: "alice"}},
		{tool: "delete_memory", seed: seedOpts{owner: "bob"}},
		{tool: "delete_all", seed: seedOpts{owner: "bob"}},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			e := newConsentEnv(t)
			m := e.seed(t, tc.seed)
			g := e.wrapStore()
			c := e.connect(t, protocolCurrent, "alice")
			c.tool(t, tc.tool, gatedArgs(e, tc.tool, m))
			wantForms(t, c, 0)
			if got := g.writeLog(); got != "" {
				t.Errorf("writes = %s, want none", got)
			}
		})
	}
}

// A preview or resolve failure stops the call: no form is skipped and nothing
// is written.
func TestConsentReadFailureWritesNothing(t *testing.T) {
	boom := errors.New("qdrant unavailable")
	for _, tool := range []string{"archive_memory", "restore_memory", "delete_memory", "delete_all"} {
		for name, set := range map[string]func(*gateStore){
			"resolve": func(g *gateStore) { g.resolveErr = boom },
			"preview": func(g *gateStore) { g.previewErr = boom },
		} {
			if tool == "delete_all" && name == "resolve" {
				continue
			}
			t.Run(tool+" "+name, func(t *testing.T) {
				e := newConsentEnv(t)
				m := e.seed(t, seedOpts{owner: "alice", archived: tool == "restore_memory"})
				g := e.wrapStore()
				set(g)
				c := e.connect(t, protocolCurrent, "alice")
				res := c.tool(t, tool, gatedArgs(e, tool, m))
				if !res.IsError || !strings.Contains(resultText(res), "nothing changed") || !strings.Contains(resultText(res), boom.Error()) {
					t.Errorf("result isError=%v %q", res.IsError, resultText(res))
				}
				wantForms(t, c, 0)
				if got := g.writeLog(); got != "" {
					t.Errorf("writes = %s, want none", got)
				}
			})
		}
	}
}

// A refusal stops the call whatever else changed since the form.
func TestConsentRefusalIsAlwaysHonored(t *testing.T) {
	t.Run("Decline from a retry without the capability", func(t *testing.T) {
		e := newConsentEnv(t)
		m := e.seed(t, seedOpts{owner: "alice"})
		first := e.connect(t, protocolCurrent, "alice", manualRoundTrips).tool(t, "delete_memory", map[string]any{"id": m.ID})
		bare := e.connect(t, protocolCurrent, "alice", manualRoundTrips, func(o *mcp.ClientOptions) { o.ElicitationHandler = nil })
		res := bare.call(t, &mcp.CallToolParams{Name: "delete_memory", Arguments: map[string]any{"id": m.ID},
			RequestState: first.RequestState, InputResponses: answer(formID(t, first), "decline")})
		wantRefusal(t, res, "id")
		e.wantStates(t, "live", m)
	})

	for name, spoil := range map[string]func(t *testing.T, e *consentEnv){
		"Cancel after the form expired": func(_ *testing.T, e *consentEnv) { e.advance(consentStateTTL + time.Second) },
		"cancel after the set changed":  func(t *testing.T, e *consentEnv) { e.seed(t, seedOpts{owner: "alice"}) },
		"cancel after nothing remained": func(t *testing.T, e *consentEnv) {
			if err := e.st.DeleteAll(context.Background(), e.scope, store.Authenticated("alice")); err != nil {
				t.Fatalf("delete: %v", err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newConsentEnv(t)
			m := e.seed(t, seedOpts{owner: "alice"})
			c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
			args := map[string]any{"scope": e.scope}
			first := c.tool(t, "delete_all", args)
			spoil(t, e)
			before := e.state(t, m)
			res := c.call(t, &mcp.CallToolParams{Name: "delete_all", Arguments: args,
				RequestState: first.RequestState, InputResponses: answer(formID(t, first), "cancel")})
			wantRefusal(t, res, "scope")
			// The refused call deleted nothing that the spoil step had left.
			e.wantStates(t, before, m)
			if name != "cancel after nothing remained" && before != "live" {
				t.Errorf("the record was %s before the refusal", before)
			}
		})
	}

	t.Run("delete_memory after the record is gone", func(t *testing.T) {
		e := newConsentEnv(t)
		m := e.seed(t, seedOpts{owner: "alice"})
		c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
		args := map[string]any{"id": m.ID}
		first := c.tool(t, "delete_memory", args)
		if err := e.st.Delete(context.Background(), m.ID, store.Authenticated("alice")); err != nil {
			t.Fatalf("delete: %v", err)
		}
		res := c.call(t, &mcp.CallToolParams{Name: "delete_memory", Arguments: args,
			RequestState: first.RequestState, InputResponses: answer(formID(t, first), "decline")})
		wantRefusal(t, res, "id")
	})
}

// go-sdk treats every session that went through initialize as legacy, even one
// that asked for 2026-07-28: it must get a refusal, not a second form.
func TestConsentLegacyInitialize(t *testing.T) {
	t.Run("Legacy initialize that asks for the current version", legacyInitializeAskingCurrentVersion)
}

func legacyInitializeAskingCurrentVersion(t *testing.T) {
	e := newConsentEnv(t)
	named := e.seed(t, seedOpts{owner: "alice"})
	later := e.seed(t, seedOpts{owner: "alice", archived: true})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	ss, err := e.server.Connect(authedContext(t, "alice"), serverTransport, nil)
	if err != nil {
		t.Fatalf("server Connect: %v", err)
	}
	defer func() { _ = ss.Close() }()
	conn, err := clientTransport.Connect(ctx)
	if err != nil {
		t.Fatalf("client Connect: %v", err)
	}
	defer func() { _ = conn.Close() }()

	send := func(raw string) {
		msg, err := jsonrpc.DecodeMessage([]byte(raw))
		if err != nil {
			t.Fatalf("decode %s: %v", raw, err)
		}
		if err := conn.Write(ctx, msg); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	args, err := json.Marshal(ids(named, later))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{"elicitation":{}},"clientInfo":{"name":"raw","version":"1"}}}`)
	forms := 0
	for {
		msg, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		switch m := msg.(type) {
		case *jsonrpc.Request:
			if m.Method != "elicitation/create" {
				continue
			}
			forms++
			if forms > 1 {
				t.Fatal("the server asked a second time")
			}
			e.restore(t, later)
			if err := conn.Write(ctx, &jsonrpc.Response{ID: m.ID, Result: json.RawMessage(`{"action":"accept"}`)}); err != nil {
				t.Fatalf("answer: %v", err)
			}
		case *jsonrpc.Response:
			switch m.ID.Raw() {
			case int64(1):
				send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
				send(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"archive_memory","arguments":` + string(args) + `}}`)
			case int64(2):
				if !strings.Contains(string(m.Result), "hint=consent_declined") {
					t.Fatalf("result = %s %v", m.Result, m.Error)
				}
				e.wantStates(t, "live", named, later)
				return
			}
		}
	}
}

func TestConsentCookieKeyOption(t *testing.T) {
	for _, n := range []int{0, 1, 31, 33} {
		if err := WithConsentCookieKey(make([]byte, n))(&deps{}); err == nil {
			t.Errorf("a %d-byte key was accepted", n)
		}
	}
	key := []byte("0123456789abcdef0123456789abcdef")
	signer := func(key []byte) *consentSigner {
		d := &deps{}
		if err := WithConsentCookieKey(key)(d); err != nil {
			t.Fatalf("WithConsentCookieKey: %v", err)
		}
		return d.consent
	}
	binding := consentBinding{Tool: "delete_all", Owner: "alice"}
	_, state, err := signer(key).issue(binding)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if _, got := signer(key).verify(state, binding); got != consentStateValid {
		t.Errorf("a replica with the same key rejects the state: %v", got)
	}
	if _, got := signer([]byte("another-key-another-key-another!")).verify(state, binding); got != consentStateInvalid {
		t.Errorf("a different key accepts the state: %v", got)
	}
	perProcess := testRandomSigner(t)
	if _, state, err = perProcess.issue(binding); err != nil {
		t.Fatalf("issue: %v", err)
	}
	if _, got := testRandomSigner(t).verify(state, binding); got != consentStateInvalid {
		t.Errorf("two per-process keys agree: %v", got)
	}
}

func testRandomSigner(t *testing.T) *consentSigner {
	t.Helper()
	s, err := newConsentSigner(nil, nil)
	if err != nil {
		t.Fatalf("newConsentSigner: %v", err)
	}
	return s
}

func TestConsentFormText(t *testing.T) {
	d := &deps{summaryMaxChars: 12}
	for name, tc := range map[string]struct {
		m    store.Memory
		want string
	}{
		"newlines cannot add lines":                  {m: store.Memory{ShortID: "abc", Summary: "one\n- zzz: two"}, want: "- abc: one - zzz: two"},
		"control and bidi runes are dropped":         {m: store.Memory{ShortID: "abc", Summary: "a\x1b[31mb\u202ec"}, want: "- abc: a[31mbc"},
		"no short id falls back to the id":           {m: store.Memory{ID: "uuid-1", Summary: "s"}, want: "- uuid-1: s"},
		"no summary falls back to truncated content": {m: store.Memory{ShortID: "abc", Content: "abcdefghijklmnop"}, want: "- abc: abcdefghijkl…"},
	} {
		if got := d.consentRecordLine(tc.m); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
	for _, n := range []int{consentFormMaxRecords, consentFormMaxRecords + 1, consentFormMaxRecords + 5} {
		lines := make([]string, n)
		for i := range lines {
			lines[i] = "- line"
		}
		got := strings.Split(consentFormMessage("head", lines), "\n")
		switch {
		case n <= consentFormMaxRecords && len(got) != n+1:
			t.Errorf("%d records: %d lines", n, len(got))
		case n > consentFormMaxRecords && (len(got) != consentFormMaxRecords+2 || got[len(got)-1] != "and "+strconv.Itoa(n-consentFormMaxRecords)+" more"):
			t.Errorf("%d records: %d lines, last %q", n, len(got), got[len(got)-1])
		}
	}
}

// Only an accept under the issued id counts.
func TestConsentOnlyAnAcceptUnderTheIssuedIDCounts(t *testing.T) {
	for name, responses := range map[string]func(id string) mcp.InputResponseMap{
		"no answer":  func(string) mcp.InputResponseMap { return nil },
		"another id": func(string) mcp.InputResponseMap { return accepted("consent-other") },
		"an unknown action": func(id string) mcp.InputResponseMap {
			return mcp.InputResponseMap{id: &mcp.ElicitResult{Action: "later"}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newConsentEnv(t)
			m := e.seed(t, seedOpts{owner: "alice"})
			c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
			args := map[string]any{"id": m.ID}
			first := c.tool(t, "delete_memory", args)
			formID(t, c.call(t, &mcp.CallToolParams{Name: "delete_memory", Arguments: args,
				RequestState: first.RequestState, InputResponses: responses(formID(t, first))}))
			e.wantStates(t, "live", m)
		})
	}
}

// A state is good for the tool that issued it only, even when the arguments,
// the caller and the records to change all match another tool's call.
func TestConsentStateIsNotSharedAcrossTools(t *testing.T) {
	e := newConsentEnv(t)
	m := e.seed(t, seedOpts{owner: "alice"})
	c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
	first := c.tool(t, "archive_memory", ids(m))
	if _, err := e.st.Archive(context.Background(), m.ID); err != nil {
		t.Fatalf("archive: %v", err)
	}
	formID(t, c.call(t, &mcp.CallToolParams{Name: "restore_memory", Arguments: ids(m),
		RequestState: first.RequestState, InputResponses: accepted(formID(t, first))}))
	e.wantStates(t, "archived", m)
}

// The gate resolves short ids, lists a record named twice once, and shows what
// each tool will change.
func TestConsentFormNamesShortIDTargets(t *testing.T) {
	for _, tool := range []string{"archive_memory", "restore_memory", "delete_memory", "delete_all"} {
		t.Run(tool, func(t *testing.T) {
			e := newConsentEnv(t)
			m := e.seed(t, seedOpts{owner: "alice", archived: tool == "restore_memory"})
			c := e.connect(t, protocolCurrent, "alice")
			args := map[string]any{"ids": []string{m.ShortID, m.ID}}
			switch tool {
			case "delete_memory":
				args = map[string]any{"id": m.ShortID}
			case "delete_all":
				args = map[string]any{"scope": e.scope}
			}
			wantOK(t, c.tool(t, tool, args))
			form := wantForms(t, c, 1)[0]
			if tool == "delete_all" {
				if !strings.Contains(form, "the 1 memories") {
					t.Errorf("form lacks the count: %q", form)
				}
				return
			}
			if n := strings.Count(form, m.ShortID+": "+m.Summary); n != 1 {
				t.Errorf("form names the record %d times: %q", n, form)
			}
		})
	}
}

// Arguments the core rejects are rejected without a form.
func TestConsentInvalidArgumentsShowNoForm(t *testing.T) {
	e := newConsentEnv(t)
	c := e.connect(t, protocolCurrent, "alice")
	over := make([]string, 1001)
	for i := range over {
		over[i] = "x"
	}
	for name, tc := range map[string]struct {
		tool string
		args map[string]any
	}{
		"blank id":   {"archive_memory", map[string]any{"ids": []string{" "}}},
		"too many":   {"restore_memory", map[string]any{"ids": over}},
		"no id":      {"delete_memory", map[string]any{}},
		"no scope":   {"delete_all", map[string]any{}},
		"no ids set": {"archive_memory", map[string]any{}},
	} {
		if res := c.tool(t, tc.tool, tc.args); !res.IsError || !strings.Contains(resultText(res), "field=") {
			t.Errorf("%s: isError=%v %q", name, res.IsError, resultText(res))
		}
	}
	wantForms(t, c, 0)
}

// The scope is caller text, so it cannot add lines or reorder the form.
func TestConsentDeleteAllFormCleansTheScope(t *testing.T) {
	e := newConsentEnv(t)
	e.scope += "\nand nothing else\u202e"
	m := e.seed(t, seedOpts{owner: "alice"})
	c := e.connect(t, protocolCurrent, "alice")
	c.action = "decline"
	wantRefusal(t, c.tool(t, "delete_all", map[string]any{"scope": e.scope}), "scope")
	form := wantForms(t, c, 1)[0]
	if strings.ContainsAny(form, "\n\u202e") || !strings.Contains(form, "and nothing else") {
		t.Errorf("form carries the raw scope: %q", form)
	}
	e.wantStates(t, "live", m)
}
