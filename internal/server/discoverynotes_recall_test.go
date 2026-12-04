// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/qdrant/go-client/qdrant"
	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/scope"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
)

// notesEnv is one subtest of the research-note recall tests: a real store on
// a fake clock, and an owner, another caller and a repository discovery scope
// of its own, so subtests never see each other's records.
type notesEnv struct {
	t      *testing.T
	ctx    context.Context
	d      *deps
	st     *store.Store
	qc     *qdrant.Client
	coll   string
	clock  *atomic.Pointer[time.Time]
	owner  string
	other  string
	repo   string
	urlTag string
}

// notesStart has a sub-second part, so a bound cut to whole seconds falls
// before the store instant.
var notesStart = time.Date(2026, 12, 3, 12, 0, 0, 500_000_000, time.UTC)

func newNotesHarness(t *testing.T, name string) func(*testing.T) *notesEnv {
	t.Helper()
	clock := &atomic.Pointer[time.Time]{}
	start := notesStart
	clock.Store(&start)
	now := func() time.Time { return *clock.Load() }
	qc, coll := storetest.Dial(t, storetest.RecvLimit), testCollection("notes_"+name)
	st := newTestStore(t, qc, coll, store.WithClock(now))
	if err := st.EnsureCollection(context.Background(), 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	d := &deps{
		st: st, em: fakeEmbedder{}, now: now,
		discoveryNegativeMaxTTL: 72 * time.Hour, discoveryNoteMaxContentBytes: 8192,
	}
	return func(t *testing.T) *notesEnv {
		s := notesStart
		clock.Store(&s)
		id := uuid.NewString()
		e := &notesEnv{
			t: t, ctx: context.Background(), d: d, st: st, qc: qc, coll: coll, clock: clock,
			owner: "notes-owner-" + id, other: "notes-other-" + id,
			repo: "discovery:repo:notes/" + id, urlTag: id,
		}
		t.Cleanup(func() {
			for _, o := range []string{e.owner, e.other} {
				for _, s := range []string{e.repo, scope.DiscoveryUser} {
					_ = st.DeleteAll(context.Background(), s, store.Authenticated(o))
				}
			}
		})
		return e
	}
}

func (e *notesEnv) now() time.Time { return *e.clock.Load() }

func (e *notesEnv) advance(d time.Duration) {
	n := e.now().Add(d)
	e.clock.Store(&n)
}

func (e *notesEnv) me() caller   { return callerForOwner(e.owner) }
func (e *notesEnv) them() caller { return callerForOwner(e.other) }

// at is the RFC 3339 form of the clock plus d, with its sub-second part.
func (e *notesEnv) at(d time.Duration) string { return e.now().Add(d).Format(time.RFC3339Nano) }

// url is an address of this subtest alone, so a lookup by URL over every
// discovery scope sees no record of another subtest.
func (e *notesEnv) url(path string) string {
	return "https://docs.example.com/" + e.urlTag + "/" + path
}

func (e *notesEnv) put(c caller, a storeDiscoveryArgs) (id, shortID string) {
	e.t.Helper()
	id, sid, err := e.d.storeDiscovery(e.ctx, c, a)
	if err != nil {
		e.t.Fatalf("storeDiscovery: %v", err)
	}
	return id, sid
}

func (e *notesEnv) source(_ caller, s, u string, queries ...string) storeDiscoveryArgs {
	return storeDiscoveryArgs{
		Content: "a note about a source", Kind: "source", Scope: s,
		Citations: []citationArg{{Kind: "url", Ref: u}}, Queries: queries,
	}
}

func (e *notesEnv) negative(notAfter string) storeDiscoveryArgs {
	return storeDiscoveryArgs{
		Content: "searched and not found", Kind: "negative", Scope: e.repo,
		Queries: []string{"is there a flag"}, Providers: []string{"web"}, NotAfter: notAfter,
	}
}

func (e *notesEnv) fact(s, u, notAfter string) storeDiscoveryArgs {
	return storeDiscoveryArgs{
		Content: "a pinned claim", Kind: "fact", Scope: s,
		Citations: []citationArg{{Kind: "url", Ref: u}}, NotAfter: notAfter,
	}
}

func (e *notesEnv) get(id string) store.Memory {
	e.t.Helper()
	m, err := e.st.Get(e.ctx, id)
	if err != nil {
		e.t.Fatalf("Get %s: %v", id, err)
	}
	return m
}

func (e *notesEnv) search(c caller, a searchDiscoveryArgs) []string {
	e.t.Helper()
	hits, err := e.d.searchDiscovery(e.ctx, c, a)
	if err != nil {
		e.t.Fatalf("searchDiscovery: %v", err)
	}
	ids := make([]string, len(hits))
	for i, h := range hits {
		ids[i] = h.ID
	}
	return ids
}

func (e *notesEnv) byURL(c caller, u string) []string {
	return e.search(c, searchDiscoveryArgs{URL: u})
}

func (e *notesEnv) byQuery(c caller, s string) []string {
	return e.search(c, searchDiscoveryArgs{Query: "a question", Scope: s, K: 100})
}

func (e *notesEnv) share(c caller, id string) {
	e.t.Helper()
	if _, err := e.d.setVisibility(e.ctx, c, setVisibilityArgs{ID: id, Shared: boolp(true)}); err != nil {
		e.t.Fatalf("setVisibility: %v", err)
	}
}

func (e *notesEnv) archive(id string) {
	e.t.Helper()
	res, err := e.d.archiveMemory(e.ctx, e.me(), archiveArgs{IDs: []string{id}})
	if err != nil {
		e.t.Fatalf("archiveMemory: %v", err)
	}
	if len(res) != 1 || res[0].Outcome != "archived" {
		e.t.Fatalf("archiveMemory = %+v, want one archived outcome", res)
	}
}

// rawPoint reads the stored payload and vector of id straight from Qdrant.
func (e *notesEnv) rawPoint(id string) *qdrant.RetrievedPoint {
	e.t.Helper()
	pts, err := e.qc.Get(e.ctx, &qdrant.GetPoints{
		CollectionName: e.coll, Ids: []*qdrant.PointId{qdrant.NewID(id)},
		WithPayload: qdrant.NewWithPayload(true), WithVectors: qdrant.NewWithVectors(true),
	})
	if err != nil {
		e.t.Fatalf("raw get %s: %v", id, err)
	}
	if len(pts) != 1 {
		e.t.Fatalf("raw get %s: got %d points, want 1", id, len(pts))
	}
	return pts[0]
}

// wantEnvelope fails unless err is the rejection field=<field> hint=<hint>.
func wantIDs(t *testing.T, got []string, want ...string) {
	t.Helper()
	slices.Sort(got)
	want = slices.Clone(want)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
}

// TestStoreDiscoveryExpiry covers the requirement "A discovery can carry an
// expiry". The clock has a sub-second part.
func TestStoreDiscoveryExpiry(t *testing.T) {
	h := newNotesHarness(t, "expiry")

	t.Run("A fact with an expiry is stored", func(t *testing.T) {
		e := h(t)
		raw := e.now().Add(7 * 24 * time.Hour).Format(time.RFC3339)
		id, _ := e.put(e.me(), e.fact(e.repo, e.url("a"), raw))
		want, _ := time.Parse(time.RFC3339, raw)
		got := e.get(id).NotAfter
		if got == nil || !got.Equal(want) {
			t.Fatalf("not_after = %v, want %v", got, want)
		}
	})

	t.Run("A past expiry is rejected", func(t *testing.T) {
		e := h(t)
		_, _, err := e.d.storeDiscovery(e.ctx, e.me(), e.fact(e.repo, e.url("a"), e.at(-time.Minute)))
		wantEnvelope(t, err, "not_after", HintOrdering)
	})

	t.Run("An expiry at the store instant is rejected", func(t *testing.T) {
		e := h(t)
		cut := e.now().Truncate(time.Second)
		_, _, err := e.d.storeDiscovery(e.ctx, e.me(), e.fact(e.repo, e.url("a"), cut.Format(time.RFC3339)))
		wantEnvelope(t, err, "not_after", HintOrdering)
		id, _, err := e.d.storeDiscovery(e.ctx, e.me(), e.fact(e.repo, e.url("a"), cut.Add(time.Second).Format(time.RFC3339)))
		if err != nil || id == "" {
			t.Fatalf("one second more: id=%q err=%v, want an id", id, err)
		}
	})

	t.Run("A malformed expiry is rejected", func(t *testing.T) {
		e := h(t)
		_, _, err := e.d.storeDiscovery(e.ctx, e.me(), e.fact(e.repo, e.url("a"), "tomorrow"))
		wantEnvelope(t, err, "not_after", HintFormat)
	})
}

// TestStoreDiscoveryNegativeCeiling covers the requirement "A negative note
// expires under the operator ceiling". The ceiling is 72 hours.
func TestStoreDiscoveryNegativeCeiling(t *testing.T) {
	h := newNotesHarness(t, "ceiling")

	t.Run("A negative note without an expiry is rejected", func(t *testing.T) {
		e := h(t)
		_, _, err := e.d.storeDiscovery(e.ctx, e.me(), e.negative(""))
		wantEnvelope(t, err, "not_after", HintConditionalRequired)
	})

	t.Run("An expiry past the ceiling is rejected", func(t *testing.T) {
		e := h(t)
		_, _, err := e.d.storeDiscovery(e.ctx, e.me(), e.negative(e.at(72*time.Hour+time.Second)))
		wantEnvelope(t, err, "not_after", HintOutOfRange)
	})

	t.Run("An expiry at the ceiling is stored", func(t *testing.T) {
		e := h(t)
		id, _, err := e.d.storeDiscovery(e.ctx, e.me(), e.negative(e.at(72*time.Hour)))
		if err != nil || id == "" {
			t.Fatalf("id=%q err=%v, want an id", id, err)
		}
	})
}

// TestSearchDiscoveryURL covers the requirement "A lookup by exact URL spans
// the caller's discovery scopes".
func TestSearchDiscoveryURL(t *testing.T) {
	h := newNotesHarness(t, "url")

	t.Run("A note is found by its URL", func(t *testing.T) {
		e := h(t)
		u := e.url("guide")
		note, _ := e.put(e.me(), e.source(e.me(), scope.DiscoveryUser, u))
		fact, _ := e.put(e.me(), e.fact(e.repo, u, ""))
		wantIDs(t, e.byURL(e.me(), u), note, fact)
	})

	t.Run("A different URL is not a match", func(t *testing.T) {
		e := h(t)
		u := e.url("guide")
		e.put(e.me(), e.source(e.me(), e.repo, u))
		wantIDs(t, e.byURL(e.me(), u+"/"))
	})

	t.Run("The newest note comes first", func(t *testing.T) {
		e := h(t)
		u := e.url("order")
		var want []string
		for range 3 {
			id, _ := e.put(e.me(), e.source(e.me(), e.repo, u))
			want = append([]string{id}, want...)
			e.advance(time.Minute)
		}
		if got := e.byURL(e.me(), u); !slices.Equal(got, want) {
			t.Fatalf("order = %v, want newest first %v", got, want)
		}
	})

	t.Run("Only a discovery with a url citation to the address matches", func(t *testing.T) {
		e := h(t)
		u, other := e.url("match"), e.url("other")
		note, _ := e.put(e.me(), e.source(e.me(), e.repo, u))
		fileCited := e.fact(e.repo, u, "")
		fileCited.Citations = []citationArg{{Kind: "file", Ref: u}}
		e.put(e.me(), fileCited)
		split := e.fact(e.repo, other, "")
		split.Citations = append(split.Citations, citationArg{Kind: "file", Ref: u})
		e.put(e.me(), split)
		curatedScope := "repo:notes/" + e.urlTag
		t.Cleanup(func() { _ = e.st.DeleteAll(context.Background(), curatedScope, store.Authenticated(e.owner)) })
		if _, _, err := e.d.storeMemory(e.ctx, e.me(), storeArgs{
			Content: "a decision cited to the page", Scope: curatedScope, Source: "user-said", Category: "decision",
			Citations: []citationArg{{Kind: "url", Ref: u}},
		}); err != nil {
			t.Fatalf("storeMemory: %v", err)
		}
		wantIDs(t, e.byURL(e.me(), u), note)
	})

	t.Run("Both query and url are rejected", func(t *testing.T) {
		e := h(t)
		_, err := e.d.searchDiscovery(e.ctx, e.me(), searchDiscoveryArgs{Query: "q", URL: e.url("a")})
		wantEnvelope(t, err, "url", HintMutuallyExclusive)
	})

	t.Run("A URL longer than 2048 bytes is rejected", func(t *testing.T) {
		e := h(t)
		u := e.url(strings.Repeat("a", 2048))
		_, err := e.d.searchDiscovery(e.ctx, e.me(), searchDiscoveryArgs{URL: u})
		wantEnvelope(t, err, "url", HintTooLong)
	})

	t.Run("A URL lookup with kind is rejected", func(t *testing.T) {
		e := h(t)
		_, err := e.d.searchDiscovery(e.ctx, e.me(), searchDiscoveryArgs{URL: e.url("a"), Kind: "source"})
		wantEnvelope(t, err, "kind", HintMutuallyExclusive)
	})

	t.Run("Neither query nor url is rejected", func(t *testing.T) {
		e := h(t)
		_, err := e.d.searchDiscovery(e.ctx, e.me(), searchDiscoveryArgs{Scope: e.repo})
		// design.md D8 keeps today's rejection, field=query hint=required,
		// so an existing client sees the same error.
		wantEnvelope(t, err, "query", HintRequired)
		if !strings.Contains(err.Error(), "url") {
			t.Fatalf("error %q does not name url as the other choice", err)
		}
	})

	t.Run("A URL lookup applies the recall rules", func(t *testing.T) {
		t.Run("archived", func(t *testing.T) {
			e := h(t)
			u := e.url("a")
			id, _ := e.put(e.me(), e.source(e.me(), e.repo, u))
			wantIDs(t, e.byURL(e.me(), u), id)
			e.archive(id)
			wantIDs(t, e.byURL(e.me(), u))
		})
		t.Run("superseded", func(t *testing.T) {
			e := h(t)
			u := e.url("a")
			old, _ := e.put(e.me(), e.source(e.me(), e.repo, u))
			wantIDs(t, e.byURL(e.me(), u), old)
			a := e.source(e.me(), e.repo, e.url("b"))
			a.Supersedes = []string{old}
			e.put(e.me(), a)
			wantIDs(t, e.byURL(e.me(), u))
		})
		t.Run("expired", func(t *testing.T) {
			e := h(t)
			u := e.url("a")
			id, _ := e.put(e.me(), e.fact(e.repo, u, e.at(time.Hour)))
			wantIDs(t, e.byURL(e.me(), u), id)
			e.advance(2 * time.Hour)
			wantIDs(t, e.byURL(e.me(), u))
		})
		t.Run("private of another caller", func(t *testing.T) {
			e := h(t)
			u := e.url("a")
			id, _ := e.put(e.them(), e.source(e.them(), e.repo, u))
			wantIDs(t, e.byURL(e.them(), u), id)
			wantIDs(t, e.byURL(e.me(), u))
		})
		t.Run("shared by another caller", func(t *testing.T) {
			e := h(t)
			u := e.url("a")
			id, _ := e.put(e.them(), e.source(e.them(), e.repo, u))
			e.share(e.them(), id)
			wantIDs(t, e.byURL(e.me(), u), id)
		})
	})
}

// TestDiscoveryRecallGate covers the requirement "An expired discovery leaves
// recall".
func TestDiscoveryRecallGate(t *testing.T) {
	h := newNotesHarness(t, "recallgate")

	expiredNegative := func(e *notesEnv) string {
		e.t.Helper()
		id, _ := e.put(e.me(), e.negative(e.at(time.Hour)))
		wantIDs(e.t, e.byQuery(e.me(), e.repo), id)
		e.advance(2 * time.Hour)
		return id
	}

	t.Run("Search hides an expired negative note", func(t *testing.T) {
		e := h(t)
		expiredNegative(e)
		wantIDs(t, e.byQuery(e.me(), e.repo))
	})

	t.Run("list_scheduled shows the expired note", func(t *testing.T) {
		e := h(t)
		id := expiredNegative(e)
		res, err := e.d.listScheduled(e.ctx, e.me(), listScheduledArgs{State: "expired", CrossSpine: true, Limit: 1000})
		if err != nil {
			t.Fatalf("listScheduled: %v", err)
		}
		if !slices.ContainsFunc(res.Memories, func(m store.Memory) bool { return m.ID == id }) {
			t.Fatalf("list_scheduled expired: %d records, the expired note %s is not among them", len(res.Memories), id)
		}
	})

	t.Run("get_memory still returns the expired note", func(t *testing.T) {
		e := h(t)
		id := expiredNegative(e)
		m, err := e.d.getMemory(e.ctx, e.me(), idArgs{ID: id})
		if err != nil || m.ID != id {
			t.Fatalf("getMemory = %q, %v; want the note %s", m.ID, err, id)
		}
	})

	t.Run("An archived note stays hidden", func(t *testing.T) {
		e := h(t)
		id, _ := e.put(e.me(), e.source(e.me(), e.repo, e.url("a")))
		wantIDs(t, e.byQuery(e.me(), e.repo), id)
		e.archive(id)
		wantIDs(t, e.byQuery(e.me(), e.repo))
	})

	t.Run("A superseded note stays hidden", func(t *testing.T) {
		e := h(t)
		old, _ := e.put(e.me(), e.source(e.me(), e.repo, e.url("a")))
		a := e.source(e.me(), e.repo, e.url("a"))
		a.Supersedes = []string{old}
		next, _ := e.put(e.me(), a)
		wantIDs(t, e.byQuery(e.me(), e.repo), next)
	})

	t.Run("A private note of another owner stays hidden", func(t *testing.T) {
		e := h(t)
		id, _ := e.put(e.them(), e.source(e.them(), e.repo, e.url("a")))
		wantIDs(t, e.byQuery(e.them(), e.repo), id)
		wantIDs(t, e.byQuery(e.me(), e.repo))
	})

	t.Run("prune-expired removes an expired note", func(t *testing.T) {
		e := h(t)
		before, err := e.st.CountExpired(e.ctx, e.now())
		if err != nil {
			t.Fatalf("CountExpired: %v", err)
		}
		id := expiredNegative(e)
		preview, err := e.st.CountExpired(e.ctx, e.now())
		if err != nil {
			t.Fatalf("CountExpired: %v", err)
		}
		if preview != before+1 {
			t.Fatalf("preview count = %d, want %d", preview, before+1)
		}
		e.get(id) // the preview deleted nothing
		deleted, err := e.st.PruneExpired(e.ctx, e.now())
		if err != nil {
			t.Fatalf("PruneExpired: %v", err)
		}
		if deleted < 1 {
			t.Fatalf("PruneExpired deleted %d, want the expired note", deleted)
		}
		if _, err := e.st.Get(e.ctx, id); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("Get after the apply: %v, want not found", err)
		}
	})
}

