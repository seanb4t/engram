// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/store"
)

// consentRecord is the model's view of one stored record. Only an accepted
// call may change it.
type consentRecord struct {
	id, owner                     string
	archived, superseded, deleted bool
}

type consentModel struct {
	st      *store.Store
	clients map[string]*consentClient
	scope   string
	records []*consentRecord
}

func (m *consentModel) call(t *rapid.T, owner string, params *mcp.CallToolParams) *mcp.CallToolResult {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := m.clients[owner].cs.CallTool(ctx, params)
	if err != nil {
		t.Fatalf("%s: %v", params.Name, err)
	}
	return res
}

// targets are alice's records the call would change, by the model.
func (m *consentModel) targets(tool string, ids []string) []*consentRecord {
	var out []*consentRecord
	for _, r := range m.records {
		if r.owner != "alice" || r.deleted || (tool != "delete_all" && !slices.Contains(ids, r.id)) {
			continue
		}
		if (tool == "archive_memory" && r.archived) || (tool == "restore_memory" && !r.archived) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// step makes one consent-gated call as alice and answers its form, if any.
func (m *consentModel) step(t *rapid.T) {
	tool := rapid.SampledFrom([]string{"archive_memory", "restore_memory", "delete_memory", "delete_all"}).Draw(t, "tool")
	pick := rapid.SampledFrom(m.records)
	ids := make([]string, 0, 3)
	args := map[string]any{"scope": m.scope}
	switch tool {
	case "delete_memory":
		ids = append(ids, pick.Draw(t, "id").id)
		args = map[string]any{"id": ids[0]}
	case "archive_memory", "restore_memory":
		for _, r := range rapid.SliceOfN(pick, 1, 3).Draw(t, "ids") {
			ids = append(ids, r.id)
		}
		args = map[string]any{"ids": ids}
	}
	targets := m.targets(tool, ids)

	res := m.call(t, "alice", &mcp.CallToolParams{Name: tool, Arguments: args})
	if res.NeedsInput() != (len(targets) > 0) {
		t.Fatalf("%s %v: needsInput=%v, model changes %d records: %s", tool, args, res.NeedsInput(), len(targets), resultText(res))
	}
	if !res.NeedsInput() {
		return
	}
	var requestID string
	for id := range res.InputRequests {
		requestID = id
	}
	// Another actor may archive or restore a record while the form is open.
	stale := false
	if rapid.Bool().Draw(t, "meanwhile") {
		m.flip(t)
		now := m.targets(tool, ids)
		stale = !slices.Equal(targets, now)
		targets = now
	}
	answer := rapid.SampledFrom([]string{"accept", "decline", "cancel", "forged", "unanswered"}).Draw(t, "answer")
	action, state := answer, res.RequestState
	switch answer {
	case "unanswered":
		return
	case "forged":
		action = "accept"
		state = rapid.SampledFrom([]string{"", "forged", res.RequestState[:len(res.RequestState)-1], res.RequestState + "A"}).Draw(t, "state")
	}
	retry := m.call(t, "alice", &mcp.CallToolParams{
		Name: tool, Arguments: args, RequestState: state,
		InputResponses: mcp.InputResponseMap{requestID: &mcp.ElicitResult{Action: action}},
	})
	if stale && answer != "forged" {
		// The answer is for records the call no longer would change: it never
		// writes. With nothing left to change, a refusal still reads as one.
		refused := answer != "accept"
		switch {
		case len(targets) > 0:
			if !retry.NeedsInput() {
				t.Fatalf("%s acted on a stale %s: %s", tool, answer, resultText(retry))
			}
		case refused:
			if !retry.IsError || !strings.Contains(resultText(retry), "hint=consent_declined") {
				t.Fatalf("%s stale %s with nothing left: %v %s", tool, answer, retry.IsError, resultText(retry))
			}
		case retry.NeedsInput():
			t.Fatalf("%s asked again with nothing to change", tool)
		}
		return
	}
	switch answer {
	case "forged":
		// With nothing left to change there is no form to repeat; check
		// proves that the call wrote nothing.
		if retry.NeedsInput() != (len(targets) > 0) {
			t.Fatalf("%s accepted a forged state %q: needsInput=%v %s", tool, state, retry.NeedsInput(), resultText(retry))
		}
	case "decline", "cancel":
		if !retry.IsError || !strings.Contains(resultText(retry), "hint=consent_declined") {
			t.Fatalf("%s %s: %v %s", tool, answer, retry.IsError, resultText(retry))
		}
	case "accept":
		if retry.IsError || retry.NeedsInput() {
			t.Fatalf("%s accept: isError=%v needsInput=%v %s", tool, retry.IsError, retry.NeedsInput(), resultText(retry))
		}
		for _, r := range targets {
			switch tool {
			case "archive_memory":
				r.archived = true
			case "restore_memory":
				r.archived = false
			default:
				r.deleted = true
			}
		}
	}
}

// flip archives or restores one record outside the gated tools.
func (m *consentModel) flip(t *rapid.T) {
	r := rapid.SampledFrom(m.records).Draw(t, "flipped")
	if r.deleted {
		return
	}
	write := m.st.Archive
	if r.archived {
		write = m.st.Restore
	}
	if _, err := write(context.Background(), r.id); err != nil {
		t.Fatalf("flip %s: %v", r.id, err)
	}
	r.archived = !r.archived
}

// check reads every record by id with get_memory, as its owner, so
// recall-hidden records count.
func (m *consentModel) check(t *rapid.T) {
	for _, r := range m.records {
		res := m.call(t, r.owner, &mcp.CallToolParams{Name: "get_memory", Arguments: map[string]any{"id": r.id}})
		if res.IsError != r.deleted {
			t.Fatalf("get_memory %s (%s): isError=%v, model deleted=%v: %s", r.id, r.owner, res.IsError, r.deleted, resultText(res))
		}
		if r.deleted {
			continue
		}
		b, err := json.Marshal(res.StructuredContent)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var got store.Memory
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("unmarshal %s: %v", b, err)
		}
		if (got.ArchivedAt != nil) != r.archived || (got.SupersededBy != nil) != r.superseded {
			t.Fatalf("record %s (%s): archived_at=%v superseded_by=%v, model %+v", r.id, r.owner, got.ArchivedAt, got.SupersededBy, *r)
		}
	}
}

// TestModelConsentGate runs random consent-gated calls and answers against the
// real store: the records that change are exactly those of accepted calls, and
// another caller's records never change.
func TestModelConsentGate(t *testing.T) {
	e := newConsentEnv(t)
	clients := map[string]*consentClient{}
	for _, owner := range []string{"alice", "bob"} {
		clients[owner] = e.connect(t, protocolCurrent, owner, manualRoundTrips)
	}
	var checks atomic.Uint32
	rapid.Check(t, func(t *rapid.T) {
		m := &consentModel{st: e.st, clients: clients, scope: fmt.Sprintf("%s:%d", e.scope, checks.Add(1))}
		ctx := context.Background()
		defer func() {
			for owner := range clients {
				_ = e.st.DeleteAll(ctx, m.scope, store.Authenticated(owner))
			}
		}()
		for i := range rapid.IntRange(2, 5).Draw(t, "records") {
			r := &consentRecord{
				id: uuid.NewString(), owner: "alice",
				archived: rapid.Bool().Draw(t, "archived"), superseded: rapid.Bool().Draw(t, "superseded"),
			}
			// The first record is always alice's, so every run has a target.
			if i > 0 {
				r.owner = rapid.SampledFrom([]string{"alice", "bob"}).Draw(t, "owner")
			}
			mem := store.Memory{
				ID: r.id, Scope: m.scope, Owner: r.owner, Content: "v", CreatedAt: time.Now().UTC(),
				Visibility: rapid.SampledFrom([]string{"private", "shared"}).Draw(t, "visibility"),
			}
			now := time.Now().UTC()
			if r.archived {
				mem.ArchivedAt = &now
			}
			if r.superseded {
				successor := uuid.NewString()
				mem.SupersededBy = &successor
			}
			switch rapid.SampledFrom([]string{"none", "expired", "scheduled"}).Draw(t, "window") {
			case "expired":
				at := now.Add(-time.Hour)
				mem.NotAfter = &at
			case "scheduled":
				at := now.Add(time.Hour)
				mem.NotBefore = &at
			}
			if err := e.st.Upsert(ctx, mem, []float32{0.1, 0.2, 0.3}); err != nil {
				t.Fatalf("seed: %v", err)
			}
			m.records = append(m.records, r)
		}
		for range rapid.IntRange(1, 6).Draw(t, "steps") {
			m.step(t)
			m.check(t)
		}
	})
}
