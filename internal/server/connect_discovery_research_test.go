// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/store"
)

// wireRequest wraps msg the way callWrite does, so a test can read the
// response as well as the error.
func wireRequest[T any](msg *T) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("X-Test-Actor", "connect-discovery-research")
	req.Header().Set("Cookie", CSRFCookieName+"=test-token")
	req.Header().Set(CSRFHeaderName, "test-token")
	return req
}

// wantConnectRejection checks the Connect code and the field=/hint=
// envelope of err.
func wantConnectRejection(t *testing.T, err error, code connect.Code, field string, hint HintCode) {
	t.Helper()
	if err == nil {
		t.Fatalf("call succeeded, want %v with field=%s hint=%s", code, field, hint)
	}
	if got := connect.CodeOf(err); got != code {
		t.Errorf("code = %v, want %v (%v)", got, code, err)
	}
	if o := connectOutcome(err); o.field != field || o.hint != string(hint) {
		t.Errorf("envelope = field=%s hint=%s, want field=%s hint=%s (%v)", o.field, o.hint, field, hint, err)
	}
}

// TestConnectDiscoveryResearch drives the research-note fields of
// StoreDiscovery, SearchDiscoveries, GetMemory and SupersedeMemory through
// the handler chain that production mounts, on a real store and a fake
// clock.
func TestConnectDiscoveryResearch(t *testing.T) {
	l := newLanes(t, "connect_research")
	ctx := context.Background()
	owner := callerForOwner(l.owner)
	scope := "discovery:repo:connect-research"
	t.Cleanup(func() { l.cleanup(scope) })

	negative := func(mut func(*engramv1.StoreDiscoveryRequest)) *engramv1.StoreDiscoveryRequest {
		req := &engramv1.StoreDiscoveryRequest{
			Content: "no page documents the flag", Kind: "negative", Scope: scope,
			Queries: []string{"which flag sets the cap"}, Providers: []string{"exa"},
			NotAfter: timestamppb.New(l.now.Add(time.Hour)),
		}
		if mut != nil {
			mut(req)
		}
		return req
	}
	fact := func(mut func(*engramv1.StoreDiscoveryRequest)) *engramv1.StoreDiscoveryRequest {
		req := &engramv1.StoreDiscoveryRequest{Content: "a fact", Kind: "fact", Scope: scope, Citations: validCitations()}
		if mut != nil {
			mut(req)
		}
		return req
	}
	seedDisc := func(t *testing.T, c caller, a storeDiscoveryArgs) (id, shortID string) {
		t.Helper()
		id, shortID, err := l.conn.storeDiscovery(ctx, c, a)
		if err != nil {
			t.Fatalf("seed discovery: %v", err)
		}
		return id, shortID
	}
	factArgs := func(s string) storeDiscoveryArgs {
		return storeDiscoveryArgs{Content: "seed fact", Kind: "fact", Scope: s, Citations: []citationArg{{Kind: "file", Ref: "a.go"}}}
	}
	notSuperseded := func(t *testing.T, ids ...string) {
		t.Helper()
		for _, id := range ids {
			m, err := l.connSt.Get(ctx, id)
			if err != nil {
				t.Fatalf("get %s: %v", id, err)
			}
			if m.SupersededBy != nil && *m.SupersededBy != "" {
				t.Errorf("%s carries superseded_by %s, want none", id, *m.SupersededBy)
			}
		}
	}
	countIn := func(t *testing.T, s string) int {
		t.Helper()
		resp, err := l.wire.SearchDiscoveries(ctx, wireRequest(&engramv1.SearchDiscoveriesRequest{Query: "anything", Scope: s, K: 100}))
		if err != nil {
			t.Fatalf("SearchDiscoveries: %v", err)
		}
		return len(resp.Msg.GetDiscoveries())
	}

	t.Run("Connect rejects a negative note without an expiry", func(t *testing.T) {
		_, err := l.wire.StoreDiscovery(ctx, wireRequest(negative(func(r *engramv1.StoreDiscoveryRequest) { r.NotAfter = nil })))
		wantConnectRejection(t, err, connect.CodeInvalidArgument, "not_after", HintConditionalRequired)
	})

	t.Run("Connect stores a negative note without a citation", func(t *testing.T) {
		resp, err := l.wire.StoreDiscovery(ctx, wireRequest(negative(nil)))
		if err != nil {
			t.Fatalf("StoreDiscovery: %v", err)
		}
		if resp.Msg.GetId() == "" {
			t.Fatal("response carries no id")
		}
	})

	t.Run("Connect marks a source note", func(t *testing.T) {
		id, _ := seedDisc(t, owner, storeDiscoveryArgs{
			Content: "the page says the cap is 8 KiB", Kind: "source", Scope: scope,
			Citations: []citationArg{{Kind: "url", Ref: "https://example.com/caps"}},
		})
		resp, err := l.wire.GetMemory(ctx, wireRequest(&engramv1.GetMemoryRequest{Id: id}))
		if err != nil {
			t.Fatalf("GetMemory: %v", err)
		}
		m := resp.Msg.GetMemory()
		if m.GetOrigin() != store.OriginExternal || m.GetNotice() != store.ExternalNotice {
			t.Errorf("origin, notice = %q, %q, want %q, %q", m.GetOrigin(), m.GetNotice(), store.OriginExternal, store.ExternalNotice)
		}
	})

	t.Run("A negative note without queries is rejected", func(t *testing.T) {
		_, err := l.wire.StoreDiscovery(ctx, wireRequest(negative(func(r *engramv1.StoreDiscoveryRequest) { r.Queries = nil })))
		wantConnectRejection(t, err, connect.CodeInvalidArgument, "queries", HintConditionalRequired)
	})

	t.Run("A negative note without providers is rejected", func(t *testing.T) {
		_, err := l.wire.StoreDiscovery(ctx, wireRequest(negative(func(r *engramv1.StoreDiscoveryRequest) { r.Providers = nil })))
		wantConnectRejection(t, err, connect.CodeInvalidArgument, "providers", HintConditionalRequired)
	})

	t.Run("Providers on another kind are rejected", func(t *testing.T) {
		_, err := l.wire.StoreDiscovery(ctx, wireRequest(fact(func(r *engramv1.StoreDiscoveryRequest) { r.Providers = []string{"exa"} })))
		wantConnectRejection(t, err, connect.CodeInvalidArgument, "providers", HintNotApplicable)
	})

	t.Run("A negative note without an expiry is rejected", func(t *testing.T) {
		_, err := l.wire.StoreDiscovery(ctx, wireRequest(negative(func(r *engramv1.StoreDiscoveryRequest) { r.NotAfter = nil })))
		wantConnectRejection(t, err, connect.CodeInvalidArgument, "not_after", HintConditionalRequired)
	})

	t.Run("An expiry past the ceiling is rejected", func(t *testing.T) {
		at := l.now.Add(72*time.Hour + time.Second)
		_, err := l.wire.StoreDiscovery(ctx, wireRequest(negative(func(r *engramv1.StoreDiscoveryRequest) { r.NotAfter = timestamppb.New(at) })))
		wantConnectRejection(t, err, connect.CodeOutOfRange, "not_after", HintOutOfRange)
	})

	t.Run("An expiry at the ceiling is stored", func(t *testing.T) {
		at := l.now.Add(72 * time.Hour)
		resp, err := l.wire.StoreDiscovery(ctx, wireRequest(negative(func(r *engramv1.StoreDiscoveryRequest) { r.NotAfter = timestamppb.New(at) })))
		if err != nil {
			t.Fatalf("StoreDiscovery: %v", err)
		}
		if resp.Msg.GetId() == "" {
			t.Fatal("response carries no id")
		}
	})

	t.Run("A sub-second expiry gets the checks that MCP gives it", func(t *testing.T) {
		whole := l.now
		l.now = whole.Add(500 * time.Millisecond)
		t.Cleanup(func() { l.now = whole })
		send := func(at time.Time) error {
			_, err := l.wire.StoreDiscovery(ctx, wireRequest(negative(func(r *engramv1.StoreDiscoveryRequest) { r.NotAfter = timestamppb.New(at) })))
			return err
		}
		if err := send(l.now.Add(72 * time.Hour)); err != nil {
			t.Errorf("expiry at the sub-second ceiling: %v", err)
		}
		wantConnectRejection(t, send(l.now.Add(-300*time.Millisecond)), connect.CodeOutOfRange, "not_after", HintOrdering)
	})

	t.Run("A URL lookup takes the same default k on each lane", func(t *testing.T) {
		const u = "https://example.com/default-k"
		for range 10 {
			seedDisc(t, owner, storeDiscoveryArgs{
				Content: "a note", Kind: "source", Scope: scope, Citations: []citationArg{{Kind: "url", Ref: u}},
			})
		}
		core, err := l.conn.searchDiscovery(ctx, owner, searchDiscoveryArgs{URL: u})
		if err != nil {
			t.Fatalf("core searchDiscovery: %v", err)
		}
		resp, err := l.wire.SearchDiscoveries(ctx, wireRequest(&engramv1.SearchDiscoveriesRequest{Url: u}))
		if err != nil {
			t.Fatalf("SearchDiscoveries: %v", err)
		}
		if got, want := len(resp.Msg.GetDiscoveries()), len(core); got != want || want != 8 {
			t.Errorf("Connect returned %d, the core returned %d, want 8 on both", got, want)
		}
	})

	t.Run("Both query and url are rejected", func(t *testing.T) {
		_, err := l.wire.SearchDiscoveries(ctx, wireRequest(&engramv1.SearchDiscoveriesRequest{Query: "caps", Url: "https://example.com/caps"}))
		wantConnectRejection(t, err, connect.CodeInvalidArgument, "url", HintMutuallyExclusive)
	})

	t.Run("Neither query nor url is rejected", func(t *testing.T) {
		_, err := l.wire.SearchDiscoveries(ctx, wireRequest(&engramv1.SearchDiscoveriesRequest{}))
		wantConnectRejection(t, err, connect.CodeInvalidArgument, "query", HintRequired)
	})

	t.Run("An add_queries mask with no query is rejected", func(t *testing.T) {
		id, _ := seedDisc(t, owner, factArgs(scope))
		req := &engramv1.UpdateMemoryRequest{Id: id, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"add_queries"}}}
		_, err := l.wire.UpdateMemory(ctx, wireRequest(req))
		wantConnectRejection(t, err, connect.CodeInvalidArgument, "add_queries", HintRequired)
	})

	t.Run("Both id and supersedes are rejected", func(t *testing.T) {
		_, err := l.wire.StoreDiscovery(ctx, wireRequest(fact(func(r *engramv1.StoreDiscoveryRequest) {
			r.Id, r.Supersedes = "0000000000", []string{"0000000001"}
		})))
		wantConnectRejection(t, err, connect.CodeInvalidArgument, "supersedes", HintMutuallyExclusive)
	})

	t.Run("A curated target is rejected", func(t *testing.T) {
		s := scope + "-curated"
		t.Cleanup(func() { l.cleanup(s) })
		decScope := "connect-research:curated"
		t.Cleanup(func() { l.cleanup(decScope) })
		decID, _, err := l.conn.storeMemory(ctx, owner, storeArgs{Content: "a decision", Scope: decScope, Source: "user-said", Category: "decision"})
		if err != nil {
			t.Fatalf("seed decision: %v", err)
		}
		_, err = l.wire.StoreDiscovery(ctx, wireRequest(&engramv1.StoreDiscoveryRequest{
			Content: "a fact", Kind: "fact", Scope: s, Citations: validCitations(), Supersedes: []string{decID},
		}))
		wantConnectRejection(t, err, connect.CodeFailedPrecondition, "supersedes", HintNotApplicable)
		notSuperseded(t, decID)
		if n := countIn(t, s); n != 0 {
			t.Errorf("%d discoveries written in %s, want 0", n, s)
		}
	})

	t.Run("A target of another owner is not found", func(t *testing.T) {
		otherScope := scope + "-other"
		other := callerForOwner(l.owner + "-other")
		t.Cleanup(func() { _ = l.connSt.DeleteAll(ctx, otherScope, store.Authenticated(l.owner+"-other")) })
		otherID, otherShort := seedDisc(t, other, factArgs(otherScope))
		shared := true
		if _, err := l.conn.setVisibility(ctx, other, setVisibilityArgs{ID: otherID, Shared: &shared}); err != nil {
			t.Fatalf("share: %v", err)
		}
		_, err := l.wire.StoreDiscovery(ctx, wireRequest(fact(func(r *engramv1.StoreDiscoveryRequest) {
			r.Supersedes = []string{otherShort}
		})))
		if got := connect.CodeOf(err); got != connect.CodeNotFound {
			t.Fatalf("code = %v, want %v (%v)", got, connect.CodeNotFound, err)
		}
		_, missing := l.wire.StoreDiscovery(ctx, wireRequest(fact(func(r *engramv1.StoreDiscoveryRequest) {
			r.Supersedes = []string{"0000000000"}
		})))
		if connect.CodeOf(missing) != connect.CodeNotFound {
			t.Errorf("nonexistent target code = %v, want %v", connect.CodeOf(missing), connect.CodeNotFound)
		}
		if strings.Contains(err.Error(), otherID) {
			t.Errorf("rejection echoes the record's UUID: %v", err)
		}
		notSuperseded(t, otherID)
	})

	t.Run("A discovery target is rejected", func(t *testing.T) {
		s := scope + "-target"
		t.Cleanup(func() { l.cleanup(s) })
		memScope := "connect-research:target"
		t.Cleanup(func() { l.cleanup(memScope) })
		discID, _ := seedDisc(t, owner, factArgs(s))
		_, err := l.wire.SupersedeMemory(ctx, wireRequest(&engramv1.SupersedeMemoryRequest{
			Content: "a correction", Scope: memScope, Source: "user-said", Category: "decision", Supersedes: []string{discID},
		}))
		wantConnectRejection(t, err, connect.CodeFailedPrecondition, "supersedes", HintNotApplicable)
		notSuperseded(t, discID)
		resp, lerr := l.wire.ListMemories(ctx, wireRequest(&engramv1.ListMemoriesRequest{Scope: memScope}))
		if lerr != nil {
			t.Fatalf("ListMemories: %v", lerr)
		}
		if n := len(resp.Msg.GetMemories()); n != 0 {
			t.Errorf("%d records written in %s, want 0", n, memScope)
		}
	})

	t.Run("Each discovery target is named", func(t *testing.T) {
		s := scope + "-named"
		t.Cleanup(func() { l.cleanup(s) })
		memScope := "connect-research:named"
		t.Cleanup(func() { l.cleanup(memScope) })
		_, d1 := seedDisc(t, owner, factArgs(s))
		_, d2 := seedDisc(t, owner, factArgs(s))
		decID, _, err := l.conn.storeMemory(ctx, owner, storeArgs{Content: "a decision", Scope: memScope, Source: "user-said", Category: "decision"})
		if err != nil {
			t.Fatalf("seed decision: %v", err)
		}
		_, err = l.wire.SupersedeMemory(ctx, wireRequest(&engramv1.SupersedeMemoryRequest{
			Content: "a correction", Scope: memScope, Source: "user-said", Category: "decision", Supersedes: []string{d1, d2, decID},
		}))
		wantConnectRejection(t, err, connect.CodeFailedPrecondition, "supersedes", HintNotApplicable)
		text := connectOutcome(err).text
		for _, want := range []string{d1, d2, "store_discovery"} {
			if !strings.Contains(text, want) {
				t.Errorf("message %q does not name %q", text, want)
			}
		}
		if strings.Contains(text, decID) {
			t.Errorf("message %q names the decision target %q", text, decID)
		}
		for _, sid := range []string{d1, d2} {
			got, gerr := l.conn.getMemory(ctx, owner, idArgs{ID: sid})
			if gerr != nil {
				t.Fatalf("get %s: %v", sid, gerr)
			}
			notSuperseded(t, got.ID)
		}
		notSuperseded(t, decID)
	})
}