// mcpCall calls one tool on an MCP session and reduces the answer to its
// outcome.
func mcpCall(ctx context.Context, t *testing.T, cs *mcp.ClientSession, tool string, args map[string]any) outcome {
	t.Helper()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", tool, err)
	}
	if !res.IsError {
		return outcome{ok: true}
	}
	var text string
	if len(res.Content) > 0 {
		if tc, ok := res.Content[0].(*mcp.TextContent); ok {
			text = tc.Text
		}
	}
	return outcomeOf(text)
}

func numberedQueries(prefix string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = prefix + strings.Repeat("x", i+1)
	}
	return out
}

func anySlice(ss ...string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// TestUpdateMemoryAddQueries covers the requirement "An agent appends a later
// query explicitly" through the MCP update_memory closure. The search
// scenario is TestSearchDiscoveryNeverWrites.
func TestUpdateMemoryAddQueries(t *testing.T) {
	h := newNotesHarness(t, "addqueries")
	session := func(e *notesEnv) (context.Context, *mcp.ClientSession) {
		return newLongMCPSession(e.t, e.d, e.owner)
	}
	addQueries := func(t *testing.T, e *notesEnv, id string, add ...string) outcome {
		t.Helper()
		ctx, cs := session(e)
		return mcpCall(ctx, t, cs, "update_memory", map[string]any{"id": id, "add_queries": anySlice(add...)})
	}
	wantQueries := func(t *testing.T, e *notesEnv, id string, want []string) {
		t.Helper()
		if got := e.get(id).Queries; !slices.Equal(got, want) {
			t.Fatalf("queries = %v, want %v", got, want)
		}
	}

	t.Run("A query is appended", func(t *testing.T) {
		e := h(t)
		id, sid := e.put(e.me(), e.source(e.me(), e.repo, e.url("a"), "a"))
		content := e.get(id).Content
		if o := addQueries(t, e, sid, "b", "a"); !o.ok {
			t.Fatalf("update_memory: %q", o.text)
		}
		wantQueries(t, e, id, []string{"a", "b"})
		if got := e.get(id).Content; got != content {
			t.Fatalf("content = %q, want %q", got, content)
		}
	})

	t.Run("add_queries on a curated record is rejected", func(t *testing.T) {
		e := h(t)
		id, _, err := e.d.storeMemory(e.ctx, e.me(), storeArgs{
			Content: "a decision", Scope: "notes:project:" + e.urlTag, Source: "user-said", Category: "decision",
		})
		if err != nil {
			t.Fatalf("storeMemory: %v", err)
		}
		t.Cleanup(func() {
			_ = e.st.DeleteAll(context.Background(), "notes:project:"+e.urlTag, store.Authenticated(e.owner))
		})
		o := addQueries(t, e, id, "q")
		if o.ok || o.field != "add_queries" || o.hint != string(HintNotApplicable) {
			t.Fatalf("got %+v, want field=add_queries hint=not_applicable", o)
		}
	})

	t.Run("add_queries up to the cap is accepted", func(t *testing.T) {
		e := h(t)
		start := numberedQueries("q", 31)
		id, sid := e.put(e.me(), e.source(e.me(), e.repo, e.url("a"), start...))
		if o := addQueries(t, e, sid, "new"); !o.ok {
			t.Fatalf("update_memory: %q", o.text)
		}
		if got := len(e.get(id).Queries); got != 32 {
			t.Fatalf("queries = %d, want 32", got)
		}
	})

	t.Run("add_queries past the cap is rejected", func(t *testing.T) {
		e := h(t)
		start := numberedQueries("q", 32)
		id, sid := e.put(e.me(), e.source(e.me(), e.repo, e.url("a"), start...))
		o := addQueries(t, e, sid, "new")
		if o.ok || o.field != "add_queries" || o.hint != string(HintTooMany) {
			t.Fatalf("got %+v, want field=add_queries hint=too_many", o)
		}
		wantQueries(t, e, id, start)
	})

	t.Run("add_queries of a present entry at the cap", func(t *testing.T) {
		e := h(t)
		start := numberedQueries("q", 32)
		id, sid := e.put(e.me(), e.source(e.me(), e.repo, e.url("a"), start...))
		if o := addQueries(t, e, sid, start[7]); !o.ok {
			t.Fatalf("update_memory: %q", o.text)
		}
		wantQueries(t, e, id, start)
	})

	t.Run("An empty or long entry in add_queries is rejected", func(t *testing.T) {
		for _, c := range []struct {
			name, entry string
			hint        HintCode
		}{
			{"empty", "", HintFormat},
			{"513 bytes", strings.Repeat("q", 513), HintTooLong},
		} {
			t.Run(c.name, func(t *testing.T) {
				e := h(t)
				id, sid := e.put(e.me(), e.source(e.me(), e.repo, e.url("a"), "a"))
				o := addQueries(t, e, sid, "b", c.entry)
				if o.ok || o.field != "add_queries" || o.hint != string(c.hint) {
					t.Fatalf("got %+v, want field=add_queries hint=%s", o, c.hint)
				}
				wantQueries(t, e, id, []string{"a"})
			})
		}
	})

	t.Run("add_queries on a record of another owner", func(t *testing.T) {
		e := h(t)
		id, sid := e.put(e.them(), e.fact(e.repo, e.url("a"), ""))
		e.share(e.them(), id)
		o := addQueries(t, e, sid, "q")
		if o.ok || !strings.Contains(o.text, "not found") {
			t.Fatalf("got %+v, want not found", o)
		}
		if strings.Contains(o.text, id) {
			t.Fatalf("error %q echoes the record's UUID", o.text)
		}
		if got := e.get(id).Queries; len(got) != 0 {
			t.Fatalf("queries = %v, want none", got)
		}
	})

	// The merge keeps the stored order, appends each new entry in the order
	// of its first occurrence, and a second identical call changes nothing.
	t.Run("the merge is idempotent and keeps the order of first occurrence", func(t *testing.T) {
		e := h(t)
		alphabet := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}
		rapid.Check(t, func(rt *rapid.T) {
			initial := rapid.SliceOfNDistinct(rapid.SampledFrom(alphabet), 0, 8, rapid.ID[string]).Draw(rt, "initial")
			add := rapid.SliceOfN(rapid.SampledFrom(alphabet), 1, 10).Draw(rt, "add")
			a := e.source(e.me(), e.repo, e.url("p"), initial...)
			id, _, err := e.d.storeDiscovery(e.ctx, e.me(), a)
			if err != nil {
				rt.Fatalf("storeDiscovery: %v", err)
			}
			if _, err := e.d.updateMemory(e.ctx, e.me(), updateArgs{ID: id, AddQueries: add}); err != nil {
				rt.Fatalf("updateMemory: %v", err)
			}
			m, err := e.st.Get(e.ctx, id)
			if err != nil {
				rt.Fatalf("Get: %v", err)
			}
			got := m.Queries
			if !slices.Equal(got[:len(initial)], initial) {
				rt.Fatalf("queries %v do not start with the stored %v", got, initial)
			}
			for i, q := range got {
				if slices.Index(got, q) != i {
					rt.Fatalf("queries %v repeat %q", got, q)
				}
			}
			last := -1
			for _, q := range got[len(initial):] {
				first := slices.Index(add, q)
				if first <= last {
					rt.Fatalf("appended %v not in the order of first occurrence in %v", got[len(initial):], add)
				}
				last = first
			}
			for _, q := range add {
				if !slices.Contains(got, q) {
					rt.Fatalf("queries %v miss the added %q", got, q)
				}
			}
			if _, err := e.d.updateMemory(e.ctx, e.me(), updateArgs{ID: id, AddQueries: add}); err != nil {
				rt.Fatalf("second updateMemory: %v", err)
			}
			again, err := e.st.Get(e.ctx, id)
			if err != nil {
				rt.Fatalf("Get: %v", err)
			}
			if !slices.Equal(again.Queries, got) {
				rt.Fatalf("second append changed %v to %v", got, again.Queries)
			}
		})
	})
}

// TestSearchDiscoveryNeverWrites covers the scenario "A search leaves queries
// unchanged" of the requirement "An agent appends a later query explicitly".
func TestSearchDiscoveryNeverWrites(t *testing.T) {
	h := newNotesHarness(t, "neverwrites")

	t.Run("A search leaves queries unchanged", func(t *testing.T) {
		e := h(t)
		id, _ := e.put(e.me(), e.source(e.me(), e.repo, e.url("a"), "what is the default port"))
		before := e.rawPoint(id)
		wantIDs(t, e.byQuery(e.me(), e.repo), id)
		wantIDs(t, e.byURL(e.me(), e.url("a")), id)
		after := e.rawPoint(id)
		if !proto.Equal(before, after) {
			t.Fatalf("a search changed the point:\nbefore %v\nafter  %v", before, after)
		}
		if got := e.get(id).Queries; !slices.Equal(got, []string{"what is the default port"}) {
			t.Fatalf("queries = %v", got)
		}
	})
}
