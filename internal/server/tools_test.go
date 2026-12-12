// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/jsonschema-go/jsonschema"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/qdrant/go-client/qdrant"
	flag "github.com/spf13/pflag"
	"go.opentelemetry.io/otel"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/config"
	"github.com/seanb4t/engram/internal/shortid"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
	"github.com/seanb4t/engram/internal/surfaces"
	"github.com/seanb4t/engram/internal/telemetry"
)

// hitsOf adapts deps.searchMemory's coreSearchResult return (D-01/D-02/D-03,
// phase 02-recall-first-search plan 02-01) back to the plain
// ([]store.Memory, error) shape most existing tests assert on — they care
// about the hits, not the recall-gate hidden count.
func hitsOf(res coreSearchResult, err error) ([]store.Memory, error) {
	return res.Memories, err
}

// TestToolArgSchemasDoNotPanic exercises jsonschema schema generation for every
// tool's argument type via mcp.AddTool — the exact path that panicked at startup
// in v0.4.2 ("tag must not begin with 'WORD='") because no test covered the
// AddTool calls in Register (the handler tests use deps directly). Pure unit
// test: no Qdrant or embedder. A bad jsonschema tag panics here instead of in
// production at first serve.
func TestToolArgSchemasDoNotPanic(t *testing.T) {
	check := func(name string, register func(*mcp.Server)) {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("AddTool schema generation panicked: %v", r)
				}
			}()
			register(mcp.NewServer(&mcp.Implementation{Name: "test", Version: "test"}, nil))
		})
	}
	noop := func() (*mcp.CallToolResult, any, error) { return nil, nil, nil }
	check("store_memory", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "store_memory", Description: "x"}, func(context.Context, *mcp.CallToolRequest, storeArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("search_memory", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "search_memory", Description: "x"}, func(context.Context, *mcp.CallToolRequest, searchArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("list_memory", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "list_memory", Description: "x"}, func(context.Context, *mcp.CallToolRequest, listArgs) (*mcp.CallToolResult, any, error) { return noop() })
	})
	check("get_memory", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "get_memory", Description: "x"}, func(context.Context, *mcp.CallToolRequest, idArgs) (*mcp.CallToolResult, any, error) { return noop() })
	})
	check("update_memory", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "update_memory", Description: "x"}, func(context.Context, *mcp.CallToolRequest, updateArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("delete_all", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "delete_all", Description: "x"}, func(context.Context, *mcp.CallToolRequest, scopeArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("store_discovery", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "store_discovery", Description: "x"}, func(context.Context, *mcp.CallToolRequest, storeDiscoveryArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("search_discovery", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "search_discovery", Description: "x"}, func(context.Context, *mcp.CallToolRequest, searchDiscoveryArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("set_visibility", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "set_visibility", Description: "x"}, func(context.Context, *mcp.CallToolRequest, setVisibilityArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("store_rule", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "store_rule", Description: "x"}, func(context.Context, *mcp.CallToolRequest, storeRuleArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("list_rules", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "list_rules", Description: "x"}, func(context.Context, *mcp.CallToolRequest, listRulesArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("schedule_memory", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "schedule_memory", Description: "x"}, func(context.Context, *mcp.CallToolRequest, scheduleArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
	check("list_scheduled", func(s *mcp.Server) {
		mcp.AddTool(s, &mcp.Tool{Name: "list_scheduled", Description: "x"}, func(context.Context, *mcp.CallToolRequest, listScheduledArgs) (*mcp.CallToolResult, any, error) {
			return noop()
		})
	})
}

// testCollectionPrefix namespaces this package's integration-test Qdrant
// collection names so a single shared Qdrant instance (CI's ENGRAM_QDRANT_TEST_ADDR
// path) can host internal/store's and internal/server's test suites
// concurrently without their previously-identical "mem_eval_test" collection
// names colliding (CONTEXT.md D-16).
const testCollectionPrefix = "server_"

// testCollection returns name namespaced into this package's collection space
// on the shared test Qdrant instance.
func testCollection(name string) string {
	return testCollectionPrefix + name
}

// newTestStore is the prefix-enforcing construction seam for every test Store
// built against a real Qdrant instance in this package. It asserts name
// carries this package's testCollectionPrefix before constructing the store,
// so a collection name that skips testCollection() fails the test naming the
// offending value. This is a runtime assertion on purpose: a source-level
// check alone could be routed around by assigning the raw name to a variable
// first, but a t.Fatalf inside the one function every test store is built by
// cannot (CONTEXT.md D-16, plan 01-05).
func newTestStore(t testing.TB, c *qdrant.Client, name string, opts ...store.Option) *store.Store {
	t.Helper()
	if !strings.HasPrefix(name, testCollectionPrefix) {
		t.Fatalf("collection name %q does not carry this package's prefix %q: route it through testCollection()", name, testCollectionPrefix)
	}
	return store.New(c, name, opts...)
}

// TestMain delegates this package's Qdrant container lifecycle to storetest:
// the ENGRAM_QDRANT_TEST_ADDR fast path onto the shared CI instance, the
// bounded testcontainer fallback, and the ENGRAM_REQUIRE_QDRANT fail-closed
// gate CI's `test` job relies on all live in storetest (plan 01-01).
func TestMain(m *testing.M) {
	os.Exit(storetest.Run(m))
}

// TestSharedQdrantAddressHonored proves this package took the CI shared-Qdrant
// fast path rather than booting its own testcontainer, whenever
// ENGRAM_QDRANT_TEST_ADDR is set. Delegates to storetest, which holds the
// booted-container state TestMain populated.
func TestSharedQdrantAddressHonored(t *testing.T) {
	storetest.AssertSharedAddressHonored(t)
}

// fakeEmbedder returns a fixed vector so handler tests don't need a live embedder.
type fakeEmbedder struct{}

func (fakeEmbedder) Embed(context.Context, string) ([]float32, error) {
	return []float32{0.1, 0.2, 0.3}, nil
}

func (fakeEmbedder) EmbedQuery(context.Context, string) ([]float32, error) {
	return []float32{0.1, 0.2, 0.3}, nil
}

// countingEmbedder wraps fakeEmbedder and records how many Embed calls were made.
// Used to assert that the embedder is NOT called when the ownership pre-check
// rejects the request early (cost-amplification hardening, eu8.4/eu8.2).
type countingEmbedder struct {
	calls int
}

func (e *countingEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	e.calls++
	return fakeEmbedder{}.Embed(ctx, text)
}

func (e *countingEmbedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	e.calls++
	return fakeEmbedder{}.Embed(ctx, text)
}

// testDeps builds a deps backed by a live Qdrant (skip-gated, same posture as the
// store integration tests) and the fake embedder. deps.em is an interface so the
// embedder is fakeable; deps.st is the memStore interface backed by a concrete
// *store.Store, hence the Qdrant gate. Delegates to testDepsWithStore and
// discards the concrete store — existing `d := testDeps(t)` call sites are
// unaffected by the deps.st retype (review round-2 BLOCKER 1).
func testDeps(t *testing.T) *deps {
	t.Helper()
	d, _ := testDepsWithStore(t)
	return d
}

// testDepsWithStore builds the same Qdrant-backed deps as testDeps AND returns
// the concrete *store.Store it wraps, for the handful of call sites that need
// a concrete store (storeFill/buildUsageQueue take *store.Store, not the
// narrower memStore deps.st now is — review round-2 BLOCKER 1).
func testDepsWithStore(t *testing.T) (*deps, *store.Store) {
	t.Helper()
	c := storetest.Dial(t, storetest.RecvLimit)
	st := newTestStore(t, c, testCollection("mem_eval_test"))
	if err := st.EnsureCollection(context.Background(), 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	return &deps{st: st, em: fakeEmbedder{}}, st
}

// testDepsWithSummaryQueue builds the same Qdrant-backed deps as testDeps plus
// a live, test-controlled *summaryQueue (workers/queueSize/fill all injected),
// wired onto deps.summaryQueue so enqueue-on-success tests can drive the queue
// through the real storeMemory/scheduleMemory/storeDiscovery/storeRule
// handlers without a live summarizer. The queue is shut down via t.Cleanup.
func testDepsWithSummaryQueue(t *testing.T, workers, queueSize int, fill func(ctx context.Context, id string) error) *deps {
	t.Helper()
	d := testDeps(t)
	q := newSummaryQueue(workers, queueSize, 5*time.Second, nil, fill)
	q.Start(context.Background())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		q.Shutdown(ctx)
	})
	d.summaryQueue = q
	return d
}

// usageQueueRecorder is a test-injectable fill that records every id it
// receives (thread-safe), used to assert D-01/D-02 enqueue behavior without a
// live Qdrant IncrementAccess call.
type usageQueueRecorder struct {
	mu  sync.Mutex
	ids []string
}

func (r *usageQueueRecorder) fill(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ids = append(r.ids, id)
	return nil
}

func (r *usageQueueRecorder) recorded() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.ids)
}

// testDepsWithUsageQueue builds the same Qdrant-backed deps as testDeps plus a
// live, test-controlled *idQueue wired onto deps.usageQueue and a
// *usageQueueRecorder capturing every id the queue's fill receives, so
// D-01/D-02 enqueue-on-success (and enqueue-never) tests can drive the queue
// through the real getMemory/Connect GetMemory handlers. The queue is shut
// down via t.Cleanup.
func testDepsWithUsageQueue(t *testing.T, workers, queueSize int) (*deps, *usageQueueRecorder) {
	t.Helper()
	d := testDeps(t)
	rec := &usageQueueRecorder{}
	q := newIDQueue(workers, queueSize, nil, rec.fill)
	q.Start(context.Background())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		q.Shutdown(ctx)
	})
	d.usageQueue = q
	return d, rec
}

// cleanupErr surfaces a deferred-cleanup failure so leftover records can't
// silently contaminate later tests in the run. store.ErrNotFound is tolerated:
// the record is already gone, which is exactly what cleanup wanted.
func cleanupErr(t *testing.T, what string, err error) {
	t.Helper()
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		t.Errorf("cleanup %s: %v", what, err)
	}
}

// authedContext builds a context carrying a verified OIDC subject by running a
// request through the go-sdk's RequireBearerToken middleware with a stub
// verifier. The go-sdk stores TokenInfo under an unexported context key, so this
// middleware round-trip is the only way to inject an authenticated identity that
// subjectFromContext can read — it is what makes authenticated handler-path tests
// possible.
func authedContext(t *testing.T, sub string) context.Context {
	t.Helper()
	verifier := func(context.Context, string, *http.Request) (*mcpauth.TokenInfo, error) {
		return &mcpauth.TokenInfo{
			Expiration: timeNow().Add(time.Hour),
			Extra:      map[string]any{"owner_claim": sub},
		}, nil
	}
	var captured context.Context
	h := mcpauth.RequireBearerToken(verifier, nil)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		captured = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if captured == nil {
		t.Fatal("authedContext: middleware did not pass request through (verification failed)")
	}
	return captured
}

// strp returns a pointer to s — a small literal-construction helper for the
// presence-signaled updateArgs.Content field (landmine 2), used across test
// call sites that need a non-nil *string content literal.
func strp(s string) *string { return &s }

// boolp returns a pointer to b — the setVisibilityArgs.Shared (D-06a)
// analog of strp, for test call sites that need a non-nil *bool literal.
func boolp(b bool) *bool { return &b }

// callerFor resolves the caller for a context carrying (or not carrying)
// TokenInfo exactly as callerFromContext does, failing the test on an
// unexpected error. The write-method test call sites this task retyped use
// this helper to keep passing a single ctx while supplying the new explicit
// caller argument.
func callerFor(ctx context.Context, t *testing.T) caller {
	t.Helper()
	c, err := callerFromContext(ctx)
	if err != nil {
		t.Fatalf("callerFromContext: %v", err)
	}
	return c
}

// TestScheduleMemoryUsesInjectedClock pins hr2.3/7: schedule_memory window
// validation reads the deps clock, not the wall clock, so tests can pin "now"
// deterministically. With the clock pinned to the year 2100, a not_after in 2099
// — still future by the wall clock but PAST the injected now — must be rejected.
func TestScheduleMemoryUsesInjectedClock(t *testing.T) {
	// No Qdrant/embedder needed: the not_after-in-the-past rejection happens in
	// parseWindow, before the store or embedder are touched — so this covers the
	// clock seam even in a Docker-less CI run (hx5x.4).
	d := &deps{now: func() time.Time { return time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC) }}
	ctx := authedContext(t, "sub-A")
	a := scheduleArgs{storeArgs: storeArgs{Content: "x", Scope: "clock:project:x",
		Source: "user-said", Category: "decision"}, NotAfter: "2099-01-01T00:00:00Z"}
	if _, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), a); err == nil {
		t.Error("not_after before the injected now should be rejected; the handler must read the deps clock, not the wall clock")
	}
}

// TestStoreMemoryUsesInjectedClock pins that store_memory stamps CreatedAt from
// the deps clock seam, not the wall clock (hx5x.7): clock() is documented as the
// handler time source, so both store_memory and schedule_memory must read it.
func TestStoreMemoryUsesInjectedClock(t *testing.T) {
	d := testDeps(t)
	fixed := time.Date(2055, 3, 4, 5, 6, 7, 0, time.UTC)
	d.now = func() time.Time { return fixed }
	ctx := authedContext(t, "sub-A")
	id, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "x", Scope: "clock:project:store",
		Source: "user-said", Category: "decision"})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}
	t.Cleanup(func() { _ = d.st.Delete(context.Background(), id, store.Authenticated("sub-A")) })
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.CreatedAt.Equal(fixed) {
		t.Errorf("store_memory CreatedAt = %v, want injected %v (handler must read d.clock())", got.CreatedAt, fixed)
	}
}

func TestScheduleMemoryValidation(t *testing.T) {
	d := testDeps(t) // skips if no Qdrant
	ctx := authedContext(t, "sub-A")
	base := scheduleArgs{storeArgs: storeArgs{Content: "do X next week",
		Scope: "sched:project:x", Source: "user-said", Category: "decision"}}

	// No window at all -> rejected.
	if _, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), base); err == nil {
		t.Error("missing window: want error, got nil")
	}
	// not_after already in the past -> rejected.
	past := base
	past.NotAfter = "2000-01-01T00:00:00Z"
	_, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), past)
	if err == nil {
		t.Error("past not_after: want error, got nil")
	}
	// finding 5: parseWindow's rejections are wrapped with the existing
	// store.ErrInvalidArgument so a Connect ScheduleMemory call maps to
	// CodeInvalidArgument, not CodeInternal.
	if !errors.Is(err, store.ErrInvalidArgument) {
		t.Errorf("past not_after: want store.ErrInvalidArgument, got %v", err)
	}
	// Inverted window (not_before >= not_after) -> rejected.
	inv := base
	inv.NotBefore = "2031-01-01T00:00:00Z"
	inv.NotAfter = "2030-01-01T00:00:00Z"
	if _, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), inv); err == nil {
		t.Error("inverted window: want error, got nil")
	}
	// discovery category -> rejected.
	disc := base
	disc.Category = "discovery"
	disc.NotBefore = "2030-01-01T00:00:00Z"
	if _, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), disc); err == nil {
		t.Error("discovery category: want error, got nil")
	}
	// Valid future-scheduled memory -> stored, hidden from normal recall.
	ok := base
	ok.NotBefore = "2030-01-01T00:00:00Z"
	id, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), ok)
	if err != nil {
		t.Fatalf("valid schedule: %v", err)
	}
	t.Cleanup(func() { _ = d.st.Delete(context.Background(), id, store.Authenticated("sub-A")) })
	hits, _ := d.listMemory(ctx, callerFor(ctx, t), coreListRequest{Scope: "sched:project:x"})
	for _, m := range hits.Memories {
		if m.ID == id {
			t.Error("future-scheduled memory leaked into normal list_memory")
		}
	}

	// A past not_before-only window is accepted (already revealed) and the record
	// is immediately active, so it surfaces through normal list_memory.
	activeNow := base
	activeNow.NotBefore = "2000-01-01T00:00:00Z"
	activeID, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), activeNow)
	if err != nil {
		t.Fatalf("past not_before should be accepted (immediately active): %v", err)
	}
	t.Cleanup(func() { _ = d.st.Delete(context.Background(), activeID, store.Authenticated("sub-A")) })
	active, _ := d.listMemory(ctx, callerFor(ctx, t), coreListRequest{Scope: "sched:project:x"})
	found := false
	for _, m := range active.Memories {
		if m.ID == activeID {
			found = true
		}
	}
	if !found {
		t.Error("active (past not_before) memory should appear in normal list_memory")
	}
}

// TestStoreMemoryStampsOwnerHandler pins that the storeMemory handler stamps
// Memory.Owner from the authenticated subject (subj.Owner()) through the full
// handler path. Every other owner-bearing test seeds records via st.Upsert, so
// the handler's own owner-stamping line was never exercised end-to-end through
// authedContext. Integration: needs Qdrant.
func TestStoreMemoryStampsOwnerHandler(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-stamp")
	scope := "iso-test:project:store-stamp"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-stamp")))
	}()

	id, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{
		Content: "owned via handler", Scope: scope,
		Source: "user-said", Category: "preference",
	})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get after storeMemory: %v", err)
	}
	if got.Owner != "sub-stamp" {
		t.Errorf("storeMemory did not stamp owner from subject: owner=%q, want %q", got.Owner, "sub-stamp")
	}
}

// TestStoreMemoryStampsEmbedderIdentityHandler is a Task 4 positive
// persistence guard: a missed d.embedderIdentity assignment in storeMemory
// would compile and pass every other test, so this re-reads the persisted
// record via d.st.Get and asserts the sentinel identity round-tripped.
func TestStoreMemoryStampsEmbedderIdentityHandler(t *testing.T) {
	d := testDeps(t)
	d.embedderIdentity = "v1:deadbeefdeadbeef"
	ctx := authedContext(t, "sub-identity-store")
	scope := "iso-test:project:identity-store"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-identity-store")))
	}()

	id, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "identity check", Scope: scope, Source: "user-said", Category: "gotcha"})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get after storeMemory: %v", err)
	}
	if got.EmbedderIdentity != "v1:deadbeefdeadbeef" {
		t.Errorf("storeMemory did not stamp embedder identity: got %q, want %q", got.EmbedderIdentity, "v1:deadbeefdeadbeef")
	}
}

// TestScheduleMemoryStampsEmbedderIdentityHandler mirrors
// TestStoreMemoryStampsEmbedderIdentityHandler for scheduleMemory.
func TestScheduleMemoryStampsEmbedderIdentityHandler(t *testing.T) {
	d := testDeps(t)
	d.embedderIdentity = "v1:deadbeefdeadbeef"
	ctx := authedContext(t, "sub-identity-schedule")
	scope := "iso-test:project:identity-schedule"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-identity-schedule")))
	}()

	id, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), scheduleArgs{
		storeArgs: storeArgs{Content: "identity check", Scope: scope, Source: "user-said", Category: "decision"},
		NotAfter:  timeNow().Add(time.Hour).Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("scheduleMemory: %v", err)
	}
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get after scheduleMemory: %v", err)
	}
	if got.EmbedderIdentity != "v1:deadbeefdeadbeef" {
		t.Errorf("scheduleMemory did not stamp embedder identity: got %q, want %q", got.EmbedderIdentity, "v1:deadbeefdeadbeef")
	}
}

// TestStoreDiscoveryStampsEmbedderIdentityHandler mirrors
// TestStoreMemoryStampsEmbedderIdentityHandler for storeDiscovery.
func TestStoreDiscoveryStampsEmbedderIdentityHandler(t *testing.T) {
	d := testDeps(t)
	d.embedderIdentity = "v1:deadbeefdeadbeef"
	ctx := context.Background()
	scope := "discovery:repo:identity-discovery"
	defer func() { cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous())) }()

	id, _, err := d.storeDiscovery(ctx, callerFor(ctx, t), storeDiscoveryArgs{
		Content: "identity check discovery", Kind: "fact", Scope: scope,
		Citations: []citationArg{{Kind: "file", Ref: "f.go"}},
	})
	if err != nil {
		t.Fatalf("storeDiscovery: %v", err)
	}
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get after storeDiscovery: %v", err)
	}
	if got.EmbedderIdentity != "v1:deadbeefdeadbeef" {
		t.Errorf("storeDiscovery did not stamp embedder identity: got %q, want %q", got.EmbedderIdentity, "v1:deadbeefdeadbeef")
	}
}

// citationFixture returns two distinct, field-complete citations for reuse
// across the citations test suite — the fixture TestUpdateMemoryPreservesCitations
// (Task 2) also reuses per the plan's read_first pointer.
func citationFixture() []citationArg {
	return []citationArg{
		{Kind: "file", Ref: "internal/auth/verifier.go", Locator: "10-40", Pin: "sha256:abc", Excerpt: "jose.NewVerifier(...)"},
		{Kind: "url", Ref: "https://pkg.go.dev/github.com/go-jose/go-jose/v4"},
	}
}

// assertCitationsEqual compares two []store.Citation slices field by field, in
// order — asserting only the length would let a path that preserved the count
// while corrupting the contents pass (Task 2's non-negotiable requirement).
func assertCitationsEqual(t *testing.T, got []store.Citation, want []citationArg) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("citations: got %d want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Kind != w.Kind || g.Ref != w.Ref || g.Locator != w.Locator || g.Pin != w.Pin || g.Excerpt != w.Excerpt {
			t.Errorf("citation[%d] mismatch: got %+v want %+v", i, g, w)
		}
	}
}

// TestStoreMemoryCitationsRoundTrip is the GAP 1 non-negotiable proof (D-04's
// research gap): storeArgs.Citations must survive toMemory's mapping,
// payload()'s write gate, and fromPayload()'s decode, for all three write
// tools that embed storeArgs (store_memory, schedule_memory,
// supersede_memory) — via the single declaration on storeArgs, never
// re-declared on the embedding structs. Asserting only that the call succeeds
// would miss the exact failure this test exists to catch: toMemory silently
// dropping the field before Upsert ever sees it.
func TestStoreMemoryCitationsRoundTrip(t *testing.T) {
	d := testDeps(t)
	cites := citationFixture()

	t.Run("store_memory", func(t *testing.T) {
		ctx := authedContext(t, "sub-cite-store")
		c := callerFor(ctx, t)
		scope := "iso-test:project:citations-store"
		defer func() {
			cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-cite-store")))
		}()

		id, _, err := d.storeMemory(ctx, c, storeArgs{
			Content: "use jose for JWT, not golang-jwt", Scope: scope, Source: "agent-inferred",
			Category: "decision", Citations: cites,
		})
		if err != nil {
			t.Fatalf("storeMemory: %v", err)
		}
		got, err := d.getMemory(ctx, c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		assertCitationsEqual(t, got.Citations, cites)
	})

	t.Run("schedule_memory", func(t *testing.T) {
		ctx := authedContext(t, "sub-cite-schedule")
		c := callerFor(ctx, t)
		scope := "iso-test:project:citations-schedule"
		defer func() {
			cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-cite-schedule")))
		}()

		id, _, err := d.scheduleMemory(ctx, c, scheduleArgs{
			storeArgs: storeArgs{
				Content: "temp note with citations", Scope: scope, Source: "agent-inferred",
				Category: "decision", Citations: cites,
			},
			NotBefore: timeNow().Add(-time.Hour).Format(time.RFC3339), // already active
		})
		if err != nil {
			t.Fatalf("scheduleMemory: %v", err)
		}
		got, err := d.getMemory(ctx, c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		assertCitationsEqual(t, got.Citations, cites)
	})

	t.Run("supersede_memory", func(t *testing.T) {
		ctx := authedContext(t, "sub-cite-supersede")
		c := callerFor(ctx, t)
		scope := "iso-test:project:citations-supersede"
		defer func() {
			cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-cite-supersede")))
		}()

		targetID, targetSID, err := d.storeMemory(ctx, c, storeArgs{
			Content: "original, no citations", Scope: scope, Source: "user-said", Category: "gotcha",
		})
		if err != nil {
			t.Fatalf("seed store: %v", err)
		}
		newID, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
			storeArgs: storeArgs{
				Content: "corrected, WITH citations", Scope: scope, Source: "user-said",
				Category: "gotcha", Citations: cites,
			},
			Supersedes: []string{targetSID},
		})
		if err != nil {
			t.Fatalf("supersedeMemory: %v", err)
		}
		_ = targetID
		got, err := d.getMemory(ctx, c, idArgs{ID: newID})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		assertCitationsEqual(t, got.Citations, cites)
	})
}

// TestCitationsValidation pins D-05: the shared validateCitations helper
// enforces kind membership, non-empty ref, the 50-citation cap, and the 16
// KiB excerpt cap identically whether called with minCount 0 (the memory
// write handlers) or minCount 1 (store_discovery, unchanged). Pure unit test:
// validateCitations touches neither Qdrant nor the embedder.
func TestCitationsValidation(t *testing.T) {
	good := []citationArg{{Kind: "file", Ref: "f.go"}}
	if err := validateCitations(nil, 0); err != nil {
		t.Errorf("zero citations with minCount 0 (memory path) rejected: %v", err)
	}
	if err := validateCitations(good, 0); err != nil {
		t.Errorf("valid single citation rejected: %v", err)
	}
	if err := validateCitations(nil, 1); err == nil {
		t.Error("zero citations with minCount 1 (discovery path) accepted, want rejection")
	}

	cases := []struct {
		name string
		cs   []citationArg
	}{
		{"bad kind", []citationArg{{Kind: "blob", Ref: "f"}}},
		{"empty kind", []citationArg{{Kind: "", Ref: "f"}}},
		{"empty ref", []citationArg{{Kind: "file", Ref: ""}}},
		{"51 citations", make([]citationArg, maxDiscoveryCitations+1)},
		{"oversized excerpt", []citationArg{{Kind: "file", Ref: "f", Excerpt: strings.Repeat("a", maxCitationExcerptBytes+1)}}},
		{"second citation bad", []citationArg{{Kind: "file", Ref: "ok"}, {Kind: "url", Ref: ""}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateCitations(tc.cs, 0); err == nil {
				t.Errorf("%s: expected rejection at minCount 0, got nil", tc.name)
			}
			// A citation malformed enough to fail at minCount 0 must also fail
			// at minCount 1 — the discovery path is a strict superset of the
			// memory path's per-entry checks, differing only in the floor.
			if err := validateCitations(tc.cs, 1); err == nil {
				t.Errorf("%s: expected rejection at minCount 1, got nil", tc.name)
			}
		})
	}

	// The handler-level rejection: a malformed citation on store_memory is
	// rejected before any embed or store work (validateCitations runs first).
	d := &deps{} // no embedder/store wired — a call that reached Embed would panic
	ctx := authedContext(t, "sub-cite-invalid")
	if _, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{
		Content: "x", Scope: "s", Source: "user-said", Category: "gotcha",
		Citations: []citationArg{{Kind: "not-a-kind", Ref: "f"}},
	}); err == nil {
		t.Error("storeMemory with an invalid citation kind: want error, got nil")
	}
}

// TestSearchListMemoryCompactViewOmitsCitations is the MCP-side companion to
// TestConnectCompactViewOmitsCitations (D-07). It currently holds by
// construction — recallView (summary.go) is a hand-written allow-list struct
// with no citations field, so shapeRecall's full=false branch cannot leak
// citations no matter what store.Memory carries — but this test is what
// keeps a future field added to recallView from silently reintroducing the
// Connect-side leak this phase just closed on the other transport. Drives
// the exact shapeRecall call the search_memory/list_memory tool closures use
// (tools.go), over real search_memory/list_memory handler results.
func TestSearchListMemoryCompactViewOmitsCitations(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-mcp-compact-cites")
	c := callerFor(ctx, t)
	scope := "iso-test:project:mcp-compact-cites"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-mcp-compact-cites")))
	}()

	cites := citationFixture()
	id, _, err := d.storeMemory(ctx, c, storeArgs{
		Content: "citation-carrying record for MCP compact-view test", Scope: scope,
		Source: "agent-inferred", Category: "decision", Citations: cites,
	})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}

	assertNoCitationsKey := func(t *testing.T, v any) {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if strings.Contains(string(b), `"citations"`) {
			t.Errorf("compact view JSON carries a citations key: %s", b)
		}
	}
	assertHasCitations := func(t *testing.T, v any) {
		t.Helper()
		m, ok := v.(store.Memory)
		if !ok {
			t.Fatalf("full=true item is %T, want store.Memory", v)
		}
		if len(m.Citations) != len(cites) {
			t.Fatalf("full=true: Citations = %+v, want %d entries", m.Citations, len(cites))
		}
	}
	findByID := func(t *testing.T, items []any, get func(any) string) any {
		t.Helper()
		for _, it := range items {
			if get(it) == id {
				return it
			}
		}
		t.Fatalf("seeded record %s not found among %d items", id, len(items))
		return nil
	}
	idOf := func(v any) string {
		if rv, ok := v.(recallView); ok {
			return rv.ID
		}
		if m, ok := v.(store.Memory); ok {
			return m.ID
		}
		return ""
	}

	hits, err := hitsOf(d.searchMemory(ctx, c, coreSearchRequest{Scope: scope, Query: "citation-carrying record", K: 10}))
	if err != nil {
		t.Fatalf("searchMemory: %v", err)
	}
	compactSearch := shapeRecall(hits, false, d.summaryMaxChars)
	assertNoCitationsKey(t, findByID(t, compactSearch, idOf))
	fullSearch := shapeRecall(hits, true, d.summaryMaxChars)
	assertHasCitations(t, findByID(t, fullSearch, idOf))

	// 04-05: coreListRequest.Full must be set to fetch the record this test
	// then shapes as full — Store.List's own default fetch is summary-shaped
	// now (content/citations excluded), so a caller-side shapeRecall(...,
	// true, ...) has nothing to render unless the FETCH itself also asked
	// for the full view.
	listRes, err := d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 50, Full: true})
	if err != nil {
		t.Fatalf("listMemory: %v", err)
	}
	compactList := shapeRecall(listRes.Memories, false, d.summaryMaxChars)
	assertNoCitationsKey(t, findByID(t, compactList, idOf))
	fullList := shapeRecall(listRes.Memories, true, d.summaryMaxChars)
	assertHasCitations(t, findByID(t, fullList, idOf))
}

// TestCitationsNotAutoPopulated is the falsifiable form of SC1's
// never-auto-populated clause: a record whose content deliberately LOOKS
// citation-rich (file-path-like, URL-like, and commit-SHA-like text) but
// supplies no citations argument must come back from get_memory with an
// empty citation slice. No code path infers, extracts, or synthesizes a
// citation from content — this is the project's no-auto-extraction invariant
// pinned as a test, not merely a design intent.
func TestCitationsNotAutoPopulated(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-no-auto-cite")
	c := callerFor(ctx, t)
	scope := "iso-test:project:no-auto-cite"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-no-auto-cite")))
	}()

	id, _, err := d.storeMemory(ctx, c, storeArgs{
		Content: "see internal/server/tools.go:673 (commit deadbeefcafefeed1234567890abcdef12345678) " +
			"and https://pkg.go.dev/github.com/seanb4t/engram for details",
		Scope: scope, Source: "agent-inferred", Category: "decision",
		// No Citations field supplied.
	})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}
	got, err := d.getMemory(ctx, c, idArgs{ID: id})
	if err != nil {
		t.Fatalf("getMemory: %v", err)
	}
	if len(got.Citations) != 0 {
		t.Fatalf("citations were auto-populated from content: %+v", got.Citations)
	}
}

// TestUpdateMemoryReStampsEmbedderIdentityHandler proves the re-embed path
// (updateMemory -> Store.Update -> Upsert) RE-stamps the identity, not only
// the initial write: the seed record carries a stale identity, and after
// updateMemory runs with a new d.embedderIdentity, the persisted record must
// carry the NEW value.
func TestUpdateMemoryReStampsEmbedderIdentityHandler(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:identity-update"
	id := "e7e7e7e7-0000-0000-0000-000000000001"
	defer func() { cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous())) }()

	seed := store.Memory{
		ID: id, Content: "v1", Scope: scope, Owner: "", CreatedAt: timeNow(),
		EmbedderIdentity: "v1:stalestalestale0",
	}
	if err := d.st.Upsert(ctx, seed, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed: %v", err)
	}

	d.embedderIdentity = "v1:deadbeefdeadbeef"
	if _, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: id, Content: strp("v2")}); err != nil {
		t.Fatalf("updateMemory: %v", err)
	}
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get after updateMemory: %v", err)
	}
	if got.EmbedderIdentity != "v1:deadbeefdeadbeef" {
		t.Errorf("updateMemory did not re-stamp embedder identity on re-embed: got %q, want %q", got.EmbedderIdentity, "v1:deadbeefdeadbeef")
	}
}

// TestStoreMemoryMintsAndReturnsShortID pins that storeMemory mints a short_id
// (after embed) and both returns it and persists it on the record.
func TestStoreMemoryMintsAndReturnsShortID(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "owner-A")
	id, sid, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "hello", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatal(err)
	}
	if len(sid) != shortid.Length {
		t.Fatalf("short id %q", sid)
	}
	got, err := d.st.Get(context.Background(), id)
	if err != nil || got.ShortID != sid {
		t.Fatalf("persisted short id %q != returned %q (err %v)", got.ShortID, sid, err)
	}
}

// TestStoreMemoryNoKeyAlwaysFresh pins SC5: omitting idempotency_key preserves
// today's behavior byte-for-byte — two keyless calls with identical content
// each mint a fresh, DISTINCT random uuid.NewString() id. Adding the
// IdempotencyKey field must not perturb this.
func TestStoreMemoryNoKeyAlwaysFresh(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "owner-nokey")
	scope := "iso-test:project:idempotency-nokey"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(context.Background(), scope, store.Authenticated("owner-nokey")))
	}()

	args := storeArgs{Content: "no key here", Scope: scope, Source: "user-said", Category: "gotcha"}
	id1, _, err := d.storeMemory(ctx, callerFor(ctx, t), args)
	if err != nil {
		t.Fatalf("storeMemory (first): %v", err)
	}
	id2, _, err := d.storeMemory(ctx, callerFor(ctx, t), args)
	if err != nil {
		t.Fatalf("storeMemory (second): %v", err)
	}
	if id1 == id2 {
		t.Fatalf("two keyless store_memory calls with identical content minted the SAME id %q; want distinct fresh ids (SC5)", id1)
	}
}

// TestStoreMemoryIdempotencyKeyTooLarge pins IN-01: an oversized
// idempotency_key is rejected before it is ever hashed into the point ID or
// touches the store — no Qdrant/embedder round trip needed, consistent with
// the size-bound discipline storeDiscoveryArgs already enforces for other
// client-supplied strings in this file.
func TestStoreMemoryIdempotencyKeyTooLarge(t *testing.T) {
	d := &deps{}
	ctx := authedContext(t, "sub-A")
	a := storeArgs{
		Content: "x", Scope: "cap:project:x", Source: "user-said", Category: "decision",
		IdempotencyKey: strings.Repeat("k", maxIdempotencyKeyBytes+1),
	}
	_, _, err := d.storeMemory(ctx, callerFor(ctx, t), a)
	if err == nil {
		t.Fatal("oversized idempotency_key should be rejected, got nil error")
	}
	if !errors.Is(err, store.ErrInvalidArgument) {
		t.Fatalf("error = %v, want wrapping store.ErrInvalidArgument", err)
	}
}

// TestStoreMemoryIdempotentReplayReturnsOriginal pins SC1: a keyed store_memory
// call, repeated with identical content, returns the ORIGINAL (id, short_id)
// unchanged — no duplicate point, and zero side-effects (no second Embed).
func TestStoreMemoryIdempotentReplayReturnsOriginal(t *testing.T) {
	d, st := testDepsWithStore(t)
	spy := &countingEmbedder{}
	d.em = spy
	ctx := authedContext(t, "owner-replay")
	scope := "iso-test:project:idempotency-replay"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-replay")))
	}()

	args := storeArgs{
		Content: "replay me", Scope: scope, Source: "user-said", Category: "gotcha",
		IdempotencyKey: "key-1",
	}
	id1, sid1, err := d.storeMemory(ctx, callerFor(ctx, t), args)
	if err != nil {
		t.Fatalf("storeMemory (first): %v", err)
	}
	if spy.calls != 1 {
		t.Fatalf("first call: embed calls = %d, want 1", spy.calls)
	}

	id2, sid2, err := d.storeMemory(ctx, callerFor(ctx, t), args)
	if err != nil {
		t.Fatalf("storeMemory (replay): %v", err)
	}
	if id2 != id1 || sid2 != sid1 {
		t.Fatalf("replay returned a different record: (id=%q,sid=%q), want (id=%q,sid=%q)", id2, sid2, id1, sid1)
	}
	if spy.calls != 1 {
		t.Fatalf("replay triggered an embed call: embed calls = %d, want still 1 (zero side-effects, SC1)", spy.calls)
	}

	_, total, _, err := st.List(ctx, scope, store.Authenticated("owner-replay"), store.ListOptions{Limit: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 1 {
		t.Fatalf("store holds %d points for scope %q, want exactly 1 (no duplicate, SC1)", total, scope)
	}
}

// TestStoreMemoryIdempotentReplayRejectsMismatch pins SC2: same key + same
// owner + different content is rejected with store.ErrIdempotencyConflict
// (errors.Is true) — never a silent overwrite, never a 404 — and the original
// record is left unchanged.
func TestStoreMemoryIdempotentReplayRejectsMismatch(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "owner-mismatch")
	scope := "iso-test:project:idempotency-mismatch"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-mismatch")))
	}()

	first := storeArgs{
		Content: "original content", Scope: scope, Source: "user-said", Category: "gotcha",
		IdempotencyKey: "key-mismatch",
	}
	id1, _, err := d.storeMemory(ctx, callerFor(ctx, t), first)
	if err != nil {
		t.Fatalf("storeMemory (first): %v", err)
	}

	second := first
	second.Content = "DIFFERENT content"
	_, _, err = d.storeMemory(ctx, callerFor(ctx, t), second)
	if !errors.Is(err, store.ErrIdempotencyConflict) {
		t.Fatalf("mismatch: want errors.Is(err, store.ErrIdempotencyConflict), got %v", err)
	}

	got, gerr := st.Get(ctx, id1)
	if gerr != nil {
		t.Fatalf("Get after mismatch: %v", gerr)
	}
	if got.Content != "original content" {
		t.Fatalf("original record content was mutated by the rejected replay: got %q, want %q", got.Content, "original content")
	}
}

// TestStoreMemoryIdempotentKeyScopedPerOwner pins SC3 (Pitfall 2 matrix): two
// distinct owners using the IDENTICAL idempotency_key value and identical
// content get two independent records — owner is baked into the deterministic
// point-ID hash, so cross-owner collision is structurally impossible, not
// filter-enforced (D-09).
func TestStoreMemoryIdempotentKeyScopedPerOwner(t *testing.T) {
	d, st := testDepsWithStore(t)
	scope := "iso-test:project:idempotency-cross-owner"
	ctxA := authedContext(t, "owner-idem-A")
	ctxB := authedContext(t, "owner-idem-B")
	defer func() {
		cleanupErr(t, "DeleteAll A "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-idem-A")))
		cleanupErr(t, "DeleteAll B "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-idem-B")))
	}()

	args := storeArgs{
		Content: "shared key content", Scope: scope, Source: "user-said", Category: "gotcha",
		IdempotencyKey: "same-key-both-owners",
	}
	idA, _, err := d.storeMemory(ctxA, callerFor(ctxA, t), args)
	if err != nil {
		t.Fatalf("storeMemory (owner A): %v", err)
	}
	idB, _, err := d.storeMemory(ctxB, callerFor(ctxB, t), args)
	if err != nil {
		t.Fatalf("storeMemory (owner B): %v", err)
	}
	if idA == idB {
		t.Fatalf("two owners with the identical idempotency_key collided on id %q; want structurally distinct ids (SC3)", idA)
	}

	gotA, err := st.Get(context.Background(), idA)
	if err != nil || gotA.Owner != "owner-idem-A" {
		t.Fatalf("owner A record: owner=%q err=%v", gotA.Owner, err)
	}
	gotB, err := st.Get(context.Background(), idB)
	if err != nil || gotB.Owner != "owner-idem-B" {
		t.Fatalf("owner B record: owner=%q err=%v", gotB.Owner, err)
	}

	itemsA, _, _, err := st.List(ctxA, scope, store.Authenticated("owner-idem-A"), store.ListOptions{Limit: 10})
	if err != nil {
		t.Fatalf("List (owner A): %v", err)
	}
	for _, m := range itemsA {
		if m.ID == idB {
			t.Fatalf("owner A's List leaked owner B's record %q", idB)
		}
	}
}

// TestStoreMemoryIdempotentConcurrentIdenticalOnePoint pins SC4 (Pitfall 3): N
// concurrent identical (same key + same content) store_memory calls resolve to
// exactly one Qdrant point — the deterministic-ID Upsert is the sole isolation
// primitive, no application lock, no search-then-insert TOCTOU check. Must run
// under `go test -race`. Per D-12, this asserts ONLY the no-duplicate
// invariant, never reject-under-simultaneous-mismatch.
func TestStoreMemoryIdempotentConcurrentIdenticalOnePoint(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "owner-concurrent")
	scope := "iso-test:project:idempotency-concurrent"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-concurrent")))
	}()
	c := callerFor(ctx, t)

	args := storeArgs{
		Content: "concurrent identical", Scope: scope, Source: "user-said", Category: "gotcha",
		IdempotencyKey: "concurrent-key",
	}

	const n = 20
	type result struct {
		id, shortID string
		err         error
	}
	results := make(chan result, n)
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, sid, err := d.storeMemory(ctx, c, args)
			results <- result{id, sid, err}
		}()
	}
	wg.Wait()
	close(results)

	var firstID string
	for r := range results {
		if r.err != nil {
			t.Fatalf("storeMemory (concurrent): %v", r.err)
		}
		if firstID == "" {
			firstID = r.id
		} else if r.id != firstID {
			t.Fatalf("concurrent identical keyed calls minted DIFFERENT ids: %q vs %q (SC4 no-duplicate invariant violated)", firstID, r.id)
		}
	}

	_, total, _, err := st.List(ctx, scope, store.Authenticated("owner-concurrent"), store.ListOptions{Limit: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 1 {
		t.Fatalf("store holds %d points after %d concurrent identical keyed calls, want exactly 1 (SC4)", total, n)
	}
}

// TestStoreMemoryIdempotentConcurrentMismatchConvergesOnePoint pins the D-12
// honest-concurrency boundary (fovea review, PR #404): under true simultaneity,
// N keyed store_memory calls that share one idempotency key but carry DIFFERENT
// content converge to exactly one Qdrant point — no duplicate, no corruption.
// The mismatch reject is best-effort: a racer that observes the already-written
// point rejects with store.ErrIdempotencyConflict, while racers that pass the
// pre-write existence check before any Upsert land as last-writer-wins. The
// safety invariant (one point, intact content) always holds. This is the
// deliberately-accepted boundary documented as R-24-02 in 24-SECURITY.md; a
// deterministic "reject always fires" guarantee would require per-point
// locking/singleflight we intentionally did not add.
func TestStoreMemoryIdempotentConcurrentMismatchConvergesOnePoint(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "owner-mismatch")
	scope := "iso-test:project:idempotency-mismatch"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-mismatch")))
	}()
	c := callerFor(ctx, t)

	const n = 20
	type result struct {
		id  string
		err error
	}
	results := make(chan result, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// Same key, DISTINCT content per racer — every fingerprint differs.
			args := storeArgs{
				Content: fmt.Sprintf("mismatch content %d", i), Scope: scope,
				Source: "user-said", Category: "gotcha", IdempotencyKey: "mismatch-key",
			}
			id, _, err := d.storeMemory(ctx, c, args)
			results <- result{id, err}
		}(i)
	}
	wg.Wait()
	close(results)

	var winnerID string
	successes := 0
	for r := range results {
		switch {
		case r.err == nil:
			successes++
			// All racers share (owner, scope, key) → one deterministic point ID.
			if winnerID == "" {
				winnerID = r.id
			} else if r.id != winnerID {
				t.Fatalf("successful concurrent mismatch calls returned DIFFERENT ids: %q vs %q", winnerID, r.id)
			}
		case errors.Is(r.err, store.ErrIdempotencyConflict):
			// Best-effort reject — acceptable under D-12.
		default:
			t.Fatalf("storeMemory (concurrent mismatch): unexpected error: %v", r.err)
		}
	}
	if successes == 0 {
		t.Fatal("no concurrent mismatch call succeeded — expected at least one last-writer-wins winner")
	}

	// Safety invariant: exactly one point, content intact (one of the submitted
	// values, never a partial/corrupt/merged write).
	items, total, _, err := st.List(ctx, scope, store.Authenticated("owner-mismatch"), store.ListOptions{Limit: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("store holds %d points (len=%d) after %d concurrent mismatch keyed calls, want exactly 1 (D-12 converge-to-one)", total, len(items), n)
	}
	if got := items[0].Content; !strings.HasPrefix(got, "mismatch content ") {
		t.Fatalf("stored content %q is not one of the submitted values — possible corruption (D-12 last-writer-wins expected)", got)
	}
}

// TestScheduleMemoryIdempotentIgnoresWindowChange documents and pins the
// conscious resolution of RESEARCH Open Question 1: the schedule window
// (not_before/not_after) is EXCLUDED from the D-07 content fingerprint. A
// replay with the same key + identical storeArgs content but a CHANGED window
// returns the original record with its ORIGINAL window unchanged — this is an
// intentional, tested decision, not an oversight.
func TestScheduleMemoryIdempotentIgnoresWindowChange(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "owner-window")
	scope := "iso-test:project:idempotency-window"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-window")))
	}()

	base := storeArgs{
		Content: "windowed content", Scope: scope, Source: "user-said", Category: "gotcha",
		IdempotencyKey: "window-key",
	}
	firstNotAfter := timeNow().Add(1 * time.Hour).Format(time.RFC3339)
	id1, sid1, err := d.scheduleMemory(ctx, callerFor(ctx, t), scheduleArgs{storeArgs: base, NotAfter: firstNotAfter})
	if err != nil {
		t.Fatalf("scheduleMemory (first): %v", err)
	}

	secondNotAfter := timeNow().Add(48 * time.Hour).Format(time.RFC3339)
	id2, sid2, err := d.scheduleMemory(ctx, callerFor(ctx, t), scheduleArgs{storeArgs: base, NotAfter: secondNotAfter})
	if err != nil {
		t.Fatalf("scheduleMemory (replay with different window): %v", err)
	}
	if id2 != id1 || sid2 != sid1 {
		t.Fatalf("replay with a changed window minted a different record: (id=%q,sid=%q), want (id=%q,sid=%q)", id2, sid2, id1, sid1)
	}

	got, err := st.Get(ctx, id1)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	wantNotAfter, perr := time.Parse(time.RFC3339, firstNotAfter)
	if perr != nil {
		t.Fatalf("parse firstNotAfter: %v", perr)
	}
	if got.NotAfter == nil || !got.NotAfter.Equal(wantNotAfter) {
		t.Fatalf("original schedule window was overwritten by the replay: got NotAfter=%v, want %v (window excluded from replay fingerprint, D-07/Open Question 1)", got.NotAfter, wantNotAfter)
	}
}

// TestScheduleMemoryIdempotentRetryAfterWindowLapses pins WR-02: a delayed
// retry of an already-successful schedule_memory call must be recognized as
// a replay even when its (unchanged) not_after value is no longer in the
// future by the time the retry lands — checkIdempotentReplay must run BEFORE
// parseWindow's future-only check, not after, or the retry is wrongly
// rejected with ErrInvalidArgument instead of returning the original record.
func TestScheduleMemoryIdempotentRetryAfterWindowLapses(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "owner-retry")
	scope := "iso-test:project:idempotency-retry-lapse"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-retry")))
	}()

	clockNow := time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
	d.now = func() time.Time { return clockNow }

	base := storeArgs{
		Content: "retry after window lapses", Scope: scope, Source: "user-said", Category: "gotcha",
		IdempotencyKey: "retry-lapse-key",
	}
	notAfter := clockNow.Add(1 * time.Hour).Format(time.RFC3339)

	id1, sid1, err := d.scheduleMemory(ctx, callerFor(ctx, t), scheduleArgs{storeArgs: base, NotAfter: notAfter})
	if err != nil {
		t.Fatalf("scheduleMemory (first): %v", err)
	}

	// Advance the injected clock PAST the original not_after — the client's
	// retry (lost response, network partition, etc.) lands late enough that
	// the SAME not_after value is no longer in the future.
	clockNow = clockNow.Add(2 * time.Hour)

	id2, sid2, err := d.scheduleMemory(ctx, callerFor(ctx, t), scheduleArgs{storeArgs: base, NotAfter: notAfter})
	if err != nil {
		t.Fatalf("scheduleMemory (delayed retry, same not_after now in the past): %v (WR-02: must resolve as a replay, not a parseWindow rejection)", err)
	}
	if id2 != id1 || sid2 != sid1 {
		t.Fatalf("delayed retry minted a different record: (id=%q,sid=%q), want (id=%q,sid=%q)", id2, sid2, id1, sid1)
	}
}

// TestCheckIdempotentReplayCrossToolNamespaceShared pins IN-01: store_memory
// and schedule_memory share the SAME idempotency-key namespace — the point ID
// is derived from (owner, scope, key) alone, with no tool discriminator. A
// store_memory call followed by a schedule_memory retry reusing the same
// scope+key+content is a cross-tool replay: it returns the ORIGINAL
// (unscheduled) record with no window ever applied, not an error and not a
// newly scheduled record. This is intentional (D-07/D-08 lock the point-ID
// hash input) — this test pins the CURRENT documented behavior so a future
// change to either handler can't silently alter it unnoticed.
func TestCheckIdempotentReplayCrossToolNamespaceShared(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "owner-cross-tool")
	scope := "iso-test:project:idempotency-cross-tool"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-cross-tool")))
	}()

	base := storeArgs{
		Content: "cross-tool shared key", Scope: scope, Source: "user-said", Category: "gotcha",
		IdempotencyKey: "cross-tool-key",
	}

	storeID, storeSID, err := d.storeMemory(ctx, callerFor(ctx, t), base)
	if err != nil {
		t.Fatalf("storeMemory (first): %v", err)
	}

	notAfter := timeNow().Add(1 * time.Hour).Format(time.RFC3339)
	schedID, schedSID, err := d.scheduleMemory(ctx, callerFor(ctx, t), scheduleArgs{storeArgs: base, NotAfter: notAfter})
	if err != nil {
		t.Fatalf("scheduleMemory (cross-tool replay of a store_memory key): %v", err)
	}
	if schedID != storeID || schedSID != storeSID {
		t.Fatalf("cross-tool replay minted a different record: (id=%q,sid=%q), want the original store_memory record (id=%q,sid=%q)", schedID, schedSID, storeID, storeSID)
	}

	got, err := st.Get(ctx, storeID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.NotAfter != nil {
		t.Fatalf("cross-tool replay applied a schedule window to a store_memory-created record: NotAfter=%v, want nil (original record has no window)", got.NotAfter)
	}
}

// TestStoreMemoryEnqueuesOnSuccess pins SC#1: a successful storeMemory
// enqueues the record id for async summary fill, and the worker drains it —
// asserted deterministically via the Wait() drain seam (no time.Sleep).
func TestStoreMemoryEnqueuesOnSuccess(t *testing.T) {
	var mu sync.Mutex
	var handled []string
	d := testDepsWithSummaryQueue(t, 2, 8, func(_ context.Context, id string) error {
		mu.Lock()
		handled = append(handled, id)
		mu.Unlock()
		return nil
	})
	ctx := authedContext(t, "sub-enqueue")
	scope := "iso-test:project:store-enqueue"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(context.Background(), scope, store.Authenticated("sub-enqueue")))
	}()

	id, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "enqueue me", Scope: scope, Source: "user-said", Category: "gotcha"})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}
	d.summaryQueue.Wait()

	mu.Lock()
	defer mu.Unlock()
	if len(handled) != 1 || handled[0] != id {
		t.Fatalf("fill handled %v, want exactly [%q]", handled, id)
	}
}

// TestStoreMemoryReturnsWhenSummarizerHangs pins SC#2: the write path is
// never on the synchronous summarizer path. With a fill that blocks
// indefinitely, storeMemory must still return success promptly — enqueue is a
// fire-and-forget, non-blocking tryEnqueue.
func TestStoreMemoryReturnsWhenSummarizerHangs(t *testing.T) {
	block := make(chan struct{})
	defer close(block)
	d := testDepsWithSummaryQueue(t, 1, 4, func(ctx context.Context, _ string) error {
		select {
		case <-block:
		case <-ctx.Done():
		}
		return ctx.Err()
	})
	ctx := authedContext(t, "sub-hang")
	scope := "iso-test:project:store-hang"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(context.Background(), scope, store.Authenticated("sub-hang")))
	}()

	done := make(chan error, 1)
	go func() {
		_, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "hangs summarizer", Scope: scope, Source: "user-said", Category: "gotcha"})
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("storeMemory: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("storeMemory did not return promptly while the summarizer fill hung (SC#2)")
	}
}

// TestDiscoveryAndRuleNeverEnqueue pins D-06: store_discovery and store_rule
// own their own summaries and must never enqueue for async fill, even with a
// live queue wired in.
func TestDiscoveryAndRuleNeverEnqueue(t *testing.T) {
	var enqueued atomic.Int64
	d := testDepsWithSummaryQueue(t, 1, 8, func(context.Context, string) error {
		enqueued.Add(1)
		return nil
	})

	discCtx := context.Background()
	discScope := "discovery:repo:negative-space-test"
	defer func() {
		cleanupErr(t, "DeleteAll "+discScope, d.st.DeleteAll(discCtx, discScope, store.Anonymous()))
	}()
	if _, _, err := d.storeDiscovery(discCtx, callerFor(discCtx, t), storeDiscoveryArgs{
		Content: "never enqueues a discovery", Kind: "fact", Scope: discScope,
		Citations: []citationArg{{Kind: "file", Ref: "a.go"}},
	}); err != nil {
		t.Fatalf("storeDiscovery: %v", err)
	}

	ruleCtx := authedContext(t, "sub-rule-no-enqueue")
	ruleScope := "rule:project:negative-space-test"
	defer func() {
		cleanupErr(t, "DeleteAll "+ruleScope, d.st.DeleteAll(ruleCtx, ruleScope, store.Authenticated("sub-rule-no-enqueue")))
	}()
	if _, _, err := d.storeRule(ruleCtx, callerFor(ruleCtx, t), storeRuleArgs{
		Content: "never enqueue rules", Scope: ruleScope, Summary: "no enqueue",
	}); err != nil {
		t.Fatalf("storeRule: %v", err)
	}

	d.summaryQueue.Wait()
	if n := enqueued.Load(); n != 0 {
		t.Errorf("discovery/rule enqueued %d fills, want 0 (D-06 negative space)", n)
	}
}

// upsertFailStore wraps a memStore and overrides only Upsert to return an
// injected error — every other method delegates to the embedded store. It
// exists to make the Upsert-failure branch reachable in tests: spyStore's
// Upsert (fakestore_test.go) always returns nil and has no error-injection
// hook.
type upsertFailStore struct {
	memStore
	err error
}

func (s *upsertFailStore) Upsert(context.Context, store.Memory, []float32) error {
	return s.err
}

// TestPersistAndEnqueueSkipsEnqueueOnUpsertFailure pins the IN-01 (D-05)
// ordering invariant: an enqueue happens only after a confirmed-successful
// Upsert, and never on a failed one, for BOTH storeMemory and
// scheduleMemory. Qdrant-free (spyStore-backed): asserts absence
// deterministically via the Wait() drain seam, no time.Sleep.
//
// This is a characterization test (behavior-preserving refactor, not
// RED->GREEN): it was written and confirmed passing against the
// UN-refactored duplicated-block code before the persistAndEnqueue
// extraction landed, and re-confirmed passing after — see
// 21-02-SUMMARY.md.
func TestPersistAndEnqueueSkipsEnqueueOnUpsertFailure(t *testing.T) {
	injectedErr := errors.New("upsert boom")

	var enqueued atomic.Int64
	q := newSummaryQueue(1, 8, 5*time.Second, nil, func(context.Context, string) error {
		enqueued.Add(1)
		return nil
	})
	q.Start(context.Background())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		q.Shutdown(ctx)
	})

	_, sp := newSpyDeps()
	failing := &upsertFailStore{memStore: sp, err: injectedErr}
	d := &deps{st: failing, em: fakeEmbedder{}, summaryQueue: q}

	c := caller{Subj: store.Authenticated("actor-fail"), Actor: "actor-fail"}

	t.Run("storeMemory", func(t *testing.T) {
		_, _, err := d.storeMemory(context.Background(), c, storeArgs{
			Content: "should not persist", Scope: "s", Category: "gotcha", Source: "user-said",
		})
		if !errors.Is(err, injectedErr) {
			t.Fatalf("storeMemory error = %v, want %v", err, injectedErr)
		}
	})

	t.Run("scheduleMemory", func(t *testing.T) {
		_, _, err := d.scheduleMemory(context.Background(), c, scheduleArgs{
			storeArgs: storeArgs{Content: "should not persist", Scope: "s", Category: "decision", Source: "user-said"},
			NotAfter:  timeNow().Add(time.Hour).Format(time.RFC3339),
		})
		if !errors.Is(err, injectedErr) {
			t.Fatalf("scheduleMemory error = %v, want %v", err, injectedErr)
		}
	})

	q.Wait()
	if n := enqueued.Load(); n != 0 {
		t.Fatalf("enqueued %d fills after a failing Upsert, want 0 (D-05 ordering invariant)", n)
	}
}

// TestUpdateMemoryStaleSummaryGuard pins that updateMemory rejects a content
// change when a caller-authored summary would go stale and the caller did not
// address it (errStaleSummary). Integration: needs Qdrant.
func TestUpdateMemoryStaleSummaryGuard(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-stale")

	id := "e0000000-0000-0000-0000-000000000001"
	scope := "stale:project:summary"
	m := store.Memory{
		ID: id, Content: "original content", Scope: scope,
		Category: "convention", Source: "agent-inferred",
		Owner: "sub-stale", Summary: "hand-written", SummarySource: store.SummarySourceClient,
		CreatedAt: timeNow(),
	}
	if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete "+id, d.st.Delete(context.Background(), id, store.Authenticated("sub-stale")))
	})

	// Change content but omit summary — must be rejected with errStaleSummary.
	_, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{
		ID:      id,
		Content: strp("changed content"),
	})
	if !errors.Is(err, errStaleSummary) {
		t.Errorf("updateMemory with changed content + unaddressed client summary: want errStaleSummary, got %v", err)
	}
}

func TestValidateStoreDiscovery(t *testing.T) {
	good := storeDiscoveryArgs{
		Content: "x", Kind: "map", Scope: "discovery:repo:X",
		Citations: []citationArg{{Kind: "file", Ref: "f.go"}},
	}
	if err := validateStoreDiscovery(good); err != nil {
		t.Errorf("valid args rejected: %v", err)
	}
	const sc = "discovery:repo:X"
	cite := []citationArg{{Kind: "file", Ref: "f"}}
	bad := []struct {
		name string
		a    storeDiscoveryArgs
	}{
		{"bad kind", storeDiscoveryArgs{Content: "x", Kind: "blob", Scope: sc, Citations: cite}},
		{"empty kind", storeDiscoveryArgs{Content: "x", Kind: "", Scope: sc, Citations: cite}},
		{"no citations", storeDiscoveryArgs{Content: "x", Kind: "fact", Scope: sc}},
		{"empty content", storeDiscoveryArgs{Content: "", Kind: "fact", Scope: sc, Citations: cite}},
		{"empty scope", storeDiscoveryArgs{Content: "x", Kind: "fact", Scope: "", Citations: cite}},
		{"non-discovery scope", storeDiscoveryArgs{Content: "x", Kind: "fact", Scope: "repo:X", Citations: cite}},
		{"empty citation ref", storeDiscoveryArgs{Content: "x", Kind: "fact", Scope: sc, Citations: []citationArg{{Kind: "file", Ref: ""}}}},
		{"invalid citation kind", storeDiscoveryArgs{Content: "x", Kind: "fact", Scope: sc, Citations: []citationArg{{Kind: "blob", Ref: "f"}}}},
		{"empty citation kind", storeDiscoveryArgs{Content: "x", Kind: "fact", Scope: sc, Citations: []citationArg{{Kind: "", Ref: "f"}}}},
		{"second citation bad", storeDiscoveryArgs{Content: "x", Kind: "fact", Scope: sc, Citations: []citationArg{{Kind: "file", Ref: "ok"}, {Kind: "url", Ref: ""}}}},
		{"content too large", storeDiscoveryArgs{Content: strings.Repeat("a", maxDiscoveryContentBytes+1), Kind: "fact", Scope: sc, Citations: cite}},
		{"too many citations", storeDiscoveryArgs{Content: "x", Kind: "fact", Scope: sc, Citations: make([]citationArg, maxDiscoveryCitations+1)}},
		{"excerpt too large", storeDiscoveryArgs{Content: "x", Kind: "fact", Scope: sc, Citations: []citationArg{{Kind: "file", Ref: "f", Excerpt: strings.Repeat("a", maxCitationExcerptBytes+1)}}}},
	}
	for _, tc := range bad {
		if err := validateStoreDiscovery(tc.a); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
	}
}

// TestAnonReadIsolationHandlers verifies that handler methods called with an
// anonymous context (context.Background() → sub=="") return anonymous-bucket
// records (explicit owner=="") but NOT owner-stamped shared records, satisfying
// the acceptance criteria for the anonymous-bucket read restriction through the
// full handler→store path. Integration: needs Qdrant.
func TestAnonReadIsolationHandlers(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:anon-handler"

	ownerlessID := "a0000000-0000-0000-0000-000000000001"
	sharedID := "a0000000-0000-0000-0000-000000000002"

	// Seed anonymous-bucket record (explicit owner=="").
	ownerless := store.Memory{
		ID: ownerlessID, Content: "ownerless content", Scope: scope,
		Owner: "", Visibility: "private", Category: "convention",
		Source: "agent-inferred", CreatedAt: timeNow(),
	}
	if err := d.st.Upsert(ctx, ownerless, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed ownerless: %v", err)
	}

	// Seed owner-stamped shared record.
	shared := store.Memory{
		ID: sharedID, Content: "shared content", Scope: scope,
		Owner: "sub-owner", Visibility: "shared", Category: "convention",
		Source: "agent-inferred", CreatedAt: timeNow(),
	}
	if err := d.st.Upsert(ctx, shared, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed shared: %v", err)
	}

	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous())) // removes ownerless record
		cleanupErr(t, "Delete "+sharedID, d.st.Delete(ctx, sharedID, store.Authenticated("sub-owner")))
	}()

	anonCaller := callerFor(ctx, t)

	// searchMemory with anonymous context must return ownerless, not shared.
	hits, err := hitsOf(d.searchMemory(ctx, anonCaller, coreSearchRequest{Query: "content", Scope: scope, K: 10}))
	if err != nil {
		t.Fatalf("searchMemory: %v", err)
	}
	foundOwnerless, foundShared := false, false
	for _, m := range hits {
		if m.ID == ownerlessID {
			foundOwnerless = true
		}
		if m.ID == sharedID {
			foundShared = true
		}
	}
	if !foundOwnerless {
		t.Error("searchMemory: ownerless record not returned for anonymous caller")
	}
	if foundShared {
		t.Error("searchMemory: owner-stamped shared record must not be returned to anonymous caller")
	}

	// list_memory handler with anonymous context must return ownerless, not shared.
	res, err := d.listMemory(ctx, anonCaller, coreListRequest{Scope: scope, Limit: 10})
	if err != nil {
		t.Fatalf("listMemory: %v", err)
	}
	foundOwnerless, foundShared = false, false
	for _, mem := range res.Memories {
		if mem.ID == ownerlessID {
			foundOwnerless = true
		}
		if mem.ID == sharedID {
			foundShared = true
		}
	}
	if !foundOwnerless {
		t.Error("List: ownerless record not returned for anonymous caller")
	}
	if foundShared {
		t.Error("List: owner-stamped shared record must not be returned to anonymous caller")
	}

	// get_memory (GetReadable) on the shared record must return not-found for anon.
	if _, err := d.st.GetReadable(ctx, sharedID, store.Anonymous()); err == nil {
		t.Error("GetReadable: anonymous caller must not read owner-stamped shared record")
	}

	// get_memory on the ownerless record must succeed for anon.
	if _, err := d.st.GetReadable(ctx, ownerlessID, store.Anonymous()); err != nil {
		t.Errorf("GetReadable: anonymous caller must read ownerless record, got %v", err)
	}
}

// TestAnonReadIsolationDiscoveryHandler verifies the search_discovery handler
// obeys the same anonymous-bucket restriction: anonymous-bucket discovery
// records (explicit owner=="") are returned; owner-stamped shared discovery
// records are not. Integration: needs Qdrant.
func TestAnonReadIsolationDiscoveryHandler(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "discovery:repo:anon-handler-test"

	ownerlessID := "d0000000-0000-0000-0000-000000000001"
	sharedID := "d0000000-0000-0000-0000-000000000002"

	ownerlessDisc := store.Memory{
		ID: ownerlessID, Content: "ownerless discovery", Scope: scope,
		Owner: "", Visibility: "private", Category: "discovery",
		Kind: "fact", Source: "agent-inferred", CreatedAt: timeNow(),
		Citations: []store.Citation{{Kind: "file", Ref: "internal/auth/auth.go"}},
	}
	if err := d.st.Upsert(ctx, ownerlessDisc, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed ownerless discovery: %v", err)
	}

	sharedDisc := store.Memory{
		ID: sharedID, Content: "shared discovery", Scope: scope,
		Owner: "sub-owner", Visibility: "shared", Category: "discovery",
		Kind: "fact", Source: "agent-inferred", CreatedAt: timeNow(),
		Citations: []store.Citation{{Kind: "file", Ref: "internal/store/store.go"}},
	}
	if err := d.st.Upsert(ctx, sharedDisc, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed shared discovery: %v", err)
	}

	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous()))
		cleanupErr(t, "Delete "+sharedID, d.st.Delete(ctx, sharedID, store.Authenticated("sub-owner")))
	}()

	hits, err := d.searchDiscovery(ctx, callerFor(ctx, t), searchDiscoveryArgs{Query: "discovery", Scope: scope, K: 10})
	if err != nil {
		t.Fatalf("searchDiscovery: %v", err)
	}
	foundOwnerless, foundShared := false, false
	for _, h := range hits {
		if h.ID == ownerlessID {
			foundOwnerless = true
		}
		if h.ID == sharedID {
			foundShared = true
		}
	}
	if !foundOwnerless {
		t.Error("searchDiscovery: ownerless discovery not returned for anonymous caller")
	}
	if foundShared {
		t.Error("searchDiscovery: owner-stamped shared discovery must not be returned to anonymous caller")
	}
}

func TestEffectiveDiscoveryScope(t *testing.T) {
	// cross_spine=false requires a scope.
	if _, err := effectiveDiscoveryScope(searchDiscoveryArgs{CrossSpine: false, Scope: ""}); err == nil {
		t.Error("expected error: scope required when cross_spine=false")
	}
	got, err := effectiveDiscoveryScope(searchDiscoveryArgs{CrossSpine: false, Scope: "discovery:repo:X"})
	if err != nil || got != "discovery:repo:X" {
		t.Errorf("scoped: got %q err %v", got, err)
	}
	// cross_spine=true spans all scopes (effective scope empty), scope ignored.
	got, err = effectiveDiscoveryScope(searchDiscoveryArgs{CrossSpine: true, Scope: "discovery:repo:X"})
	if err != nil || got != "" {
		t.Errorf("cross_spine: got %q err %v", got, err)
	}
}

// TestEffectiveSearchScope pins the D-03 guard that D-07 leaves as the sole
// defense against an accidental empty scope reaching a store whose
// empty-scope semantics now mean "everything readable": table-driven over
// all four (scope, crossSpine) combinations. The reject case is asserted by
// non-nil-ness and that the error names the cross_spine argument — not the
// full sentence, so this pins behavior rather than becoming a wording
// tripwire.
func TestEffectiveSearchScope(t *testing.T) {
	cases := []struct {
		name       string
		scope      string
		crossSpine bool
		wantScope  string
		wantErr    bool
	}{
		{"cross-spine, empty scope: spans everything, no error", "", true, "", false},
		{"cross-spine, non-empty scope: ignored, no error", "iso-test:project:x", true, "", false},
		{"scoped, non-empty scope: returned unchanged", "iso-test:project:x", false, "iso-test:project:x", false},
		{"scoped, empty scope: rejected", "", false, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := effectiveSearchScope(tc.scope, tc.crossSpine)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !strings.Contains(err.Error(), "cross_spine") {
					t.Errorf("error %q does not name cross_spine", err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.wantScope {
				t.Errorf("got %q, want %q", got, tc.wantScope)
			}
		})
	}
}

// TestStoreAndSearchDiscoveryHandlers exercises the handler bodies end-to-end
// (embed → citation conversion → Memory assembly → Upsert → search), including
// the id-replace branch and the cross_spine path. Integration: needs Qdrant.
func TestStoreAndSearchDiscoveryHandlers(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "discovery:repo:handler-test"
	defer func() { cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous())) }()

	// create
	id, _, err := d.storeDiscovery(ctx, callerFor(ctx, t), storeDiscoveryArgs{
		Content: "auth flow maps token -> jwks -> actor", Kind: "fact", Scope: scope,
		Summary:   "auth flow",
		Citations: []citationArg{{Kind: "file", Ref: "internal/auth/auth.go", Locator: "1-50", Pin: "sha:abc", Excerpt: "verify(token)"}},
	})
	if err != nil {
		t.Fatalf("storeDiscovery create: %v", err)
	}
	if id == "" {
		t.Fatal("create returned empty id")
	}
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Category != "discovery" || got.Source != "agent-inferred" || got.Kind != "fact" {
		t.Errorf("handler set wrong fields: category=%q source=%q kind=%q", got.Category, got.Source, got.Kind)
	}
	if len(got.Citations) != 1 || got.Citations[0].Ref != "internal/auth/auth.go" {
		t.Errorf("citations not persisted: %+v", got.Citations)
	}

	// id-replace branch: same id replaces in place
	id2, _, err := d.storeDiscovery(ctx, callerFor(ctx, t), storeDiscoveryArgs{
		ID: id, Content: "updated understanding", Kind: "map", Scope: scope,
		Citations: []citationArg{{Kind: "repo", Ref: "github.com/x/y", Pin: "@v1"}},
	})
	if err != nil {
		t.Fatalf("storeDiscovery replace: %v", err)
	}
	if id2 != id {
		t.Errorf("id-replace should reuse id: got %q want %q", id2, id)
	}
	rep, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("get after replace: %v", err)
	}
	if rep.Content != "updated understanding" || rep.Kind != "map" {
		t.Errorf("replace did not update record: %+v", rep)
	}

	// scope-constrained search finds it
	hits, err := d.searchDiscovery(ctx, callerFor(ctx, t), searchDiscoveryArgs{Query: "understanding", Scope: scope})
	if err != nil {
		t.Fatalf("searchDiscovery: %v", err)
	}
	if len(hits) == 0 {
		t.Fatal("expected >= 1 hit")
	}
	// scope required unless cross_spine
	if _, err := d.searchDiscovery(ctx, callerFor(ctx, t), searchDiscoveryArgs{Query: "x"}); err == nil {
		t.Error("expected error: scope required when cross_spine=false")
	}
	// cross_spine path (with a scope present, the ignore-warn branch) must not error
	if _, err := d.searchDiscovery(ctx, callerFor(ctx, t), searchDiscoveryArgs{Query: "x", CrossSpine: true, Scope: scope}); err != nil {
		t.Errorf("cross_spine search errored: %v", err)
	}
}

func TestStoreDiscoveryMintsThenReplacePreservesShortID(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "owner-A")
	cites := []citationArg{{Kind: "file", Ref: "a.go", Pin: "abc"}}
	id, sid, err := d.storeDiscovery(ctx, callerFor(ctx, t), storeDiscoveryArgs{Content: "map1", Kind: "map", Scope: "discovery:repo:x", Citations: cites})
	if err != nil || len(sid) != shortid.Length {
		t.Fatalf("create: sid=%q err=%v", sid, err)
	}
	// Replace by UUID → same point, same short id.
	id2, sid2, err := d.storeDiscovery(ctx, callerFor(ctx, t), storeDiscoveryArgs{ID: id, Content: "map1b", Kind: "map", Scope: "discovery:repo:x", Citations: cites})
	if err != nil || id2 != id || sid2 != sid {
		t.Fatalf("replace-by-uuid: id %q->%q sid %q->%q err %v", id, id2, sid, sid2, err)
	}
	// Replace by SHORT ID → resolves to the same point, still same short id.
	id3, sid3, err := d.storeDiscovery(ctx, callerFor(ctx, t), storeDiscoveryArgs{ID: sid, Content: "map1c", Kind: "map", Scope: "discovery:repo:x", Citations: cites})
	if err != nil || id3 != id || sid3 != sid {
		t.Fatalf("replace-by-shortid: id %q->%q sid %q->%q err %v", id, id3, sid, sid3, err)
	}
}

func TestStoreDiscoveryRejectsNonexistentShortIDAsNew(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "owner-A")
	_, _, err := d.storeDiscovery(ctx, callerFor(ctx, t), storeDiscoveryArgs{ID: "zzzzzzzzzz", Content: "x", Kind: "fact", Scope: "discovery:repo:x", Citations: []citationArg{{Kind: "file", Ref: "a", Pin: "p"}}})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

// TestStoreDiscoveryCrossOwnerShortIDDoesNotLeakUUID pins that a replace attempt
// against another owner's short id fails with an error echoing only the
// caller-supplied input — never the resolved point UUID, which would leak the
// private record's existence and identity.
func TestStoreDiscoveryCrossOwnerShortIDDoesNotLeakUUID(t *testing.T) {
	d := testDeps(t)
	ctxA := authedContext(t, "owner-A")
	cites := []citationArg{{Kind: "file", Ref: "a.go", Pin: "abc"}}
	id, sid, err := d.storeDiscovery(ctxA, callerFor(ctxA, t), storeDiscoveryArgs{Content: "m", Kind: "map", Scope: "discovery:repo:x", Citations: cites})
	if err != nil {
		t.Fatal(err)
	}
	ctxB := authedContext(t, "owner-B")
	_, _, err = d.storeDiscovery(ctxB, callerFor(ctxB, t), storeDiscoveryArgs{ID: sid, Content: "m2", Kind: "map", Scope: "discovery:repo:x", Citations: cites})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if strings.Contains(err.Error(), id) {
		t.Fatalf("error leaks resolved UUID: %v", err)
	}
	if !strings.Contains(err.Error(), sid) {
		t.Fatalf("error should echo caller-supplied id only: %v", err)
	}
}

// TestSearchListMemoryTagsHandler pins that the optional tags filter threads
// through both the search_memory and list_memory handlers: a single tag narrows
// to records carrying it, AND of two tags excludes a record with only a subset,
// and omitting tags returns everything — verified on both handlers.
func TestSearchListMemoryTagsHandler(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:tags-handler"
	alphaID := "d7000000-0000-0000-0000-000000000001" // alpha only
	bothID := "d7000000-0000-0000-0000-000000000002"  // alpha + beta
	plainID := "d7000000-0000-0000-0000-000000000003" // untagged
	defer func() { cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous())) }()

	for _, m := range []store.Memory{
		{ID: alphaID, Content: "x", Scope: scope, Owner: "", Tags: []string{"alpha"}, CreatedAt: timeNow()},
		{ID: bothID, Content: "x", Scope: scope, Owner: "", Tags: []string{"alpha", "beta"}, CreatedAt: timeNow()},
		{ID: plainID, Content: "x", Scope: scope, Owner: "", CreatedAt: timeNow()},
	} {
		if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed %s: %v", m.ID, err)
		}
	}
	ids := func(ms []store.Memory) map[string]bool {
		out := map[string]bool{}
		for _, m := range ms {
			out[m.ID] = true
		}
		return out
	}
	c := callerFor(ctx, t)

	// Single tag: both alpha-carrying records, never the untagged one — on both handlers.
	hits, err := hitsOf(d.searchMemory(ctx, c, coreSearchRequest{Query: "x", Scope: scope, K: 10, Tags: []string{"alpha"}}))
	if err != nil {
		t.Fatalf("searchMemory alpha: %v", err)
	}
	if g := ids(hits); !g[alphaID] || !g[bothID] || g[plainID] {
		t.Errorf("searchMemory alpha wrong: %v", g)
	}
	mems, err := d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 10, Tags: []string{"alpha"}})
	if err != nil {
		t.Fatalf("listMemory alpha: %v", err)
	}
	if g := ids(mems.Memories); !g[alphaID] || !g[bothID] || g[plainID] {
		t.Errorf("listMemory alpha wrong: %v", g)
	}

	// AND of two tags: only the record carrying both; the alpha-only record is excluded.
	hits, err = hitsOf(d.searchMemory(ctx, c, coreSearchRequest{Query: "x", Scope: scope, K: 10, Tags: []string{"alpha", "beta"}}))
	if err != nil {
		t.Fatalf("searchMemory AND: %v", err)
	}
	if g := ids(hits); !g[bothID] || g[alphaID] || g[plainID] {
		t.Errorf("searchMemory AND-subset wrong: %v", g)
	}

	// Omitted tags: passthrough returns all three — on both handlers.
	hits, err = hitsOf(d.searchMemory(ctx, c, coreSearchRequest{Query: "x", Scope: scope, K: 10}))
	if err != nil {
		t.Fatalf("searchMemory passthrough: %v", err)
	}
	if g := ids(hits); !g[alphaID] || !g[bothID] || !g[plainID] {
		t.Errorf("searchMemory passthrough wrong: %v", g)
	}
	mems, err = d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 10})
	if err != nil {
		t.Fatalf("listMemory passthrough: %v", err)
	}
	if g := ids(mems.Memories); !g[alphaID] || !g[bothID] || !g[plainID] {
		t.Errorf("listMemory passthrough wrong: %v", g)
	}
}

// seedCategoryFixture seeds one "decision", one "preference", and one
// "gotcha" record in scope (anonymous owner, matching this file's
// context.Background()/store.Anonymous() unauthenticated-handler-test
// convention). Shared by TestSearchMemoryCategoriesArg,
// TestListMemoryCategoriesArg, and TestCategoriesArgEdges (Task 2) so all
// three category-filter tests exercise an identical fixture.
func seedCategoryFixture(ctx context.Context, t *testing.T, d *deps, scope string) (decisionID, preferenceID, gotchaID string) {
	t.Helper()
	decisionID = "ca000000-0000-0000-0000-000000000001"
	preferenceID = "ca000000-0000-0000-0000-000000000002"
	gotchaID = "ca000000-0000-0000-0000-000000000003"
	t.Cleanup(func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(context.Background(), scope, store.Anonymous()))
	})
	for _, m := range []store.Memory{
		{ID: decisionID, Content: "x", Scope: scope, Owner: "", Category: "decision", CreatedAt: timeNow()},
		{ID: preferenceID, Content: "x", Scope: scope, Owner: "", Category: "preference", CreatedAt: timeNow()},
		{ID: gotchaID, Content: "x", Scope: scope, Owner: "", Category: "gotcha", CreatedAt: timeNow()},
	} {
		if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed %s: %v", m.ID, err)
		}
	}
	return decisionID, preferenceID, gotchaID
}

// TestSearchMemoryCategoriesArg pins D-08's OR semantics on the search_memory
// closure's coreSearchRequest.Categories wiring (a.Categories -> the request
// field this task adds): a single category narrows to that category only, and
// two categories return the union, never a third excluded category.
func TestSearchMemoryCategoriesArg(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:categories-search"
	decisionID, preferenceID, gotchaID := seedCategoryFixture(ctx, t, d, scope)
	c := callerFor(ctx, t)
	ids := func(ms []store.Memory) map[string]bool {
		out := map[string]bool{}
		for _, m := range ms {
			out[m.ID] = true
		}
		return out
	}

	// Single category: only the decision record, never preference or gotcha.
	hits, err := hitsOf(d.searchMemory(ctx, c, coreSearchRequest{Query: "x", Scope: scope, K: 10, Categories: []string{"decision"}}))
	if err != nil {
		t.Fatalf("searchMemory decision: %v", err)
	}
	if g := ids(hits); !g[decisionID] || g[preferenceID] || g[gotchaID] {
		t.Errorf("searchMemory categories=[decision] wrong: %v", g)
	}

	// OR of two categories: decision and gotcha, never preference.
	hits, err = hitsOf(d.searchMemory(ctx, c, coreSearchRequest{Query: "x", Scope: scope, K: 10, Categories: []string{"decision", "gotcha"}}))
	if err != nil {
		t.Fatalf("searchMemory decision+gotcha: %v", err)
	}
	if g := ids(hits); !g[decisionID] || !g[gotchaID] || g[preferenceID] {
		t.Errorf("searchMemory categories=[decision,gotcha] wrong: %v", g)
	}
}

// TestSearchMemoryCrossSpineIsolation pins the handler-level cross-spine
// contract at the search_memory seam (D-17's handler-level half; the store-
// level wiring/authz proofs are TestSearchCrossSpine and
// TestCrossSpineAuthzIsolation in internal/store/store_test.go). D-16: owner A
// and owner B both hold records under an OVERLAPPING scope name
// (scopeShared) — overlap is what makes a dropped owner clause visible (it
// returns the other owner's records) rather than silently returning nothing.
// Owner A additionally holds a record in a second scope (scopeAOnly) that B
// never touches, so a genuinely cross-spine read has something extra to find.
// Every fixture record carries one tag unique to this test: mem_eval_test is
// a collection the whole package shares, and a cross-spine query reads across
// all of it — including the 1001 points TestListExactTotalPastOldCap seeds —
// so without the tag narrowing, the assertions below would be at the mercy of
// other tests' leftovers. The tag condition is passed via
// coreSearchRequest.Tags, which store.Search appends to the Must slice AFTER
// both the scope and authz elements (store.go:894), so it narrows without
// masking what is under test.
func TestSearchMemoryCrossSpineIsolation(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	const (
		scopeShared = "iso-test:project:cross-spine-search"
		scopeAOnly  = "iso-test:project:cross-spine-search-a-only"
		ownerA      = "sub-xspine-search-A"
		ownerB      = "sub-xspine-search-B"
		fixtureTag  = "xspine-search-fixture-9f3a"
	)
	const (
		aSharedScopeID = "c5c50001-0000-0000-0000-000000000001" // A, private, scopeShared
		aOnlyScopeID   = "c5c50001-0000-0000-0000-000000000002" // A, private, scopeAOnly
		bPrivateID     = "c5c50001-0000-0000-0000-000000000003" // B, private, scopeShared — must never leak to A
		bSharedID      = "c5c50001-0000-0000-0000-000000000004" // B, shared, scopeShared — positive control
	)
	mk := func(id, owner, scope, vis string) {
		m := store.Memory{
			ID: id, Content: "x", Scope: scope, Owner: owner, Visibility: vis,
			Tags: []string{fixtureTag}, CreatedAt: timeNow(),
		}
		if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}
	mk(aSharedScopeID, ownerA, scopeShared, "")
	mk(aOnlyScopeID, ownerA, scopeAOnly, "")
	mk(bPrivateID, ownerB, scopeShared, "")
	mk(bSharedID, ownerB, scopeShared, "shared")
	t.Cleanup(func() {
		cleanupErr(t, "DeleteAll A/shared", d.st.DeleteAll(context.Background(), scopeShared, store.Authenticated(ownerA)))
		cleanupErr(t, "DeleteAll A/aonly", d.st.DeleteAll(context.Background(), scopeAOnly, store.Authenticated(ownerA)))
		cleanupErr(t, "DeleteAll B/shared", d.st.DeleteAll(context.Background(), scopeShared, store.Authenticated(ownerB)))
	})

	ctxA := authedContext(t, ownerA)
	callerA := callerFor(ctxA, t)

	// 1. Cross-spine spans scopes: A's cross-spine hits include A's records
	// from BOTH scopes, and the set of distinct Scope values has >1 member.
	hits, err := hitsOf(d.searchMemory(ctxA, callerA, coreSearchRequest{
		Query: "x", Scope: "", CrossSpine: true, K: 10, Tags: []string{fixtureTag},
	}))
	if err != nil {
		t.Fatalf("cross-spine searchMemory: %v", err)
	}
	seenScopes := map[string]bool{}
	seenIDs := map[string]bool{}
	for _, m := range hits {
		seenScopes[m.Scope] = true
		seenIDs[m.ID] = true
	}
	if !seenIDs[aSharedScopeID] {
		t.Errorf("cross-spine: missing A's record in scopeShared: %s", aSharedScopeID)
	}
	if !seenIDs[aOnlyScopeID] {
		t.Errorf("cross-spine: missing A's record in scopeAOnly: %s", aOnlyScopeID)
	}
	if len(seenScopes) <= 1 {
		t.Errorf("cross-spine: hits span only %d distinct scope(s), want >1: %v", len(seenScopes), seenScopes)
	}

	// 2. Cross-spine does not widen authorization: B's private record must
	// never appear; B's shared record (positive control) must appear — without
	// it, an accidental zero-result regression would read as a pass.
	if seenIDs[bPrivateID] {
		t.Fatalf("cross-spine: leaked owner B's private record: %s", bPrivateID)
	}
	if !seenIDs[bSharedID] {
		t.Errorf("cross-spine: missing owner B's shared record (positive control): %s", bSharedID)
	}

	// 3. Scope-confined is unchanged: naming scopeShared with no CrossSpine
	// returns only that scope's hits; A's scopeAOnly record is absent.
	scoped, err := hitsOf(d.searchMemory(ctxA, callerA, coreSearchRequest{
		Query: "x", Scope: scopeShared, CrossSpine: false, K: 10, Tags: []string{fixtureTag},
	}))
	if err != nil {
		t.Fatalf("scope-confined searchMemory: %v", err)
	}
	for _, m := range scoped {
		if m.Scope != scopeShared {
			t.Errorf("scope-confined: hit %s carries scope %q, want %q", m.ID, m.Scope, scopeShared)
		}
		if m.ID == aOnlyScopeID {
			t.Errorf("scope-confined: A's scopeAOnly record leaked into scopeShared-only search")
		}
	}
}

// TestListMemoryCrossSpineIsolation pins the handler-level cross-spine
// contract at the list_memory seam (D-08 — cross-spine applies to list_memory
// too, not just search_memory), mirroring TestSearchMemoryCrossSpineIsolation
// above. Owner A holds a record in scopeShared (which owner B also touches,
// D-16's overlap discipline — a dropped owner clause would surface B's
// records rather than silently returning nothing) and a second record in
// scopeAOnly. Every fixture record carries one tag unique to this test, since
// mem_eval_test is a package-shared collection a cross-spine list reads
// across in full.
func TestListMemoryCrossSpineIsolation(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	const (
		scopeShared = "iso-test:project:cross-spine-list"
		scopeAOnly  = "iso-test:project:cross-spine-list-a-only"
		ownerA      = "sub-xspine-list-A"
		ownerB      = "sub-xspine-list-B"
		fixtureTag  = "xspine-list-fixture-2b6e"
	)
	const (
		aSharedScopeID = "c5c50003-0000-0000-0000-000000000001" // A, private, scopeShared
		aOnlyScopeID   = "c5c50003-0000-0000-0000-000000000002" // A, private, scopeAOnly
		bPrivateID     = "c5c50003-0000-0000-0000-000000000003" // B, private, scopeShared — must never leak to A
		bSharedID      = "c5c50003-0000-0000-0000-000000000004" // B, shared, scopeShared — positive control
	)
	mk := func(id, owner, scope, vis string) {
		m := store.Memory{
			ID: id, Content: "x", Scope: scope, Owner: owner, Visibility: vis,
			Tags: []string{fixtureTag}, CreatedAt: timeNow(),
		}
		if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}
	mk(aSharedScopeID, ownerA, scopeShared, "")
	mk(aOnlyScopeID, ownerA, scopeAOnly, "")
	mk(bPrivateID, ownerB, scopeShared, "")
	mk(bSharedID, ownerB, scopeShared, "shared")
	t.Cleanup(func() {
		cleanupErr(t, "DeleteAll A/shared", d.st.DeleteAll(context.Background(), scopeShared, store.Authenticated(ownerA)))
		cleanupErr(t, "DeleteAll A/aonly", d.st.DeleteAll(context.Background(), scopeAOnly, store.Authenticated(ownerA)))
		cleanupErr(t, "DeleteAll B/shared", d.st.DeleteAll(context.Background(), scopeShared, store.Authenticated(ownerB)))
	})

	ctxA := authedContext(t, ownerA)
	callerA := callerFor(ctxA, t)

	// 1. Cross-spine spans scopes: A's cross-spine list includes A's records
	// from BOTH scopes, and the set of distinct Scope values has >1 member.
	res, err := d.listMemory(ctxA, callerA, coreListRequest{
		Scope: "", CrossSpine: true, Limit: 10, Tags: []string{fixtureTag}, CursorMode: true,
	})
	if err != nil {
		t.Fatalf("cross-spine listMemory: %v", err)
	}
	seenScopes := map[string]bool{}
	seenIDs := map[string]bool{}
	for _, m := range res.Memories {
		seenScopes[m.Scope] = true
		seenIDs[m.ID] = true
	}
	if !seenIDs[aSharedScopeID] {
		t.Errorf("cross-spine: missing A's record in scopeShared: %s", aSharedScopeID)
	}
	if !seenIDs[aOnlyScopeID] {
		t.Errorf("cross-spine: missing A's record in scopeAOnly: %s", aOnlyScopeID)
	}
	if len(seenScopes) <= 1 {
		t.Errorf("cross-spine: hits span only %d distinct scope(s), want >1: %v", len(seenScopes), seenScopes)
	}

	// 2. Cross-spine does not widen authorization: B's private record must
	// never appear; B's shared record (positive control) must appear.
	if seenIDs[bPrivateID] {
		t.Fatalf("cross-spine: leaked owner B's private record: %s", bPrivateID)
	}
	if !seenIDs[bSharedID] {
		t.Errorf("cross-spine: missing owner B's shared record (positive control): %s", bSharedID)
	}

	// 3. Scope-confined is unchanged: naming scopeShared with no CrossSpine
	// returns only that scope's records; A's scopeAOnly record is absent.
	scoped, err := d.listMemory(ctxA, callerA, coreListRequest{
		Scope: scopeShared, CrossSpine: false, Limit: 10, Tags: []string{fixtureTag}, CursorMode: true,
	})
	if err != nil {
		t.Fatalf("scope-confined listMemory: %v", err)
	}
	for _, m := range scoped.Memories {
		if m.Scope != scopeShared {
			t.Errorf("scope-confined: record %s carries scope %q, want %q", m.ID, m.Scope, scopeShared)
		}
		if m.ID == aOnlyScopeID {
			t.Errorf("scope-confined: A's scopeAOnly record leaked into scopeShared-only list")
		}
	}

	// 4. Empty scope without cross-spine is rejected at deps.listMemory.
	if _, err := d.listMemory(ctxA, callerA, coreListRequest{Scope: "", CrossSpine: false, Limit: 10}); err == nil {
		t.Error("listMemory with empty scope and cross_spine=false should be rejected, got nil error")
	}
}

// TestCrossSpineResultScope pins criterion 5's attribution half (D-11): a
// cross-spine search_memory result set spans at least two distinct scope
// values, and EVERY result's scope equals the scope it was seeded under — on
// BOTH the compact view (recallView.Scope) and the full view
// (store.Memory.Scope). recallView is a hand-written allow-list struct whose
// own comments warn that a field must be added there AND populated in
// toRecallView to surface, so a regression could plausibly drop scope from
// the compact view while leaving the full view correct — this test would
// catch exactly that. Per D-11, no new field is added: both Scope fields
// already exist; this is a standing pin, not new plumbing.
func TestCrossSpineResultScope(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	const (
		scopeA     = "iso-test:project:cross-spine-attribution-a"
		scopeB     = "iso-test:project:cross-spine-attribution-b"
		owner      = "sub-xspine-attribution"
		fixtureTag = "xspine-attribution-fixture-8f2c"
	)
	mk := func(id, scope string) {
		m := store.Memory{
			ID: id, Content: "x", Scope: scope, Owner: owner,
			Tags: []string{fixtureTag}, CreatedAt: timeNow(),
		}
		if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}
	mk("c5c50007-0000-0000-0000-000000000001", scopeA)
	mk("c5c50007-0000-0000-0000-000000000002", scopeB)
	t.Cleanup(func() {
		cleanupErr(t, "DeleteAll A", d.st.DeleteAll(context.Background(), scopeA, store.Authenticated(owner)))
		cleanupErr(t, "DeleteAll B", d.st.DeleteAll(context.Background(), scopeB, store.Authenticated(owner)))
	})

	ctxO := authedContext(t, owner)
	c := callerFor(ctxO, t)

	ms, err := hitsOf(d.searchMemory(ctxO, c, coreSearchRequest{
		Query: "x", Scope: "", CrossSpine: true, K: 10, Tags: []string{fixtureTag},
	}))
	if err != nil {
		t.Fatalf("cross-spine searchMemory: %v", err)
	}
	seedScope := map[string]string{
		"c5c50007-0000-0000-0000-000000000001": scopeA,
		"c5c50007-0000-0000-0000-000000000002": scopeB,
	}

	// Compact view (shapeRecall(ms, false, ...) -> recallView).
	compact := shapeRecall(ms, false, d.summaryMaxChars)
	compactScopes := map[string]bool{}
	for _, v := range compact {
		rv, ok := v.(recallView)
		if !ok {
			t.Fatalf("compact shape is not recallView: %T", v)
		}
		compactScopes[rv.Scope] = true
		if want, seeded := seedScope[rv.ID]; seeded && rv.Scope != want {
			t.Errorf("compact view: result %s carries scope %q, want %q", rv.ID, rv.Scope, want)
		}
	}
	if len(compactScopes) < 2 {
		t.Errorf("compact view: results span %d distinct scope(s), want >=2: %v", len(compactScopes), compactScopes)
	}

	// Full view (shapeRecall(ms, true, ...) -> store.Memory).
	full := shapeRecall(ms, true, d.summaryMaxChars)
	fullScopes := map[string]bool{}
	for _, v := range full {
		m, ok := v.(store.Memory)
		if !ok {
			t.Fatalf("full shape is not store.Memory: %T", v)
		}
		fullScopes[m.Scope] = true
		if want, seeded := seedScope[m.ID]; seeded && m.Scope != want {
			t.Errorf("full view: result %s carries scope %q, want %q", m.ID, m.Scope, want)
		}
	}
	if len(fullScopes) < 2 {
		t.Errorf("full view: results span %d distinct scope(s), want >=2: %v", len(fullScopes), fullScopes)
	}
}

// TestSearchedScopesReporting pins criterion 5's reporting half (D-12/D-13/
// D-14). searchedScopes and recallResultMap are exercised directly rather
// than through a full MCP client/session round trip — this codebase's
// handler tests always call deps methods directly (see
// TestToolArgSchemasDoNotPanic's comment; no in-process MCP session harness
// exists), and recallResultMap IS the exact map-shaping logic both the
// search_memory and list_memory closures call to assemble their final
// result, so asserting on its output is asserting on "the result map" the
// plan's behavior block describes, not a parallel approximation of it.
//
// D-12: on a cross-spine call, ListScopes applies the authz predicate ALONE
// (no recall-window, superseded-soft-hide, tag, or category conditions), so
// the returned set is the SPAN a query covered, not the scopes that produced
// hits — assert containment, never equality, since a package-wide shared
// test collection means other tests' shared scopes are also legitimately
// present.
func TestSearchedScopesReporting(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	const (
		scopeA     = "iso-test:project:searched-scopes-a"
		scopeB     = "iso-test:project:searched-scopes-b"
		owner      = "sub-searched-scopes"
		fixtureTag = "searched-scopes-fixture-6d4f"
	)
	mk := func(id, scope string) {
		m := store.Memory{
			ID: id, Content: "x", Scope: scope, Owner: owner,
			Tags: []string{fixtureTag}, CreatedAt: timeNow(),
		}
		if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}
	mk("c5c50004-0000-0000-0000-000000000001", scopeA)
	mk("c5c50004-0000-0000-0000-000000000002", scopeB)
	t.Cleanup(func() {
		cleanupErr(t, "DeleteAll A", d.st.DeleteAll(context.Background(), scopeA, store.Authenticated(owner)))
		cleanupErr(t, "DeleteAll B", d.st.DeleteAll(context.Background(), scopeB, store.Authenticated(owner)))
	})

	ctxO := authedContext(t, owner)
	c := callerFor(ctxO, t)

	// Cross-spine: a real ListScopes query runs, and the returned set
	// CONTAINS both seeded scopes.
	cov := d.searchedScopes(ctxO, c, true)
	if cov.Unknown {
		t.Fatalf("searchedScopes cross-spine: Unknown = true, want false")
	}
	got := map[string]bool{}
	for _, s := range cov.Scopes {
		got[s] = true
	}
	if !got[scopeA] || !got[scopeB] {
		t.Errorf("searchedScopes cross-spine = %v, want to contain %q and %q", cov.Scopes, scopeA, scopeB)
	}

	// Non-cross-spine: no query issued — the zero-value scopeCoverage (D-13).
	cov = d.searchedScopes(ctxO, c, false)
	if cov.Scopes != nil || cov.Truncated || cov.Unknown {
		t.Errorf("searchedScopes non-cross-spine = %+v, want the zero value", cov)
	}

	// recallResultMap: cross-spine adds both new keys; non-cross-spine adds
	// neither — absence checked via the two-value map lookup, never a
	// zero-value comparison (an emitted-but-empty searched_scopes would pass
	// a zero-value check while still breaking D-14's byte-identical
	// guarantee). Exercised once with search_memory's base shape ({memories})
	// and once with list_memory's ({memories, next_cursor}) — both closures
	// share this exact function, so this is the same contract twice, not two
	// separate proofs.
	for _, base := range []map[string]any{
		{"memories": []any{}},
		{"memories": []any{}, "next_cursor": ""},
	} {
		crossMap := recallResultMap(cloneMap(base), true, scopeCoverage{Scopes: []string{scopeA, scopeB}})
		if _, ok := crossMap["searched_scopes"]; !ok {
			t.Errorf("cross-spine result map %v missing searched_scopes", base)
		}
		if _, ok := crossMap["scopes_truncated"]; !ok {
			t.Errorf("cross-spine result map %v missing scopes_truncated", base)
		}

		plainMap := recallResultMap(cloneMap(base), false, scopeCoverage{})
		if _, ok := plainMap["searched_scopes"]; ok {
			t.Errorf("non-cross-spine result map %v should not carry searched_scopes at all", base)
		}
		if _, ok := plainMap["scopes_truncated"]; ok {
			t.Errorf("non-cross-spine result map %v should not carry scopes_truncated at all", base)
		}
		if len(plainMap) != len(base) {
			t.Errorf("non-cross-spine result map %v gained/lost keys: got %v", base, plainMap)
		}
		if _, ok := base["next_cursor"]; ok {
			if _, ok := plainMap["next_cursor"]; !ok {
				t.Errorf("non-cross-spine result map %v: next_cursor was dropped", base)
			}
		}
	}
}

// cloneMap is a tiny helper so TestSearchedScopesReporting's table-driven
// base maps aren't mutated by recallResultMap across iterations.
func cloneMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// TestListMemoryCategoriesArg pins D-08's OR semantics on the list_memory
// closure's coreListRequest.Categories wiring: a single category narrows to
// that category only, the CursorMode-true pagination path is untouched by the
// added field, and omitting categories still returns every readable record.
func TestListMemoryCategoriesArg(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:categories-list"
	decisionID, preferenceID, gotchaID := seedCategoryFixture(ctx, t, d, scope)
	c := callerFor(ctx, t)
	ids := func(ms []store.Memory) map[string]bool {
		out := map[string]bool{}
		for _, m := range ms {
			out[m.ID] = true
		}
		return out
	}

	// Single category, mirroring the list_memory MCP closure's CursorMode:
	// true — only the preference record.
	res, err := d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 10, Categories: []string{"preference"}, CursorMode: true})
	if err != nil {
		t.Fatalf("listMemory preference: %v", err)
	}
	if g := ids(res.Memories); !g[preferenceID] || g[decisionID] || g[gotchaID] {
		t.Errorf("listMemory categories=[preference] wrong: %v", g)
	}
	// coreListResult.NextToken is always a present struct field (empty or
	// not) — accessing it here proves adding Categories didn't disturb the
	// CursorMode result shape the MCP closure's next_cursor map key relies on.
	_ = res.NextToken

	// Omitted categories: passthrough returns every readable record.
	res, err = d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 10, CursorMode: true})
	if err != nil {
		t.Fatalf("listMemory passthrough: %v", err)
	}
	if g := ids(res.Memories); !g[decisionID] || !g[preferenceID] || !g[gotchaID] {
		t.Errorf("listMemory categories omitted wrong: %v", g)
	}
}

// TestCategoriesArgEdges pins the empty, unknown-value, and ordering edges of
// D-08's categories argument on both search_memory and list_memory: omitted /
// empty-slice / empty-string-element are all an identical passthrough
// (categoryMatchCondition's empty-element skipping, store.go), an unknown
// value matches nothing with a nil error (D-11 — no allowlist, never
// rejected), a prefix or whitespace-padded value is not a fuzzy match, and a
// categories value listing every present category leaves ordering unchanged.
func TestCategoriesArgEdges(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:categories-edges"
	decisionID, preferenceID, gotchaID := seedCategoryFixture(ctx, t, d, scope)
	c := callerFor(ctx, t)

	searchIDsErr := func(cats []string) ([]string, error) {
		hits, err := hitsOf(d.searchMemory(ctx, c, coreSearchRequest{Query: "x", Scope: scope, K: 10, Categories: cats}))
		if err != nil {
			return nil, err
		}
		out := make([]string, len(hits))
		for i, m := range hits {
			out[i] = m.ID
		}
		return out, nil
	}
	listIDsErr := func(cats []string) ([]string, error) {
		res, err := d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 10, Categories: cats, CursorMode: true})
		if err != nil {
			return nil, err
		}
		out := make([]string, len(res.Memories))
		for i, m := range res.Memories {
			out[i] = m.ID
		}
		return out, nil
	}

	for _, tool := range []struct {
		name   string
		idsErr func(cats []string) ([]string, error)
	}{
		{"search_memory", searchIDsErr},
		{"list_memory", listIDsErr},
	} {
		t.Run(tool.name, func(t *testing.T) {
			ids := func(t *testing.T, cats []string) []string {
				t.Helper()
				got, err := tool.idsErr(cats)
				if err != nil {
					t.Fatalf("categories=%v: %v", cats, err)
				}
				return got
			}

			omitted := ids(t, nil)
			omittedSet := map[string]bool{}
			for _, id := range omitted {
				omittedSet[id] = true
			}
			if len(omittedSet) != 3 || !omittedSet[decisionID] || !omittedSet[preferenceID] || !omittedSet[gotchaID] {
				t.Fatalf("omitted: got %v, want all three seeded ids", omitted)
			}

			t.Run("empty_slice_is_passthrough", func(t *testing.T) {
				got := ids(t, []string{})
				if !slices.Equal(got, omitted) {
					t.Errorf("categories=[] = %v, want identical to omitted %v", got, omitted)
				}
			})

			t.Run("empty_string_element_is_passthrough", func(t *testing.T) {
				got := ids(t, []string{""})
				if !slices.Equal(got, omitted) {
					t.Errorf(`categories=[""] = %v, want identical to omitted %v`, got, omitted)
				}
			})

			t.Run("unknown_value_returns_zero_and_nil_error", func(t *testing.T) {
				got, err := tool.idsErr([]string{"nope-not-a-category"})
				if err != nil {
					t.Errorf("categories=[nope-not-a-category] returned error %v, want nil (D-11: no allowlist)", err)
				}
				if len(got) != 0 {
					t.Errorf("categories=[nope-not-a-category] = %v, want zero results", got)
				}
			})

			t.Run("prefix_value_is_not_a_match", func(t *testing.T) {
				// "decis" is a strict prefix of the seeded "decision" category.
				got := ids(t, []string{"decis"})
				if len(got) != 0 {
					t.Errorf("categories=[decis] (prefix) = %v, want zero results (exact match only)", got)
				}
			})

			t.Run("whitespace_padded_value_is_not_a_match", func(t *testing.T) {
				got := ids(t, []string{" decision "})
				if len(got) != 0 {
					t.Errorf("categories=[\" decision \"] = %v, want zero results (exact match only)", got)
				}
			})

			t.Run("all_categories_present_leaves_ordering_unchanged", func(t *testing.T) {
				got := ids(t, []string{"decision", "preference", "gotcha"})
				if !slices.Equal(got, omitted) {
					t.Errorf("categories=[decision,preference,gotcha] order = %v, want identical order to omitted %v", got, omitted)
				}
			})
		})
	}
}

func TestUpdateMemoryPreservesSharingHandler(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:handler-upd"
	id := "e5e5e5e5-0000-0000-0000-000000000001"
	defer func() { cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous())) }()

	// Seed a shared record owned by the anonymous caller (sub == "").
	m := store.Memory{ID: id, Content: "v1", Scope: scope, Owner: "", Visibility: "shared", CreatedAt: timeNow()}
	if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	// Content-only update (Shared nil) must preserve "shared".
	if _, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: id, Content: strp("v2")}); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Content != "v2" || got.Visibility != "shared" {
		t.Errorf("handler content-only update lost sharing: content=%q visibility=%q", got.Content, got.Visibility)
	}
}

// TestUpdateMemoryReturnsMutationResult pins that deps.updateMemory returns a
// typed mutationResult sourced from the already-fetched record (review HIGH):
// the ID is always the canonical UUID and the ShortID is the persisted handle
// — even when the caller supplied the short_id as a.ID (resolved, not echoed).
func TestUpdateMemoryReturnsMutationResult(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-mutresult")
	id, sid, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "v1", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupErr(t, "Delete "+id, d.st.Delete(ctx, id, store.Authenticated("sub-mutresult"))) })

	// Call by SHORT ID: mutationResult.ID must be the canonical UUID, not the
	// caller-supplied short id.
	mr, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: sid, Content: strp("v2")})
	if err != nil {
		t.Fatalf("updateMemory: %v", err)
	}
	if mr.ID != id {
		t.Errorf("mutationResult.ID = %q, want canonical UUID %q", mr.ID, id)
	}
	if mr.ShortID != sid {
		t.Errorf("mutationResult.ShortID = %q, want %q", mr.ShortID, sid)
	}

	// Same contract on the payload-only (shared/summary-only) route.
	shared := true
	mr2, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: sid, Shared: &shared})
	if err != nil {
		t.Fatalf("updateMemory (payload-only): %v", err)
	}
	if mr2.ID != id || mr2.ShortID != sid {
		t.Errorf("payload-only mutationResult = %+v, want ID=%q ShortID=%q", mr2, id, sid)
	}
}

// TestSetVisibilityReturnsMutationResult mirrors
// TestUpdateMemoryReturnsMutationResult for deps.setVisibility.
func TestSetVisibilityReturnsMutationResult(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-mutresult-vis")
	id, sid, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "v1", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupErr(t, "Delete "+id, d.st.Delete(ctx, id, store.Authenticated("sub-mutresult-vis"))) })

	mr, err := d.setVisibility(ctx, callerFor(ctx, t), setVisibilityArgs{ID: sid, Shared: boolp(true)})
	if err != nil {
		t.Fatalf("setVisibility: %v", err)
	}
	if mr.ID != id {
		t.Errorf("mutationResult.ID = %q, want canonical UUID %q", mr.ID, id)
	}
	if mr.ShortID != sid {
		t.Errorf("mutationResult.ShortID = %q, want %q", mr.ShortID, sid)
	}
}

// TestSupersedeMemory pins the supersede_memory handler contract (SC1-SC4):
// storing with supersedes stamps the target's superseded_by, hides the target
// from search_memory/list_memory while keeping it fetchable via get_memory,
// and a non-owner caller supersede attempt on someone else's target is
// rejected with store.ErrNotFound re-wrapped with the caller's ORIGINAL
// unresolved a.Supersedes input (404-indistinguishability), never the
// resolved target UUID.
func TestSupersedeMemory(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-a")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-handler"

	targetID, targetSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original content", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target", d.st.Delete(context.Background(), targetID, store.Authenticated("sub-supersede-a")))
	})

	newID, newSID, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs:  storeArgs{Content: "corrected content", Scope: scope, Category: "gotcha", Source: "user-said"},
		Supersedes: []string{targetSID},
	})
	if err != nil {
		t.Fatalf("supersedeMemory: %v", err)
	}
	if newID == "" || newSID == "" {
		t.Fatalf("supersedeMemory returned empty id/short_id: id=%q short_id=%q", newID, newSID)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), newID, store.Authenticated("sub-supersede-a")))
	})

	// The target must show superseded_by == new id, content untouched.
	target, err := d.getMemory(ctx, c, idArgs{ID: targetID})
	if err != nil {
		t.Fatalf("get target: %v", err)
	}
	if target.SupersededBy == nil || *target.SupersededBy != newID {
		t.Errorf("target.SupersededBy = %v, want %q", target.SupersededBy, newID)
	}
	if target.Content != "original content" {
		t.Errorf("target content mutated: %q", target.Content)
	}

	// The new record must carry supersedes == target.
	newRec, err := d.getMemory(ctx, c, idArgs{ID: newID})
	if err != nil {
		t.Fatalf("get new record: %v", err)
	}
	if len(newRec.Supersedes) != 1 || newRec.Supersedes[0] != targetID {
		t.Errorf("newRec.Supersedes = %v, want [%q]", newRec.Supersedes, targetID)
	}

	// The target must be absent from list_memory.
	listRes, err := d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 50})
	if err != nil {
		t.Fatalf("listMemory: %v", err)
	}
	for _, m := range listRes.Memories {
		if m.ID == targetID {
			t.Errorf("target %s still present in list_memory after supersede", targetID)
		}
	}

	// The target must be absent from search_memory.
	hits, err := hitsOf(d.searchMemory(ctx, c, coreSearchRequest{Scope: scope, Query: "original content", K: 10}))
	if err != nil {
		t.Fatalf("searchMemory: %v", err)
	}
	for _, m := range hits {
		if m.ID == targetID {
			t.Errorf("target %s still present in search_memory after supersede", targetID)
		}
	}

	// Owner-gate re-wrap: a different owner cannot supersede sub-supersede-a's
	// target; the error re-wraps store.ErrNotFound with the caller's ORIGINAL
	// a.Supersedes input (the target's short_id), never the resolved UUID —
	// mirrors setVisibility/storeDiscovery's 404-indistinguishability.
	otherCtx := authedContext(t, "sub-supersede-b")
	otherC := callerFor(otherCtx, t)
	_, _, err = d.supersedeMemory(otherCtx, otherC, supersedeArgs{
		storeArgs:  storeArgs{Content: "attacker content", Scope: scope, Category: "gotcha", Source: "user-said"},
		Supersedes: []string{targetSID},
	})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-owner supersede err = %v, want store.ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), targetSID) {
		t.Errorf("cross-owner err %v does not echo caller's original input %q", err, targetSID)
	}
	if strings.Contains(err.Error(), targetID) {
		t.Errorf("cross-owner err %v leaks resolved target UUID %q (404-indistinguishability violation)", err, targetID)
	}
}

// TestSupersedeMemoryMultiTarget (D-01 promote, the tracer's handler-tier
// proof) drives deps.supersedeMemory with TWO owned targets in one call and
// asserts one id/short_id pair back, both targets stamped, and one survivor
// whose Supersedes holds both resolved ids.
func TestSupersedeMemoryMultiTarget(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-multi")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-multi-handler"

	target1ID, target1SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original one", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 1: %v", err)
	}
	target2ID, target2SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original two", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 2: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target1", d.st.Delete(context.Background(), target1ID, store.Authenticated("sub-supersede-multi")))
		cleanupErr(t, "Delete target2", d.st.Delete(context.Background(), target2ID, store.Authenticated("sub-supersede-multi")))
	})

	newID, newSID, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs:  storeArgs{Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said"},
		Supersedes: []string{target1SID, target2SID},
	})
	if err != nil {
		t.Fatalf("supersedeMemory: %v", err)
	}
	if newID == "" || newSID == "" {
		t.Fatalf("supersedeMemory returned empty id/short_id: id=%q short_id=%q", newID, newSID)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), newID, store.Authenticated("sub-supersede-multi")))
	})

	for _, targetID := range []string{target1ID, target2ID} {
		target, err := d.getMemory(ctx, c, idArgs{ID: targetID})
		if err != nil {
			t.Fatalf("get target %s: %v", targetID, err)
		}
		if target.SupersededBy == nil || *target.SupersededBy != newID {
			t.Errorf("target %s SupersededBy = %v, want %q", targetID, target.SupersededBy, newID)
		}
	}

	newRec, err := d.getMemory(ctx, c, idArgs{ID: newID})
	if err != nil {
		t.Fatalf("get new record: %v", err)
	}
	if len(newRec.Supersedes) != 2 {
		t.Fatalf("newRec.Supersedes = %v, want 2 elements", newRec.Supersedes)
	}
	for _, want := range []string{target1ID, target2ID} {
		if !slices.Contains(newRec.Supersedes, want) {
			t.Errorf("newRec.Supersedes = %v, want to contain %q", newRec.Supersedes, want)
		}
	}
}

// TestSupersedeMemoryEmptyTargetSetRejected pins the D-06a set-shape guard:
// an empty supersedes array is rejected as a required-argument error before
// any store interaction, and the billable embedder is never called.
func TestSupersedeMemoryEmptyTargetSetRejected(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-empty")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-empty-target-set"

	counter := &countingEmbedder{}
	d.em = counter

	_, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs:  storeArgs{Content: "corrected content", Scope: scope, Category: "gotcha", Source: "user-said"},
		Supersedes: []string{},
	})
	if err == nil {
		t.Fatal("empty supersedes array: want an error, got nil")
	}
	var ae *argError
	if !errors.As(err, &ae) {
		t.Fatalf("err = %v, want *argError", err)
	}
	if ae.Hint != HintRequired || len(ae.Fields) != 1 || ae.Fields[0] != "supersedes" {
		t.Errorf("argError = %+v, want field=supersedes hint=required", ae)
	}
	if counter.calls != 0 {
		t.Errorf("empty supersedes array: embed must not be called; got %d call(s)", counter.calls)
	}
}

// TestSupersedeMemoryDuplicateSpellings (PD-01) drives the handler with a
// target's full UUID and its own short_id in the same array and asserts one
// survivor whose Supersedes has a single element — the dedupe pass runs
// over RESOLVED ids, not the caller's spellings, so two names for one
// target collapse to one. Bounded-wait guarded: a regression that dedupes
// before resolution (or not at all) would otherwise hang the whole test
// binary on Store.Supersede's non-reentrant per-target lock.
func TestSupersedeMemoryDuplicateSpellings(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-dup-spellings")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-dup-spellings"

	targetID, targetSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target", d.st.Delete(context.Background(), targetID, store.Authenticated("sub-supersede-dup-spellings")))
	})

	type result struct {
		id, sid string
		err     error
	}
	done := make(chan result, 1)
	go func() {
		id, sid, err := d.supersedeMemory(ctx, c, supersedeArgs{
			storeArgs:  storeArgs{Content: "merged", Scope: scope, Category: "gotcha", Source: "user-said"},
			Supersedes: []string{targetID, targetSID},
		})
		done <- result{id, sid, err}
	}()

	var res result
	select {
	case res = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("supersedeMemory with two spellings of one target did not return within 5s — dedupe likely ran over unresolved spellings, self-deadlocking the per-target lock")
	}
	if res.err != nil {
		t.Fatalf("supersedeMemory: %v", res.err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), res.id, store.Authenticated("sub-supersede-dup-spellings")))
	})

	newRec, err := d.getMemory(ctx, c, idArgs{ID: res.id})
	if err != nil {
		t.Fatalf("get new record: %v", err)
	}
	if len(newRec.Supersedes) != 1 || newRec.Supersedes[0] != targetID {
		t.Errorf("newRec.Supersedes = %v, want [%q] (deduped, not two spellings)", newRec.Supersedes, targetID)
	}
}

// TestSupersedeMemoryRejectsRule (CR-02) pins that supersede_memory rejects a
// rule-category target with errRuleNotSupersedable, mirroring
// TestUpdateMemoryRuleGuardRejectsUnshare/TestSetVisibilityRejectsRule — a
// rule must be deleted, never superseded, so it never silently vanishes from
// list_rules' "complete rule set" index (Store.List's unconditional
// superseded_by gate).
func TestSupersedeMemoryRejectsRule(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "rule:repo:supersede-rule-guard-test"
	t.Cleanup(func() { cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous())) })

	id, sid, err := d.storeRule(ctx, callerFor(ctx, t), storeRuleArgs{
		Content: "some rule", Scope: scope, Summary: "some rule",
	})
	if err != nil {
		t.Fatalf("seed rule: %v", err)
	}

	_, _, err = d.supersedeMemory(ctx, callerFor(ctx, t), supersedeArgs{
		storeArgs:  storeArgs{Content: "corrected rule text", Scope: scope, Category: "rule", Source: "user-said"},
		Supersedes: []string{sid},
	})
	if err == nil {
		t.Fatal("expected supersede_memory on a rule to be rejected")
	}
	if !errors.Is(err, errRuleNotSupersedable) {
		t.Errorf("want errRuleNotSupersedable, got %v", err)
	}

	// The rule is untouched: not back-stamped, and still present in list_rules.
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get rule: %v", err)
	}
	if got.SupersededBy != nil {
		t.Errorf("rule.SupersededBy = %v, want nil (rejected supersede must not stamp)", got.SupersededBy)
	}
	rules, _, err := d.listRules(ctx, callerFor(ctx, t), listRulesArgs{Scopes: []string{scope}})
	if err != nil {
		t.Fatalf("listRules: %v", err)
	}
	found := false
	for _, r := range rules {
		if rv, ok := r.(ruleView); ok && rv.ID == id {
			found = true
		}
	}
	if !found {
		t.Errorf("rule %s missing from list_rules after rejected supersede: %+v", id, rules)
	}
}

// TestSupersedeMemoryEmbedNotCalledForNonOwner (CR-03) mirrors
// TestUpdateMemoryEmbedNotCalledForNonOwner: a caller superseding a target
// they do not own must be rejected BEFORE the billable Embed call and the
// Qdrant-hitting MintShortID call — reproducing update_memory's
// cost-amplification hardening for supersede_memory.
func TestSupersedeMemoryEmbedNotCalledForNonOwner(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:supersede-embed-gate"

	stampedID := "a8a8a8a8-0000-0000-0000-000000000001"
	stamped := store.Memory{
		ID: stampedID, Content: "original", Scope: scope,
		Owner: "sub-owner", Category: "convention",
		Source: "agent-inferred", CreatedAt: timeNow(),
	}
	if err := d.st.Upsert(ctx, stamped, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed stamped record: %v", err)
	}
	defer func() {
		cleanupErr(t, "Delete "+stampedID, d.st.Delete(ctx, stampedID, store.Authenticated("sub-owner")))
	}()

	counter := &countingEmbedder{}
	d.em = counter

	// Non-owner call (anonymous ctx -> sub=="" != "sub-owner") must fail
	// without embedding or minting a short id.
	_, _, err := d.supersedeMemory(ctx, callerFor(ctx, t), supersedeArgs{
		storeArgs:  storeArgs{Content: "hijack", Scope: scope, Category: "convention", Source: "agent-inferred"},
		Supersedes: []string{stampedID},
	})
	if err == nil {
		t.Fatal("non-owner supersedeMemory: expected error, got nil")
	}
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("non-owner supersedeMemory: want ErrNotFound, got %v", err)
	}
	if counter.calls != 0 {
		t.Errorf("non-owner supersedeMemory: embed must not be called; got %d call(s)", counter.calls)
	}
}

// TestResolveAndAuthorizeSupersedeTargets pins Classes 1-2 of the staged
// preflight (03.1-03) directly against resolveAndAuthorizeSupersedeTargets:
// the set-shape guard, and the THREE causes that all collapse into the same
// addressability class — resolution-not-found, resolution-ambiguous, and
// not-owned — proving 404-indistinguishability at the function boundary
// itself, before any handler-tier composition.
func TestResolveAndAuthorizeSupersedeTargets(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "sub-resolve-authorize")
	c := callerFor(ctx, t)
	scope := "iso-test:project:resolve-authorize"

	ownedID, ownedSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "owned", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed owned: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete owned", st.Delete(context.Background(), ownedID, store.Authenticated("sub-resolve-authorize")))
	})

	// A record owned by a DIFFERENT actor — resolves fine (it's a valid
	// UUID) but fails the ownership gate, so it must collapse into the same
	// not-found bucket as a nonexistent id.
	otherOwnedID := "b0000000-0000-0000-0000-000000000001"
	if err := st.Upsert(context.Background(), store.Memory{
		ID: otherOwnedID, ShortID: "otherowned", Content: "not yours", Scope: scope,
		Owner: "sub-someone-else", Category: "gotcha", Source: "user-said", CreatedAt: timeNow(),
	}, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed other-owned: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete other-owned", st.Delete(context.Background(), otherOwnedID, store.Authenticated("sub-someone-else")))
	})

	// Two records sharing one short id, owned by two different actors —
	// forces ResolvePointID's global ambiguity path (bypasses MintShortID's
	// collision-retry by writing directly, mirroring
	// store_test.go#TestResolvePointIDAmbiguous).
	for i, id := range []string{"b0000000-0000-0000-0000-000000000002", "b0000000-0000-0000-0000-000000000003"} {
		owner := fmt.Sprintf("sub-ambig-%d", i)
		if err := st.Upsert(context.Background(), store.Memory{
			ID: id, ShortID: "ambigambig", Content: "dup", Scope: scope,
			Owner: owner, Category: "gotcha", Source: "user-said", CreatedAt: timeNow(),
		}, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed ambiguous %d: %v", i, err)
		}
		t.Cleanup(func() {
			cleanupErr(t, "Delete ambiguous", st.Delete(context.Background(), id, store.Authenticated(owner)))
		})
	}

	t.Run("empty set", func(t *testing.T) {
		_, err := d.resolveAndAuthorizeSupersedeTargets(ctx, c, []string{})
		var ae *argError
		if !errors.As(err, &ae) || ae.Hint != HintRequired {
			t.Fatalf("empty set: err = %v, want argError field=supersedes hint=required", err)
		}
	})

	t.Run("blank entry", func(t *testing.T) {
		_, err := d.resolveAndAuthorizeSupersedeTargets(ctx, c, []string{"   "})
		var ae *argError
		if !errors.As(err, &ae) || ae.Hint != HintRequired {
			t.Fatalf("blank entry: err = %v, want argError field=supersedes hint=required", err)
		}
	})

	t.Run("nonexistent id collapses to not-found", func(t *testing.T) {
		_, err := d.resolveAndAuthorizeSupersedeTargets(ctx, c, []string{"zzzzzzzzzz"})
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("nonexistent id: err = %v, want ErrNotFound", err)
		}
	})

	t.Run("ambiguous short id collapses to not-found", func(t *testing.T) {
		_, err := d.resolveAndAuthorizeSupersedeTargets(ctx, c, []string{"ambigambig"})
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("ambiguous id: err = %v, want ErrNotFound (collapsed)", err)
		}
		if errors.Is(err, store.ErrAmbiguousShortID) {
			t.Errorf("ambiguous id: err %v must not surface ErrAmbiguousShortID as its own class", err)
		}
	})

	t.Run("not-owned id collapses to not-found", func(t *testing.T) {
		_, err := d.resolveAndAuthorizeSupersedeTargets(ctx, c, []string{otherOwnedID})
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("not-owned id: err = %v, want ErrNotFound (collapsed)", err)
		}
	})

	t.Run("owned target resolves", func(t *testing.T) {
		targets, err := d.resolveAndAuthorizeSupersedeTargets(ctx, c, []string{ownedSID})
		if err != nil {
			t.Fatalf("owned target: %v", err)
		}
		if len(targets) != 1 || targets[0].Input != ownedSID || targets[0].ID != ownedID {
			t.Fatalf("owned target: got %+v, want one target Input=%q ID=%q", targets, ownedSID, ownedID)
		}
	})

	t.Run("duplicate spellings dedupe over resolved id", func(t *testing.T) {
		targets, err := d.resolveAndAuthorizeSupersedeTargets(ctx, c, []string{ownedID, ownedSID})
		if err != nil {
			t.Fatalf("duplicate spellings: %v", err)
		}
		if len(targets) != 1 || targets[0].Input != ownedID {
			t.Fatalf("duplicate spellings: got %+v, want one target with first-occurrence Input=%q", targets, ownedID)
		}
	})
}

// TestValidateSupersedeTargetState pins Classes 3-4 of the staged preflight
// (03.1-03) directly against validateSupersedeTargetState: rule immutability
// and already-superseded, evaluated only over already-resolved,
// already-owned resolvedSupersedeTarget values — nothing here can be reached
// by a non-owned or nonexistent target, since Class 2 already filtered those
// out before this stage ever runs.
func TestValidateSupersedeTargetState(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	c := callerFor(ctx, t)

	live := resolvedSupersedeTarget{Input: "live-in", ID: "live-id", Rec: store.Memory{Category: "gotcha"}}
	rule := resolvedSupersedeTarget{Input: "rule-in", ID: "rule-id", Rec: store.Memory{Category: "rule"}}
	superseded := resolvedSupersedeTarget{Input: "superseded-in", ID: "superseded-id", Rec: store.Memory{Category: "gotcha", SupersededBy: strp("winner-id")}}

	t.Run("all live: no error", func(t *testing.T) {
		if err := d.validateSupersedeTargetState(ctx, c, []resolvedSupersedeTarget{live}, false); err != nil {
			t.Fatalf("all-live: unexpected error: %v", err)
		}
	})

	t.Run("rule target rejected, named", func(t *testing.T) {
		err := d.validateSupersedeTargetState(ctx, c, []resolvedSupersedeTarget{live, rule}, false)
		if !errors.Is(err, errRuleNotSupersedable) {
			t.Fatalf("rule target: err = %v, want errRuleNotSupersedable", err)
		}
		if !strings.Contains(err.Error(), "rule-in") {
			t.Errorf("rule target: err %v does not name %q", err, "rule-in")
		}
		if strings.Contains(err.Error(), "live-in") {
			t.Errorf("rule target: err %v names non-offending target %q", err, "live-in")
		}
	})

	t.Run("already-superseded target rejected, named", func(t *testing.T) {
		err := d.validateSupersedeTargetState(ctx, c, []resolvedSupersedeTarget{live, superseded}, false)
		if !errors.Is(err, store.ErrAlreadySuperseded) {
			t.Fatalf("already-superseded: err = %v, want store.ErrAlreadySuperseded", err)
		}
		if !strings.Contains(err.Error(), "superseded-in") {
			t.Errorf("already-superseded: err %v does not name %q", err, "superseded-in")
		}
	})

	t.Run("rule class wins over already-superseded when both present", func(t *testing.T) {
		err := d.validateSupersedeTargetState(ctx, c, []resolvedSupersedeTarget{rule, superseded}, false)
		if !errors.Is(err, errRuleNotSupersedable) {
			t.Fatalf("rule-before-superseded: err = %v, want errRuleNotSupersedable", err)
		}
		if errors.Is(err, store.ErrAlreadySuperseded) {
			t.Errorf("rule-before-superseded: err %v unexpectedly also matches ErrAlreadySuperseded", err)
		}
	})
}

// TestSupersedeMemoryMultiNamesAllNotFoundTargets (03.1-03 Task 3, D-11)
// pins that a set naming two unresolvable targets alongside one live owned
// target rejects ONCE, naming BOTH missing targets and never the valid one —
// a caller fixing a bad set learns the full picture in one round trip.
func TestSupersedeMemoryMultiNamesAllNotFoundTargets(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-multi-notfound")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-multi-notfound"

	validID, validSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "kept", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed valid: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete valid", d.st.Delete(context.Background(), validID, store.Authenticated("sub-supersede-multi-notfound")))
	})

	missing1, missing2 := "notfound001", "notfound002"
	_, _, err = d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs:  storeArgs{Content: "merged", Scope: scope, Category: "gotcha", Source: "user-said"},
		Supersedes: []string{validSID, missing1, missing2},
	})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("err = %v, want store.ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), missing1) || !strings.Contains(err.Error(), missing2) {
		t.Errorf("err %v does not name both missing targets %q, %q", err, missing1, missing2)
	}
	if strings.Contains(err.Error(), validSID) {
		t.Errorf("err %v unexpectedly names the valid, non-offending target %q", err, validSID)
	}
}

// TestSupersedeMemoryMultiIndistinguishable (03.1-03 Task 3, T-03.1-01 —
// security-relevant) is the whole-rejection comparison: a target owned by a
// different actor and a target id that exists nowhere must produce
// byte-identical rejections after substituting the target string. Asserting
// only "both are not-found" would still pass if one message said "not
// yours" — this test compares the entire rendered error.
func TestSupersedeMemoryMultiIndistinguishable(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "sub-supersede-multi-indist")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-multi-indist"

	ownedID, ownedSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "kept", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed owned: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete owned", st.Delete(context.Background(), ownedID, store.Authenticated("sub-supersede-multi-indist")))
	})

	nonOwnedID := "c0000000-0000-0000-0000-000000000001"
	if err := st.Upsert(context.Background(), store.Memory{
		ID: nonOwnedID, ShortID: "nonownedxx", Content: "not yours", Scope: scope,
		Owner: "sub-someone-else-indist", Category: "gotcha", Source: "user-said", CreatedAt: timeNow(),
	}, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed non-owned: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete non-owned", st.Delete(context.Background(), nonOwnedID, store.Authenticated("sub-someone-else-indist")))
	})
	missingID := "c0000000-0000-0000-0000-000000000099" // valid UUID shape, never written

	call := func(target string) error {
		_, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
			storeArgs:  storeArgs{Content: "merged", Scope: scope, Category: "gotcha", Source: "user-said"},
			Supersedes: []string{ownedSID, target},
		})
		return err
	}

	errNonOwned := call(nonOwnedID)
	errMissing := call(missingID)

	if !errors.Is(errNonOwned, store.ErrNotFound) || !errors.Is(errMissing, store.ErrNotFound) {
		t.Fatalf("errNonOwned=%v errMissing=%v, want both store.ErrNotFound", errNonOwned, errMissing)
	}
	if strings.Contains(errNonOwned.Error(), ownedSID) || strings.Contains(errMissing.Error(), ownedSID) {
		t.Errorf("a rejection named the non-offending owned target %q: nonOwned=%v missing=%v", ownedSID, errNonOwned, errMissing)
	}

	normNonOwned := strings.ReplaceAll(errNonOwned.Error(), nonOwnedID, "<target>")
	normMissing := strings.ReplaceAll(errMissing.Error(), missingID, "<target>")
	if normNonOwned != normMissing {
		t.Errorf("rejections are distinguishable after normalizing the target string:\n  non-owned: %q\n  missing:   %q", errNonOwned, errMissing)
	}
}

// TestSupersedeMemoryMultiEchoesOriginalInput (03.1-03 Task 3, INV-01) pins
// that a rejected target is echoed as the caller's ORIGINAL short_id, never
// the resolved UUID — the negative half (UUID absent) is the whole point.
func TestSupersedeMemoryMultiEchoesOriginalInput(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "sub-supersede-multi-echo")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-multi-echo"

	otherID := "d0000000-0000-0000-0000-000000000001"
	otherSID := "abtarget99" // no i/l/o: Canonical() must round-trip this literal unchanged
	if err := st.Upsert(context.Background(), store.Memory{
		ID: otherID, ShortID: otherSID, Content: "not yours", Scope: scope,
		Owner: "sub-someone-else-echo", Category: "gotcha", Source: "user-said", CreatedAt: timeNow(),
	}, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed other-owned: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete other-owned", st.Delete(context.Background(), otherID, store.Authenticated("sub-someone-else-echo")))
	})

	resolved, err := st.ResolvePointID(context.Background(), otherSID)
	if err != nil || resolved != otherID {
		t.Fatalf("resolve out of band: got %q, err %v, want %q", resolved, err, otherID)
	}

	_, _, err = d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs:  storeArgs{Content: "merged", Scope: scope, Category: "gotcha", Source: "user-said"},
		Supersedes: []string{otherSID},
	})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("err = %v, want store.ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), otherSID) {
		t.Errorf("err %v does not echo the caller's original short_id input %q", err, otherSID)
	}
	if strings.Contains(err.Error(), otherID) {
		t.Errorf("err %v leaks the resolved UUID %q for a short_id-named target (404-indistinguishability violation)", err, otherID)
	}
}

// TestSupersedeMemoryMultiRejectsRuleTargets (03.1-03 Task 3, INV-02) pins
// that a set naming two rule-category targets alongside one ordinary owned
// target rejects naming BOTH rule targets, not just the first — a merge
// must never become a back door to superseding a rule.
func TestSupersedeMemoryMultiRejectsRuleTargets(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	c := callerFor(ctx, t)
	ruleScope := "rule:repo:supersede-multi-rule-guard"
	ordinaryScope := "iso-test:project:supersede-multi-rule-guard"
	t.Cleanup(func() { cleanupErr(t, "DeleteAll "+ruleScope, d.st.DeleteAll(ctx, ruleScope, store.Anonymous())) })
	t.Cleanup(func() {
		cleanupErr(t, "DeleteAll "+ordinaryScope, d.st.DeleteAll(ctx, ordinaryScope, store.Anonymous()))
	})

	_, ordinarySID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "ordinary", Scope: ordinaryScope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed ordinary: %v", err)
	}
	_, rule1SID, err := d.storeRule(ctx, c, storeRuleArgs{Content: "rule one", Scope: ruleScope, Summary: "rule one"})
	if err != nil {
		t.Fatalf("seed rule1: %v", err)
	}
	_, rule2SID, err := d.storeRule(ctx, c, storeRuleArgs{Content: "rule two", Scope: ruleScope, Summary: "rule two"})
	if err != nil {
		t.Fatalf("seed rule2: %v", err)
	}

	_, _, err = d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs:  storeArgs{Content: "merged", Scope: ordinaryScope, Category: "gotcha", Source: "user-said"},
		Supersedes: []string{ordinarySID, rule1SID, rule2SID},
	})
	if !errors.Is(err, errRuleNotSupersedable) {
		t.Fatalf("err = %v, want errRuleNotSupersedable", err)
	}
	if !strings.Contains(err.Error(), rule1SID) || !strings.Contains(err.Error(), rule2SID) {
		t.Errorf("err %v does not name both rule targets %q, %q", err, rule1SID, rule2SID)
	}
	if strings.Contains(err.Error(), ordinarySID) {
		t.Errorf("err %v unexpectedly names the non-offending ordinary target %q", err, ordinarySID)
	}
}

// TestSupersedeMemoryMultiOffenderOrderIsCallerOrder (03.1-03 Task 3, cycle-3
// review MEDIUM) is the mixed-class ordering case: every other offender test
// in this plan supplies offenders of ONE addressability sub-class, and for
// those the two-pass bucket collection and the caller's order coincide —
// which is exactly why an inversion would be invisible there. A non-owned
// target (collected in the FETCH pass, pass two) and a missing target
// (collected in the RESOLUTION pass, pass one) are run in both input
// orders; the rejection must always name them in the CALLER's order, proven
// by comparing byte offsets, not by which pass collected them.
func TestSupersedeMemoryMultiOffenderOrderIsCallerOrder(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "sub-supersede-multi-order")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-multi-order"

	nonOwnedID := "e0000000-0000-0000-0000-000000000001" // resolves trivially (valid UUID), fails at FetchForUpdate: pass two
	if err := st.Upsert(context.Background(), store.Memory{
		ID: nonOwnedID, ShortID: "orderownxx", Content: "not yours", Scope: scope,
		Owner: "sub-someone-else-order", Category: "gotcha", Source: "user-said", CreatedAt: timeNow(),
	}, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed non-owned: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete non-owned", st.Delete(context.Background(), nonOwnedID, store.Authenticated("sub-someone-else-order")))
	})
	missingSID := "zzzznotfnd" // short_id form, never seeded: fails at ResolvePointID itself, pass one

	check := func(t *testing.T, order []string, wantFirst, wantSecond string) {
		t.Helper()
		_, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
			storeArgs:  storeArgs{Content: "merged", Scope: scope, Category: "gotcha", Source: "user-said"},
			Supersedes: order,
		})
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("err = %v, want store.ErrNotFound", err)
		}
		msg := err.Error()
		iFirst := strings.Index(msg, wantFirst)
		iSecond := strings.Index(msg, wantSecond)
		if iFirst < 0 || iSecond < 0 {
			t.Fatalf("err %q does not name both offenders %q, %q", msg, wantFirst, wantSecond)
		}
		if iFirst >= iSecond {
			t.Errorf("err %q: offender order is wrong — want caller order %q before %q", msg, wantFirst, wantSecond)
		}
	}

	// Without the index-stable sort, this case renders "missing, nonOwned"
	// (pass order) instead of the caller's "nonOwned, missing" — see the
	// sort's doc comment at its call site in resolveAndAuthorizeSupersedeTargets.
	t.Run("nonOwned then missing (pass-two offender first)", func(t *testing.T) {
		check(t, []string{nonOwnedID, missingSID}, nonOwnedID, missingSID)
	})
	t.Run("missing then nonOwned (pass-one offender first)", func(t *testing.T) {
		check(t, []string{missingSID, nonOwnedID}, missingSID, nonOwnedID)
	})
}

// TestSupersedeMemoryAmbiguousShortIDIndistinguishable (03.1-03 Task 3,
// T-03.1-23 — security-relevant) is the second whole-rejection comparison:
// two records sharing one short id, owned by two DIFFERENT actors (neither
// the caller), must produce a rejection byte-identical to naming a short id
// no record holds. ResolvePointID scrolls the whole collection
// owner-agnostically, so reporting "ambiguous" as its own class would tell
// an unauthenticated guesser that an invented handle matches several
// records they cannot read — the collapse into not-found is what stops the
// resolution stage from being a global handle-count oracle.
func TestSupersedeMemoryAmbiguousShortIDIndistinguishable(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "sub-supersede-multi-ambig-third")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-multi-ambig"

	collidingSID := "abcdefghjk" // no i/l/o: Canonical() must round-trip this literal unchanged
	ids := []string{"f0000000-0000-0000-0000-000000000001", "f0000000-0000-0000-0000-000000000002"}
	for i, id := range ids {
		owner := fmt.Sprintf("sub-ambig-owner-%d", i)
		if err := st.Upsert(context.Background(), store.Memory{
			ID: id, ShortID: collidingSID, Content: "colliding", Scope: scope,
			Owner: owner, Category: "gotcha", Source: "user-said", CreatedAt: timeNow(),
		}, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed colliding %d: %v", i, err)
		}
		t.Cleanup(func() {
			cleanupErr(t, "Delete colliding", st.Delete(context.Background(), id, store.Authenticated(owner)))
		})
	}
	noSuchSID := "nosuchid01" // never seeded

	call := func(sid string) error {
		_, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
			storeArgs:  storeArgs{Content: "merged", Scope: scope, Category: "gotcha", Source: "user-said"},
			Supersedes: []string{sid},
		})
		return err
	}

	errAmbig := call(collidingSID)
	errNoSuch := call(noSuchSID)

	if !errors.Is(errAmbig, store.ErrNotFound) || !errors.Is(errNoSuch, store.ErrNotFound) {
		t.Fatalf("errAmbig=%v errNoSuch=%v, want both store.ErrNotFound", errAmbig, errNoSuch)
	}
	if errors.Is(errAmbig, store.ErrAmbiguousShortID) {
		t.Errorf("errAmbig %v surfaces ErrAmbiguousShortID as its own class", errAmbig)
	}

	normAmbig := strings.ReplaceAll(errAmbig.Error(), collidingSID, "<target>")
	normNoSuch := strings.ReplaceAll(errNoSuch.Error(), noSuchSID, "<target>")
	if normAmbig != normNoSuch {
		t.Errorf("rejections are distinguishable after normalizing the target string:\n  ambiguous: %q\n  no-such:   %q", errAmbig, errNoSuch)
	}
	if strings.Contains(strings.ToLower(errAmbig.Error()), "ambiguous") {
		t.Errorf("errAmbig %v leaks the word the ambiguity sentinel renders", errAmbig)
	}
	for _, id := range ids {
		if strings.Contains(errAmbig.Error(), id) {
			t.Errorf("errAmbig %v leaks a colliding record's UUID %q", errAmbig, id)
		}
	}
}

// TestSupersedeMemoryStagedByClassOrdering (03.1-03 Task 3) pins that the
// class order is fixed and independent of offender position: a set mixing
// an addressability offender (missing or ambiguous) with a rule target
// always rejects on the addressability class alone — the later class is
// never evaluated, regardless of which position each offender occupies.
func TestSupersedeMemoryStagedByClassOrdering(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := context.Background()
	c := callerFor(ctx, t)
	ruleScope := "rule:repo:supersede-staged-order"
	t.Cleanup(func() { cleanupErr(t, "DeleteAll "+ruleScope, d.st.DeleteAll(ctx, ruleScope, store.Anonymous())) })

	_, ruleSID, err := d.storeRule(ctx, c, storeRuleArgs{Content: "a rule", Scope: ruleScope, Summary: "a rule"})
	if err != nil {
		t.Fatalf("seed rule: %v", err)
	}
	missingSID := "stagedmiss"

	assertAddressabilityWins := func(t *testing.T, order []string) {
		t.Helper()
		_, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
			storeArgs:  storeArgs{Content: "merged", Scope: ruleScope, Category: "gotcha", Source: "user-said"},
			Supersedes: order,
		})
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("err = %v, want store.ErrNotFound (addressability class)", err)
		}
		if errors.Is(err, errRuleNotSupersedable) {
			t.Errorf("err %v unexpectedly also matches errRuleNotSupersedable — the later class must not run", err)
		}
		if strings.Contains(err.Error(), ruleSID) {
			t.Errorf("err %v names the rule target %q — the later class must not be evaluated", err, ruleSID)
		}
	}

	t.Run("missing then rule", func(t *testing.T) {
		assertAddressabilityWins(t, []string{missingSID, ruleSID})
	})
	t.Run("rule then missing", func(t *testing.T) {
		assertAddressabilityWins(t, []string{ruleSID, missingSID})
	})
	t.Run("ambiguous handle then rule: addressability still wins", func(t *testing.T) {
		ambigSID := "stagedambg"
		ids := []string{"a1000000-0000-0000-0000-000000000001", "a1000000-0000-0000-0000-000000000002"}
		for i, id := range ids {
			owner := fmt.Sprintf("sub-staged-ambig-%d", i)
			if err := st.Upsert(context.Background(), store.Memory{
				ID: id, ShortID: ambigSID, Content: "colliding", Scope: ruleScope,
				Owner: owner, Category: "gotcha", Source: "user-said", CreatedAt: timeNow(),
			}, []float32{0.1, 0.2, 0.3}); err != nil {
				t.Fatalf("seed staged-ambig %d: %v", i, err)
			}
			t.Cleanup(func() {
				cleanupErr(t, "Delete staged-ambig", st.Delete(context.Background(), id, store.Authenticated(owner)))
			})
		}
		assertAddressabilityWins(t, []string{ambigSID, ruleSID})
	})
}

// TestSupersedeMemorySchemaAdvertisesTargetBounds (03.1-03 Task 3, cycle-2
// review MEDIUM) is the SOLE test in this repo asserting supersede_memory's
// target-set bounds, against the exact schema-building function
// (supersedeMemoryInputSchema) Register() calls — so the advertised schema
// and this assertion can never drift apart. PD-07 (03.1-00-SUMMARY.md): the
// cap was DROPPED, so only minItems is asserted; maxItems must be absent.
func TestSupersedeMemorySchemaAdvertisesTargetBounds(t *testing.T) {
	schema, err := supersedeMemoryInputSchema()
	if err != nil {
		t.Fatalf("supersedeMemoryInputSchema: %v", err)
	}
	prop, ok := schema.Properties["supersedes"]
	if !ok {
		t.Fatal("schema missing supersedes property")
	}
	if prop.Type != "array" && !slices.Contains(prop.Types, "array") {
		t.Errorf("supersedes schema type = %q (Types=%v), want array", prop.Type, prop.Types)
	}
	if prop.MinItems == nil || *prop.MinItems != 1 {
		t.Errorf("supersedes MinItems = %v, want 1", prop.MinItems)
	}
	if prop.MaxItems != nil {
		t.Errorf("supersedes MaxItems = %d, want nil — PD-07 (03.1-00-SUMMARY.md) dropped the target-set cap", *prop.MaxItems)
	}
}

// TestSupersedeMemorySchemaIncludesIdempotencyKey (D-12) pins that
// supersede_memory's advertised JSON schema now includes idempotency_key:
// the field's prior absence was Phase 25's deliberately deferred scope
// (WR-03, plan T-25-10), closed by this phase, and this test now guards the
// opposite direction — a caller-sent key is a real, advertised,
// replay-safety contract.
//
// Scoped to idempotency_key presence ONLY: type, minItems and maxItems on
// `supersedes` are plan 03.1-03's TestSupersedeMemorySchemaAdvertisesTargetBounds
// — one owner per property (cycle-2 review flagged the cap's value being
// re-transcribed across multiple tests).
func TestSupersedeMemorySchemaIncludesIdempotencyKey(t *testing.T) {
	schema, err := jsonschema.For[supersedeArgs](nil)
	if err != nil {
		t.Fatalf("jsonschema.For[supersedeArgs]: %v", err)
	}
	if _, ok := schema.Properties["idempotency_key"]; !ok {
		t.Errorf("supersede_memory schema does not advertise idempotency_key, want it included (D-12)")
	}
	// Sanity: the schema still carries the fields supersede_memory DOES
	// support, proving the inclusion is targeted, not a broken reflection.
	for _, want := range []string{"content", "scope", "supersedes"} {
		if _, ok := schema.Properties[want]; !ok {
			t.Errorf("supersede_memory schema missing expected field %q: %+v", want, schema.Properties)
		}
	}
}

// TestSupersedeArgsDecodePopulatesIdempotencyKey (D-12) pins the wire-decode
// half now that supersedeArgs' depth-zero json:"-" shadow field is gone (see
// the supersedeArgs doc comment): the promoted storeArgs.IdempotencyKey
// field is the SOLE schema and decode target, so a caller-supplied
// idempotency_key on the wire decodes into it directly — and it is now
// actually READ by checkIdempotentMergeReplay, not silently discarded (see
// TestSupersedeMemoryHonorsIdempotencyKey).
func TestSupersedeArgsDecodePopulatesIdempotencyKey(t *testing.T) {
	var a supersedeArgs
	in := `{"idempotency_key":"probe-key","content":"x","scope":"s","supersedes":["y"]}`
	if err := json.Unmarshal([]byte(in), &a); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if a.IdempotencyKey != "probe-key" {
		t.Errorf("a.IdempotencyKey (promoted) = %q, want %q", a.IdempotencyKey, "probe-key")
	}
}

// TestSupersedeMemoryHonorsIdempotencyKey (D-12) pins that a caller-sent
// idempotency_key on supersede_memory now produces a KEYED write: the
// survivor sits at the deterministic point id (idempotencyPointID) and
// carries a non-empty stored fingerprint — inverted from the pre-phase
// behavior this test used to pin (a normal unkeyed write, key silently
// ignored).
func TestSupersedeMemoryHonorsIdempotencyKey(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-idem")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-idempotency-honored"

	targetID, targetSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original content", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target", d.st.Delete(context.Background(), targetID, store.Authenticated("sub-supersede-idem")))
	})

	newID, newSID, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "corrected content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "honor-me",
		},
		Supersedes: []string{targetSID},
	})
	if err != nil {
		t.Fatalf("supersedeMemory with idempotency_key set: %v", err)
	}
	if newID == "" || newSID == "" {
		t.Fatalf("supersedeMemory returned empty id/short_id: id=%q short_id=%q", newID, newSID)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), newID, store.Authenticated("sub-supersede-idem")))
	})

	wantPointID := idempotencyPointID(c.Subj.Owner(), scope, "honor-me")
	if newID != wantPointID {
		t.Errorf("newID = %q, want the deterministic point id %q (a caller-sent key must produce a keyed write)", newID, wantPointID)
	}

	newRec, err := d.getMemory(ctx, c, idArgs{ID: newID})
	if err != nil {
		t.Fatalf("get new record: %v", err)
	}
	if newRec.Content != "corrected content" {
		t.Errorf("newRec.Content = %q, want %q", newRec.Content, "corrected content")
	}
	if newRec.IdempotencyFingerprint == "" {
		t.Errorf("newRec.IdempotencyFingerprint is empty, want non-empty (a keyed write must stamp a fingerprint)")
	}
}

// TestSupersedeMemoryIdempotencyReplay (D-12) pins SC1 for supersede_memory:
// a keyed merge over two owned targets returns the deterministic point id;
// an identical retry returns the SAME id and short id, with no second
// survivor written and no second embed.
func TestSupersedeMemoryIdempotencyReplay(t *testing.T) {
	d := testDeps(t)
	spy := &countingEmbedder{}
	d.em = spy
	ctx := authedContext(t, "sub-supersede-replay")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-idempotency-replay"

	target1ID, target1SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original one", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 1: %v", err)
	}
	target2ID, target2SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original two", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 2: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target1", d.st.Delete(context.Background(), target1ID, store.Authenticated("sub-supersede-replay")))
		cleanupErr(t, "Delete target2", d.st.Delete(context.Background(), target2ID, store.Authenticated("sub-supersede-replay")))
	})
	spy.calls = 0 // reset after the two seed store_memory calls (each embeds too)

	args := supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "replay-key",
		},
		Supersedes: []string{target1SID, target2SID},
	}

	id1, sid1, err := d.supersedeMemory(ctx, c, args)
	if err != nil {
		t.Fatalf("supersedeMemory (first): %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), id1, store.Authenticated("sub-supersede-replay")))
	})
	wantPointID := idempotencyPointID(c.Subj.Owner(), scope, "replay-key")
	if id1 != wantPointID {
		t.Fatalf("id1 = %q, want deterministic point id %q", id1, wantPointID)
	}
	if spy.calls != 1 {
		t.Fatalf("first call: embed calls = %d, want 1", spy.calls)
	}

	id2, sid2, err := d.supersedeMemory(ctx, c, args)
	if err != nil {
		t.Fatalf("supersedeMemory (second, replay): %v", err)
	}
	if id2 != id1 || sid2 != sid1 {
		t.Errorf("replay id/sid = (%q,%q), want the original (%q,%q)", id2, sid2, id1, sid1)
	}
	if spy.calls != 1 {
		t.Errorf("second (replay) call: embed calls = %d, want still 1 (no second embed)", spy.calls)
	}

	// No second survivor: both targets point at the same original id.
	for _, targetID := range []string{target1ID, target2ID} {
		target, err := d.getMemory(ctx, c, idArgs{ID: targetID})
		if err != nil {
			t.Fatalf("get target %s: %v", targetID, err)
		}
		if target.SupersededBy == nil || *target.SupersededBy != id1 {
			t.Errorf("target %s SupersededBy = %v, want %q", targetID, target.SupersededBy, id1)
		}
	}
}

// TestSupersedeMemoryIdempotencyDifferentTargetSetConflicts (D-13, T-03.1-07)
// pins that a same-key retry with a DIFFERENT target set is rejected as an
// idempotency conflict, never silently applied as a different operation.
func TestSupersedeMemoryIdempotencyDifferentTargetSetConflicts(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-conflict")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-idempotency-conflict"

	target1ID, target1SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original one", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 1: %v", err)
	}
	target2ID, target2SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original two", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 2: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target1", d.st.Delete(context.Background(), target1ID, store.Authenticated("sub-supersede-conflict")))
		cleanupErr(t, "Delete target2", d.st.Delete(context.Background(), target2ID, store.Authenticated("sub-supersede-conflict")))
	})

	id1, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "conflict-key",
		},
		Supersedes: []string{target1SID},
	})
	if err != nil {
		t.Fatalf("supersedeMemory (first): %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), id1, store.Authenticated("sub-supersede-conflict")))
	})

	_, _, err = d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "conflict-key",
		},
		Supersedes: []string{target1SID, target2SID},
	})
	if err == nil {
		t.Fatal("same key, different target set: want an idempotency conflict, got nil")
	}
	if !errors.Is(err, store.ErrIdempotencyConflict) {
		t.Errorf("err = %v, want wrapping store.ErrIdempotencyConflict", err)
	}

	// No new record was written for the conflicting call: target2 is untouched.
	target2, err := d.getMemory(ctx, c, idArgs{ID: target2ID})
	if err != nil {
		t.Fatalf("get target2: %v", err)
	}
	if target2.SupersededBy != nil {
		t.Errorf("target2.SupersededBy = %v, want nil (the conflicting call must not write)", target2.SupersededBy)
	}
}

// TestSupersedeMemoryIdempotencyReorderedSetReplays (D-12) pins that the
// merge fingerprint is order-independent: the same key and content, over
// the same target set supplied in reverse order, replays rather than
// conflicting. PD-01 ruled dedupe-silently (03.1-00-SUMMARY.md), so this
// case ALSO covers a duplicated entry in the reordered set — after dedupe
// both spellings resolve to the same set, and the replay must still fire.
func TestSupersedeMemoryIdempotencyReorderedSetReplays(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-reorder")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-idempotency-reorder"

	target1ID, target1SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original one", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 1: %v", err)
	}
	target2ID, target2SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original two", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 2: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target1", d.st.Delete(context.Background(), target1ID, store.Authenticated("sub-supersede-reorder")))
		cleanupErr(t, "Delete target2", d.st.Delete(context.Background(), target2ID, store.Authenticated("sub-supersede-reorder")))
	})

	id1, sid1, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "reorder-key",
		},
		Supersedes: []string{target1SID, target2SID},
	})
	if err != nil {
		t.Fatalf("supersedeMemory (first): %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), id1, store.Authenticated("sub-supersede-reorder")))
	})

	// Reversed order, plus a duplicated entry (PD-01 dedupe-silently): must
	// still replay.
	id2, sid2, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "reorder-key",
		},
		Supersedes: []string{target2SID, target1SID, target2SID},
	})
	if err != nil {
		t.Fatalf("supersedeMemory (reordered+duplicated retry): want a replay, got error: %v", err)
	}
	if id2 != id1 || sid2 != sid1 {
		t.Errorf("reordered+duplicated retry id/sid = (%q,%q), want the original (%q,%q)", id2, sid2, id1, sid1)
	}
}

// TestSupersedeMemoryReplayPrecedesAlreadySupersededPreflight is the D-14
// proof: a keyed merge stamps its target superseded_by the new record —
// simulating an unobserved success — and the identical retry must still
// return the ORIGINAL id and short id, not the already-superseded
// rejection. Ordered the other way (replay check after
// validateSupersedeTargetState), this is the only test that catches the
// mistake: every happy-path test passes either way.
func TestSupersedeMemoryReplayPrecedesAlreadySupersededPreflight(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-precedence")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-replay-precedence"

	targetID, targetSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target", d.st.Delete(context.Background(), targetID, store.Authenticated("sub-supersede-precedence")))
	})

	args := supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "precedence-key",
		},
		Supersedes: []string{targetSID},
	}
	id1, sid1, err := d.supersedeMemory(ctx, c, args)
	if err != nil {
		t.Fatalf("supersedeMemory (first): %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), id1, store.Authenticated("sub-supersede-precedence")))
	})

	// The target now carries superseded_by — simulating a caller who never
	// observed the first call's success and retries.
	target, err := d.getMemory(ctx, c, idArgs{ID: targetID})
	if err != nil {
		t.Fatalf("get target: %v", err)
	}
	if target.SupersededBy == nil || *target.SupersededBy != id1 {
		t.Fatalf("target.SupersededBy = %v, want %q (setup invariant)", target.SupersededBy, id1)
	}

	id2, sid2, err := d.supersedeMemory(ctx, c, args)
	if err != nil {
		t.Fatalf("supersedeMemory (retry after unobserved success): want the original answer, got error: %v", err)
	}
	if id2 != id1 || sid2 != sid1 {
		t.Errorf("retry id/sid = (%q,%q), want the original (%q,%q)", id2, sid2, id1, sid1)
	}
}

// TestSupersedeMemoryUnkeyedUnchanged pins that an unkeyed merge behaves
// exactly as before D-12: a fresh non-deterministic id, an empty stored
// fingerprint, and no deterministic-lookup round trip (checkIdempotentMergeReplay
// returns immediately on an empty key).
func TestSupersedeMemoryUnkeyedUnchanged(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-unkeyed")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-unkeyed"

	targetID, targetSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target", d.st.Delete(context.Background(), targetID, store.Authenticated("sub-supersede-unkeyed")))
	})

	newID, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs:  storeArgs{Content: "merged", Scope: scope, Category: "gotcha", Source: "user-said"},
		Supersedes: []string{targetSID},
	})
	if err != nil {
		t.Fatalf("supersedeMemory: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), newID, store.Authenticated("sub-supersede-unkeyed")))
	})

	wantDeterministicID := idempotencyPointID(c.Subj.Owner(), scope, "")
	if newID == wantDeterministicID {
		t.Errorf("newID = %q, unexpectedly equals a deterministic point id derived from an empty key", newID)
	}

	newRec, err := d.getMemory(ctx, c, idArgs{ID: newID})
	if err != nil {
		t.Fatalf("get new record: %v", err)
	}
	if newRec.IdempotencyFingerprint != "" {
		t.Errorf("newRec.IdempotencyFingerprint = %q, want empty (unkeyed write must not stamp a fingerprint)", newRec.IdempotencyFingerprint)
	}
}

// TestSupersedeMemoryOversizedKeyRejected pins IN-01 for supersede_memory: an
// oversized idempotency_key is rejected before the billable Embed call and
// the Qdrant-hitting MintShortID call.
func TestSupersedeMemoryOversizedKeyRejected(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-oversized")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-oversized-key"

	stampedID := "a9a9a9a9-0000-0000-0000-000000000001"
	stamped := store.Memory{
		ID: stampedID, Content: "original", Scope: scope,
		Owner: c.Subj.Owner(), Category: "gotcha",
		Source: "user-said", CreatedAt: timeNow(),
	}
	if err := d.st.Upsert(context.Background(), stamped, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed stamped record: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete "+stampedID, d.st.Delete(context.Background(), stampedID, store.Authenticated("sub-supersede-oversized")))
	})

	counter := &countingEmbedder{}
	d.em = counter

	_, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: strings.Repeat("k", maxIdempotencyKeyBytes+1),
		},
		Supersedes: []string{stampedID},
	})
	if err == nil {
		t.Fatal("oversized idempotency_key should be rejected, got nil error")
	}
	if !errors.Is(err, store.ErrInvalidArgument) {
		t.Fatalf("error = %v, want wrapping store.ErrInvalidArgument", err)
	}
	if counter.calls != 0 {
		t.Errorf("oversized idempotency_key: embed must not be called; got %d call(s)", counter.calls)
	}
}

// TestSupersedeMemoryOversizedTargetRejected (WR-01, 03.1 cycle-4 review)
// proves an individual `supersedes` entry exceeding maxSupersedeTargetBytes
// is rejected by Class 1 (set shape) before any store call — mirroring
// TestSupersedeMemoryOversizedKeyRejected's shape for IdempotencyKey. This
// bounds the LENGTH of one entry only: PD-07 (03.1-00-SUMMARY.md) already
// declined a cap on the NUMBER of targets, and this test does not revisit
// that — a set with many short entries stays fully accepted by Class 1;
// only an individual entry over the byte bound is rejected.
func TestSupersedeMemoryOversizedTargetRejected(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-oversized-target")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-oversized-target"

	counter := &countingEmbedder{}
	d.em = counter

	_, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged", Scope: scope, Category: "gotcha", Source: "user-said",
		},
		Supersedes: []string{strings.Repeat("t", maxSupersedeTargetBytes+1)},
	})
	if err == nil {
		t.Fatal("oversized supersedes entry should be rejected, got nil error")
	}
	if !errors.Is(err, store.ErrInvalidArgument) {
		t.Fatalf("error = %v, want wrapping store.ErrInvalidArgument", err)
	}
	if counter.calls != 0 {
		t.Errorf("oversized supersedes entry: embed must not be called; got %d call(s)", counter.calls)
	}
}

// TestSupersedeMemoryConcurrentIdenticalKeyReturnsSameSurvivor (T-03.1-26,
// cycle-1/cycle-2 review) proves two SIMULTANEOUS identical keyed merges
// both return the SAME persisted survivor id and short id — not merely "an"
// id each, but the one actually stored at the deterministic point.
//
// Which goroutine wins is nondeterministic and this test does not assume:
// the WINNER reaches Upsert and gets its short id from the keyed post-write
// re-read (mirrors persistAndEnqueue's tail); the LOSER is rejected under
// the target locks by Store.Supersede's already-superseded check BEFORE
// Upsert, so it never reaches that re-read and gets its answer from
// resolveLostMergeRace on a fingerprint match. A test attributing both
// answers to the post-write re-read would be asserting something the code
// cannot do.
func TestSupersedeMemoryConcurrentIdenticalKeyReturnsSameSurvivor(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-concurrent-key")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-concurrent-key"

	target1ID, target1SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original one", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 1: %v", err)
	}
	target2ID, target2SID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original two", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store 2: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target1", d.st.Delete(context.Background(), target1ID, store.Authenticated("sub-supersede-concurrent-key")))
		cleanupErr(t, "Delete target2", d.st.Delete(context.Background(), target2ID, store.Authenticated("sub-supersede-concurrent-key")))
	})

	args := supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "concurrent-key",
		},
		Supersedes: []string{target1SID, target2SID},
	}

	type result struct {
		id, sid string
		err     error
	}
	var wg sync.WaitGroup
	results := make([]result, 2)
	wg.Add(2)
	for i := range 2 {
		go func(i int) {
			defer wg.Done()
			id, sid, err := d.supersedeMemory(ctx, c, args)
			results[i] = result{id, sid, err}
		}(i)
	}
	wg.Wait()

	for i, r := range results {
		if r.err != nil {
			t.Fatalf("caller %d: supersedeMemory: %v", i, r.err)
		}
	}
	if results[0].id != results[1].id {
		t.Fatalf("caller 0 id = %q, caller 1 id = %q, want equal", results[0].id, results[1].id)
	}
	if results[0].sid != results[1].sid {
		t.Fatalf("caller 0 short id = %q, caller 1 short id = %q, want equal", results[0].sid, results[1].sid)
	}
	survivorID := results[0].id
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), survivorID, store.Authenticated("sub-supersede-concurrent-key")))
	})

	persisted, err := d.st.Get(ctx, survivorID)
	if err != nil {
		t.Fatalf("Get survivor: %v", err)
	}
	if persisted.ShortID != results[0].sid {
		t.Errorf("returned short id = %q, persisted short id = %q, want equal (the answer returned must be the one actually stored)", results[0].sid, persisted.ShortID)
	}
}

// lostRaceStore embeds *spyStore and overrides ONLY Supersede, to
// deterministically reproduce the window a real losing racer sees: the
// deterministic point id is ABSENT at checkIdempotentMergeReplay's pre-check
// (so the handler proceeds all the way to Store.Supersede) but PRESENT by
// the time the store rejects the call — exactly the race resolveLostMergeRace
// exists to recover from. The override writes the WINNER's record directly
// into the embedded spy's map (never through Upsert, mirroring how the real
// Store.Supersede rejects a losing racer BEFORE its own Upsert) and then
// returns the store-tier already-superseded rejection, in that order — the
// same order a real winner holding the target lock produces relative to a
// real loser. See TestSupersedeMemoryLostRaceFingerprintMismatchConflicts
// for why a sequential (non-scripted) setup cannot reach this branch.
type lostRaceStore struct {
	*spyStore
	winnerID, winnerFP string
}

func (l *lostRaceStore) Supersede(_ context.Context, _ store.Memory, _ []float32, targets []string, subj store.Subject) error {
	owner := ownerOfSubject(subj)
	l.mu.Lock()
	l.record("Supersede", owner, targets[0])
	l.records[l.winnerID] = store.Memory{
		ID: l.winnerID, Owner: owner, IdempotencyFingerprint: l.winnerFP,
	}
	l.mu.Unlock()
	return fmt.Errorf("%w: %s", store.ErrAlreadySuperseded, targets[0])
}

// TestSupersedeMemoryLostRaceFingerprintMismatchConflicts (T-03.1-26,
// cycle-3 review HIGH) is the mismatch half of the lost-race recovery,
// reached only when the deterministic point is ABSENT at
// checkIdempotentMergeReplay's pre-check and PRESENT by the time the store
// rejects the call — exactly what a real losing racer sees.
//
// A sequential setup (keyed merge with key K, then re-submit key K with
// different content) CANNOT reach resolveLostMergeRace: by the second call a
// record already sits at the deterministic point, so
// checkIdempotentMergeReplay's own Get finds it and returns the conflict
// BEFORE Store.Supersede is ever called — Supersede never runs,
// resolveLostMergeRace is never entered, and because both paths return the
// same store.ErrIdempotencyConflict sentinel the assertion would pass anyway
// (cycle-3's exact defect: deleting the helper would not have failed that
// shape). This test reproduces the real window deterministically with a
// scripted store instead, and asserts the call sequence, not only the
// sentinel.
func TestSupersedeMemoryLostRaceFingerprintMismatchConflicts(t *testing.T) {
	sp := newSpyStore()
	ctx := authedContext(t, "sub-supersede-lostrace")
	c := callerFor(ctx, t)
	owner := c.Subj.Owner()
	scope := "iso-test:project:supersede-lostrace"
	const key = "lostrace-key"

	targetID := "c0000000-0000-0000-0000-000000000001"
	sp.records[targetID] = store.Memory{ID: targetID, Owner: owner, Category: "gotcha", Scope: scope}

	pointID := idempotencyPointID(owner, scope, key)
	lrs := &lostRaceStore{spyStore: sp, winnerID: pointID, winnerFP: "deliberately-different-fingerprint"}
	d := &deps{st: lrs, em: fakeEmbedder{}}

	a := supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: key,
		},
		Supersedes: []string{targetID},
	}

	// Guard against the setup silently degenerating: the seeded winner's
	// fingerprint must differ from what the caller's own call would compute —
	// a future edit that accidentally makes them equal must turn this test
	// red rather than quietly exercise the match branch instead.
	if lrs.winnerFP == mergeFingerprint(a.storeArgs, []string{targetID}) {
		t.Fatal("test setup invariant violated: seeded winner fingerprint must differ from the caller's own")
	}

	_, _, err := d.supersedeMemory(ctx, c, a)

	log := sp.callLog()
	supersedeCount, getPoints := 0, 0
	firstGetIdx, supersedeIdx, secondGetIdx := -1, -1, -1
	for i, call := range log {
		switch {
		case call.Method == "Supersede":
			supersedeCount++
			supersedeIdx = i
		case call.Method == "Get" && call.Args == pointID:
			getPoints++
			if firstGetIdx == -1 {
				firstGetIdx = i
			} else if secondGetIdx == -1 {
				secondGetIdx = i
			}
		case call.Method == "Upsert":
			t.Fatalf("Upsert was called (log=%+v); the loser must never write", log)
		}
	}
	if supersedeCount != 1 {
		t.Fatalf("Supersede call count = %d, want 1 (log=%+v)", supersedeCount, log)
	}
	if getPoints != 2 {
		t.Fatalf("Get(%s) call count = %d, want 2 — one from checkIdempotentMergeReplay, one from resolveLostMergeRace (log=%+v)", pointID, getPoints, log)
	}
	if firstGetIdx >= supersedeIdx || supersedeIdx >= secondGetIdx {
		t.Fatalf("Get/Supersede/Get ordering wrong: firstGet=%d Supersede=%d secondGet=%d (log=%+v)", firstGetIdx, supersedeIdx, secondGetIdx, log)
	}

	if !errors.Is(err, store.ErrIdempotencyConflict) {
		t.Errorf("err = %v, want wrapping store.ErrIdempotencyConflict", err)
	}
	if errors.Is(err, store.ErrAlreadySuperseded) {
		t.Errorf("err = %v, must NOT wrap store.ErrAlreadySuperseded (the mismatch is a conflict, not the store-tier rejection)", err)
	}
}

// errStore embeds *spyStore and overrides Get to return a fixed transport
// error for one specific id — spyStore itself has no way to return anything
// but ErrNotFound or nil, and TestResolveLostMergeRaceBranches' read-error
// subtest needs a genuine non-sentinel failure.
type errStore struct {
	*spyStore
	errID string
	err   error
}

func (e *errStore) Get(ctx context.Context, id string) (store.Memory, error) {
	if id == e.errID {
		return store.Memory{}, e.err
	}
	return e.spyStore.Get(ctx, id)
}

// TestResolveLostMergeRaceBranches is the recovery contract, table-driven,
// calling resolveLostMergeRace DIRECTLY so reachability is a property of the
// call rather than of a setup — the branch coverage
// TestSupersedeMemoryLostRaceFingerprintMismatchConflicts deliberately does
// not duplicate end to end.
func TestResolveLostMergeRaceBranches(t *testing.T) {
	baseArgs := supersedeArgs{
		storeArgs:  storeArgs{Content: "merged", Scope: "iso-test:project:lost-race-branches", Category: "gotcha", Source: "user-said"},
		Supersedes: []string{"whatever"},
	}
	targets := []string{"target-a"}
	otherErr := errors.New("some other store error")
	transportErr := errors.New("transport failure")

	t.Run("empty point id returns incoming error unchanged", func(t *testing.T) {
		d, _ := newSpyDeps()
		incoming := fmt.Errorf("%w: whatever", store.ErrAlreadySuperseded)
		id, sid, err := d.resolveLostMergeRace(context.Background(), baseArgs, targets, "", incoming)
		if id != "" || sid != "" || !errors.Is(err, incoming) {
			t.Errorf("got (%q,%q,%v), want (\"\",\"\",the exact incoming error instance unchanged)", id, sid, err)
		}
	})

	t.Run("non-already-superseded error returns unchanged", func(t *testing.T) {
		d, _ := newSpyDeps()
		id, sid, err := d.resolveLostMergeRace(context.Background(), baseArgs, targets, "point-id", otherErr)
		if id != "" || sid != "" || !errors.Is(err, otherErr) {
			t.Errorf("got (%q,%q,%v), want (\"\",\"\",otherErr unchanged)", id, sid, err)
		}
	})

	t.Run("deterministic point absent returns incoming error unchanged", func(t *testing.T) {
		d, _ := newSpyDeps()
		incoming := fmt.Errorf("%w: target-a", store.ErrAlreadySuperseded)
		id, sid, err := d.resolveLostMergeRace(context.Background(), baseArgs, targets, "absent-point-id", incoming)
		if id != "" || sid != "" || !errors.Is(err, incoming) {
			t.Errorf("got (%q,%q,%v), want (\"\",\"\",incoming unchanged)", id, sid, err)
		}
	})

	t.Run("point read transport error returns that error", func(t *testing.T) {
		sp := newSpyStore()
		es := &errStore{spyStore: sp, errID: "err-point-id", err: transportErr}
		d := &deps{st: es, em: fakeEmbedder{}}
		incoming := fmt.Errorf("%w: target-a", store.ErrAlreadySuperseded)
		id, sid, err := d.resolveLostMergeRace(context.Background(), baseArgs, targets, "err-point-id", incoming)
		if id != "" || sid != "" || !errors.Is(err, transportErr) {
			t.Errorf("got (%q,%q,%v), want (\"\",\"\",transportErr)", id, sid, err)
		}
		if errors.Is(err, store.ErrAlreadySuperseded) {
			t.Errorf("err = %v, must not be the already-superseded rejection (a transport failure must not be masked)", err)
		}
	})

	t.Run("stored fingerprint match replays", func(t *testing.T) {
		sp := newSpyStore()
		fp := mergeFingerprint(baseArgs.storeArgs, targets)
		sp.records["match-point-id"] = store.Memory{ID: "match-point-id", ShortID: "SHORTID1", IdempotencyFingerprint: fp}
		d := &deps{st: sp, em: fakeEmbedder{}}
		incoming := fmt.Errorf("%w: target-a", store.ErrAlreadySuperseded)
		id, sid, err := d.resolveLostMergeRace(context.Background(), baseArgs, targets, "match-point-id", incoming)
		if err != nil {
			t.Fatalf("resolveLostMergeRace: want nil error on fingerprint match, got %v", err)
		}
		if id != "match-point-id" || sid != "SHORTID1" {
			t.Errorf("got (%q,%q), want (%q,%q)", id, sid, "match-point-id", "SHORTID1")
		}
	})

	t.Run("stored fingerprint mismatch conflicts", func(t *testing.T) {
		sp := newSpyStore()
		sp.records["mismatch-point-id"] = store.Memory{ID: "mismatch-point-id", ShortID: "SHORTID2", IdempotencyFingerprint: "a-different-fingerprint"}
		d := &deps{st: sp, em: fakeEmbedder{}}
		incoming := fmt.Errorf("%w: target-a", store.ErrAlreadySuperseded)
		id, sid, err := d.resolveLostMergeRace(context.Background(), baseArgs, targets, "mismatch-point-id", incoming)
		if !errors.Is(err, store.ErrIdempotencyConflict) {
			t.Errorf("err = %v, want wrapping store.ErrIdempotencyConflict", err)
		}
		if errors.Is(err, store.ErrAlreadySuperseded) {
			t.Errorf("err = %v, must NOT wrap store.ErrAlreadySuperseded on a mismatch", err)
		}
		if id != "" || sid != "" {
			t.Errorf("got (%q,%q), want empty on conflict", id, sid)
		}
	})
}

// TestSupersedeMemoryReplayAfterTargetDeletedRejects pins PD-09's documented
// narrowing: because the replay check runs AFTER existence and ownership
// (resolveAndAuthorizeSupersedeTargets), a retry whose target was deleted in
// the meantime does NOT replay — it is rejected as not found, the same as
// any other missing target. This is the deliberate cost of the ordering:
// weaker than key-alone replay semantics, and published in
// reference/tools.md, not only pinned here.
func TestSupersedeMemoryReplayAfterTargetDeletedRejects(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-deleted-target")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-replay-deleted"

	targetID, targetSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store: %v", err)
	}

	args := supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "deleted-target-key",
		},
		Supersedes: []string{targetSID},
	}
	id1, _, err := d.supersedeMemory(ctx, c, args)
	if err != nil {
		t.Fatalf("supersedeMemory (first): %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), id1, store.Authenticated("sub-supersede-deleted-target")))
	})

	// Delete the target out of band, then repeat the identical keyed call.
	if err := d.st.Delete(context.Background(), targetID, store.Authenticated("sub-supersede-deleted-target")); err != nil {
		t.Fatalf("delete target out of band: %v", err)
	}

	_, _, err = d.supersedeMemory(ctx, c, args)
	if err == nil {
		t.Fatal("retry after target deleted: want a not-found rejection, got nil (replay must not fire)")
	}
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("err = %v, want wrapping store.ErrNotFound (PD-09's narrowing: no replay after existence/ownership was already rejected)", err)
	}
}

// TestSupersedeMemoryCannotSelfLink pins the adjacency edge: a merge naming
// its own survivor as a target. On the unkeyed path this is unreachable by
// construction — the survivor id is a freshly minted UUID the caller cannot
// know at call time — so no equivalent test exists there. On the keyed path
// the survivor's deterministic id IS knowable in advance (derived from
// owner+scope+key), so this proves the keyed path rejects rather than
// silently accepting a cycle: the second call's target set ({survivorID})
// differs from the first call's ({targetID}), so the SAME mismatch mechanism
// TestSupersedeMemoryIdempotencyDifferentTargetSetConflicts pins also closes
// this edge — no separate self-link check exists or is needed.
func TestSupersedeMemoryCannotSelfLink(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-selflink")
	c := callerFor(ctx, t)
	scope := "iso-test:project:supersede-selflink"

	targetID, targetSID, err := d.storeMemory(ctx, c, storeArgs{
		Content: "original", Scope: scope, Category: "gotcha", Source: "user-said",
	})
	if err != nil {
		t.Fatalf("seed store: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete target", d.st.Delete(context.Background(), targetID, store.Authenticated("sub-supersede-selflink")))
	})

	survivorID, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "selflink-key",
		},
		Supersedes: []string{targetSID},
	})
	if err != nil {
		t.Fatalf("supersedeMemory (first): %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), survivorID, store.Authenticated("sub-supersede-selflink")))
	})

	survivorBefore, err := d.getMemory(ctx, c, idArgs{ID: survivorID})
	if err != nil {
		t.Fatalf("get survivor before: %v", err)
	}

	_, _, err = d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: "selflink-key",
		},
		Supersedes: []string{survivorID},
	})
	if err == nil {
		t.Fatal("merge naming its own survivor as a target: want an idempotency conflict, got nil")
	}
	if !errors.Is(err, store.ErrIdempotencyConflict) {
		t.Errorf("err = %v, want wrapping store.ErrIdempotencyConflict", err)
	}

	survivorAfter, err := d.getMemory(ctx, c, idArgs{ID: survivorID})
	if err != nil {
		t.Fatalf("get survivor after: %v", err)
	}
	if survivorAfter.SupersededBy != nil {
		t.Errorf("survivor.SupersededBy = %v, want nil (self-link must not stamp)", survivorAfter.SupersededBy)
	}
	if len(survivorAfter.Supersedes) != len(survivorBefore.Supersedes) {
		t.Errorf("survivor.Supersedes changed: before=%v after=%v", survivorBefore.Supersedes, survivorAfter.Supersedes)
	}
	for _, s := range survivorAfter.Supersedes {
		if s == survivorID {
			t.Errorf("survivor.Supersedes contains its own id %q — a self-referencing cycle", survivorID)
		}
	}
}

// raceWriteStore embeds *spyStore and overrides ONLY Supersede: it performs
// the caller's own write via the embedded spy (so the normal per-target
// gates/back-stamp run), then overwrites the SAME deterministic point id
// with a DIFFERENT short_id before returning — simulating a genuinely
// concurrent DIFFERENT keyed merge (same owner+scope+key, a non-overlapping
// target set, so no shared target lock blocks it — unlike the
// identical-target-set race TestSupersedeMemoryConcurrentIdenticalKeyReturnsSameSurvivor
// covers) landing its own Upsert microseconds later. Backs
// TestSupersedeMemoryKeyedPostWriteReReadPrefersPersisted, which proves the
// keyed-path post-write re-read is load-bearing: without it, this caller
// would return its own locally-minted short_id, discarding what was
// actually persisted.
type raceWriteStore struct {
	*spyStore
	racerShortID string
}

func (r *raceWriteStore) Supersede(ctx context.Context, newMem store.Memory, vec []float32, targets []string, subj store.Subject) error {
	if err := r.spyStore.Supersede(ctx, newMem, vec, targets, subj); err != nil {
		return err
	}
	r.mu.Lock()
	rec := r.records[newMem.ID]
	rec.ShortID = r.racerShortID
	r.records[newMem.ID] = rec
	r.mu.Unlock()
	return nil
}

// TestSupersedeMemoryKeyedPostWriteReReadPrefersPersisted proves the keyed
// post-write short-id re-read is load-bearing: a scripted store overwrites
// the deterministic point id with a different short_id immediately after
// this caller's own write (simulating a concurrent, non-overlapping-target
// keyed merge sharing the same point id), and the caller must return the
// short_id ACTUALLY PERSISTED, not the one it discarded.
func TestSupersedeMemoryKeyedPostWriteReReadPrefersPersisted(t *testing.T) {
	sp := newSpyStore()
	ctx := authedContext(t, "sub-supersede-reread")
	c := callerFor(ctx, t)
	owner := c.Subj.Owner()
	scope := "iso-test:project:supersede-reread"
	const key = "reread-key"

	targetID := "d1000000-0000-0000-0000-000000000001"
	sp.records[targetID] = store.Memory{ID: targetID, Owner: owner, Category: "gotcha", Scope: scope}

	rs := &raceWriteStore{spyStore: sp, racerShortID: "RACERWON01"}
	d := &deps{st: rs, em: fakeEmbedder{}}

	id, sid, err := d.supersedeMemory(ctx, c, supersedeArgs{
		storeArgs: storeArgs{
			Content: "merged content", Scope: scope, Category: "gotcha", Source: "user-said",
			IdempotencyKey: key,
		},
		Supersedes: []string{targetID},
	})
	if err != nil {
		t.Fatalf("supersedeMemory: %v", err)
	}
	wantPointID := idempotencyPointID(owner, scope, key)
	if id != wantPointID {
		t.Fatalf("id = %q, want %q", id, wantPointID)
	}
	if sid != "RACERWON01" {
		t.Errorf("sid = %q, want %q (the keyed post-write re-read must prefer the actually-persisted short_id, not the one this caller discarded)", sid, "RACERWON01")
	}
}

// TestStoreDiscoverySupersedesADiscovery (IN-02) exercises superseding a
// discovery-category target and pins WR-01's SearchDiscovery soft-hide gate
// end to end through the handler. As of discovery-research-notes D9 a
// discovery is superseded through store_discovery with supersedes, and
// supersede_memory rejects it (TestSupersedeMemoryRejectsDiscovery).
func TestStoreDiscoverySupersedesADiscovery(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-supersede-disc")
	c := callerFor(ctx, t)
	scope := "discovery:repo:supersede-disc-test"
	t.Cleanup(func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(context.Background(), scope, store.Anonymous()))
	})

	targetID, targetSID, err := d.storeDiscovery(ctx, c, storeDiscoveryArgs{
		Content: "original discovery", Kind: "fact", Scope: scope,
		Citations: []citationArg{{Kind: "file", Ref: "f.go"}},
	})
	if err != nil {
		t.Fatalf("seed storeDiscovery: %v", err)
	}

	newID, _, err := d.storeDiscovery(ctx, c, storeDiscoveryArgs{
		Content: "corrected discovery", Kind: "fact", Scope: scope,
		Citations:  []citationArg{{Kind: "file", Ref: "f.go"}},
		Supersedes: []string{targetSID},
	})
	if err != nil {
		t.Fatalf("storeDiscovery with supersedes on discovery target: %v", err)
	}
	t.Cleanup(func() {
		cleanupErr(t, "Delete new record", d.st.Delete(context.Background(), newID, store.Authenticated("sub-supersede-disc")))
	})

	// The target still fetchable (get_memory ungated) and back-stamped.
	target, err := d.getMemory(ctx, c, idArgs{ID: targetID})
	if err != nil {
		t.Fatalf("get target: %v", err)
	}
	if target.SupersededBy == nil || *target.SupersededBy != newID {
		t.Errorf("target.SupersededBy = %v, want %q", target.SupersededBy, newID)
	}

	// The superseded discovery must be soft-hidden from search_discovery (WR-01).
	hits, err := d.searchDiscovery(ctx, c, searchDiscoveryArgs{Query: "original discovery", Scope: scope, K: 10})
	if err != nil {
		t.Fatalf("searchDiscovery: %v", err)
	}
	for _, h := range hits {
		if h.ID == targetID {
			t.Errorf("superseded discovery %s still present in search_discovery", targetID)
		}
	}
}

// TestUpdateMemoryPreservesCitations is the phase's non-negotiable D-02
// regression test: citations are written EXCLUSIVELY inside payload(), so
// every whole-payload round trip (Update, Supersede's new-record Upsert)
// preserves them for free, and every targeted SetPayload writer
// (UpdatePayload, Supersede's back-stamp, IncrementAccess) never references
// the citations key and so cannot erase it. Each sub-test names the specific
// write path under test; a failure here means a citations write bypassed
// payload() somewhere, and the fix is to route it back through payload() —
// never to add preservation code to Update, UpdatePayload, Supersede, or
// IncrementAccess (see this task's PLAN.md prohibitions). This task adds NO
// production code: every sub-test failure is a Task 1 defect, not a signal
// to patch the write paths under test.
func TestUpdateMemoryPreservesCitations(t *testing.T) {
	// testDepsWithStore also returns the concrete *store.Store: the
	// access-count sub-test below calls st.IncrementAccess directly, which is
	// not on the deps.st memStore interface (only usageQueue's fill closure
	// holds a concrete *store.Store).
	d, st := testDepsWithStore(t)
	cites := citationFixture()

	t.Run("content-changing update route (re-embeds, re-Upserts)", func(t *testing.T) {
		ctx := authedContext(t, "sub-cite-upd-content")
		c := callerFor(ctx, t)
		scope := "iso-test:project:citations-upd-content"
		defer func() {
			cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-cite-upd-content")))
		}()

		id, _, err := d.storeMemory(ctx, c, storeArgs{
			Content: "v1", Scope: scope, Source: "user-said", Category: "decision", Citations: cites,
		})
		if err != nil {
			t.Fatalf("storeMemory: %v", err)
		}
		if _, err := d.updateMemory(ctx, c, updateArgs{ID: id, Content: strp("v2, content changed")}); err != nil {
			t.Fatalf("updateMemory (content change): %v", err)
		}
		got, err := d.getMemory(ctx, c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		if got.Content != "v2, content changed" {
			t.Fatalf("content did not change: %q", got.Content)
		}
		assertCitationsEqual(t, got.Citations, cites)
	})

	t.Run("shared-only update route (payload-only, never re-embeds)", func(t *testing.T) {
		ctx := authedContext(t, "sub-cite-upd-shared")
		c := callerFor(ctx, t)
		scope := "iso-test:project:citations-upd-shared"
		defer func() {
			cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-cite-upd-shared")))
		}()

		id, _, err := d.storeMemory(ctx, c, storeArgs{
			Content: "v1", Scope: scope, Source: "user-said", Category: "decision", Citations: cites,
		})
		if err != nil {
			t.Fatalf("storeMemory: %v", err)
		}
		shared := true
		// Content and Tags both nil: routes to Store.UpdatePayload, the
		// targeted SetPayload that never re-embeds and never references
		// "citations" (D-02).
		if _, err := d.updateMemory(ctx, c, updateArgs{ID: id, Shared: &shared}); err != nil {
			t.Fatalf("updateMemory (shared-only): %v", err)
		}
		got, err := d.getMemory(ctx, c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		if got.Visibility != "shared" {
			t.Fatalf("visibility did not change: %q", got.Visibility)
		}
		assertCitationsEqual(t, got.Citations, cites)
	})

	t.Run("supersession back-stamp against a citation-carrying target", func(t *testing.T) {
		ctx := authedContext(t, "sub-cite-upd-supersede")
		c := callerFor(ctx, t)
		scope := "iso-test:project:citations-upd-supersede"
		defer func() {
			cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-cite-upd-supersede")))
		}()

		targetID, targetSID, err := d.storeMemory(ctx, c, storeArgs{
			Content: "original, with citations", Scope: scope, Source: "user-said",
			Category: "decision", Citations: cites,
		})
		if err != nil {
			t.Fatalf("seed store: %v", err)
		}
		newID, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
			storeArgs:  storeArgs{Content: "corrected", Scope: scope, Source: "user-said", Category: "decision"},
			Supersedes: []string{targetSID},
		})
		if err != nil {
			t.Fatalf("supersedeMemory: %v", err)
		}
		// The TARGET's citations must survive the single-key superseded_by
		// back-stamp (SetPayload), and the back-stamp itself must have landed —
		// neither write clobbered the other.
		target, err := d.getMemory(ctx, c, idArgs{ID: targetID})
		if err != nil {
			t.Fatalf("getMemory (target): %v", err)
		}
		if target.SupersededBy == nil || *target.SupersededBy != newID {
			t.Errorf("target.SupersededBy = %v, want %q", target.SupersededBy, newID)
		}
		assertCitationsEqual(t, target.Citations, cites)
	})

	t.Run("keyed idempotent replay returns original citations unchanged", func(t *testing.T) {
		ctx := authedContext(t, "sub-cite-upd-replay")
		c := callerFor(ctx, t)
		scope := "iso-test:project:citations-upd-replay"
		defer func() {
			cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-cite-upd-replay")))
		}()

		args := storeArgs{
			Content: "replay me", Scope: scope, Source: "user-said", Category: "decision",
			IdempotencyKey: "cite-replay-key", Citations: cites,
		}
		id1, _, err := d.storeMemory(ctx, c, args)
		if err != nil {
			t.Fatalf("storeMemory (first): %v", err)
		}
		// A genuine replay — SAME key, byte-identical args including citations —
		// returns the original record with its citations untouched.
		id2, _, err := d.storeMemory(ctx, c, args)
		if err != nil {
			t.Fatalf("storeMemory (replay): %v", err)
		}
		if id2 != id1 {
			t.Fatalf("replay returned a different record: %q, want %q", id2, id1)
		}
		got, err := d.getMemory(ctx, c, idArgs{ID: id1})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		assertCitationsEqual(t, got.Citations, cites)

		// SAME key but DIFFERENT citations is a same-key/different-content
		// MISMATCH, not a replay. Citations are client-authored (D-04 put them
		// on the shared storeArgs), so Phase 24's D-07 fingerprint covers them
		// and D-10 requires a reject. Letting this replay would silently discard
		// the caller's corrected citations and return success — the exact silent
		// overwrite D-10 exists to prevent (26-REVIEW CR-01). An earlier planner
		// assumption held that citations sat outside the fingerprint; it was
		// wrong and is superseded here.
		conflict := args
		conflict.Citations = []citationArg{{Kind: "repo", Ref: "github.com/example/other"}}
		if _, _, err := d.storeMemory(ctx, c, conflict); !errors.Is(err, store.ErrIdempotencyConflict) {
			t.Fatalf("changed citations: want errors.Is(err, store.ErrIdempotencyConflict), got %v", err)
		}
		// The original record is left untouched by the rejected call.
		after, err := d.getMemory(ctx, c, idArgs{ID: id1})
		if err != nil {
			t.Fatalf("getMemory (after conflict): %v", err)
		}
		assertCitationsEqual(t, after.Citations, cites)
	})

	t.Run("duplicate citations persist without deduplication, in order", func(t *testing.T) {
		ctx := authedContext(t, "sub-cite-upd-dup")
		c := callerFor(ctx, t)
		scope := "iso-test:project:citations-upd-dup"
		defer func() {
			cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-cite-upd-dup")))
		}()

		dup := []citationArg{
			{Kind: "file", Ref: "f.go", Excerpt: "same"},
			{Kind: "file", Ref: "f.go", Excerpt: "same"},
		}
		id, _, err := d.storeMemory(ctx, c, storeArgs{
			Content: "dup citations", Scope: scope, Source: "user-said", Category: "decision", Citations: dup,
		})
		if err != nil {
			t.Fatalf("storeMemory: %v", err)
		}
		got, err := d.getMemory(ctx, c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		assertCitationsEqual(t, got.Citations, dup)
	})

	t.Run("citations unaffected by the access-count SetPayload bump", func(t *testing.T) {
		ctx := authedContext(t, "sub-cite-upd-access")
		c := callerFor(ctx, t)
		scope := "iso-test:project:citations-upd-access"
		defer func() {
			cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Authenticated("sub-cite-upd-access")))
		}()

		id, _, err := d.storeMemory(ctx, c, storeArgs{
			Content: "accessed repeatedly", Scope: scope, Source: "user-said", Category: "decision", Citations: cites,
		})
		if err != nil {
			t.Fatalf("storeMemory: %v", err)
		}
		// Drive IncrementAccess directly, several times — the exact targeted
		// SetPayload the async usage-signal queue fires on a real get_memory,
		// simulated synchronously here for a deterministic assertion. It
		// writes ONLY access_count/last_accessed_at and never references
		// "citations".
		for range 3 {
			if err := st.IncrementAccess(ctx, id); err != nil {
				t.Fatalf("IncrementAccess: %v", err)
			}
		}
		got, err := d.getMemory(ctx, c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		if got.AccessCount != 3 {
			t.Fatalf("access_count = %d, want 3", got.AccessCount)
		}
		assertCitationsEqual(t, got.Citations, cites)
	})
}

// TestUpdateMemoryTagsHandler pins the full tag-mutation contract: supplying
// tags replaces them, an empty slice clears them, omitting tags (nil) preserves
// the existing set, and the record's id/created_at survive the update (no
// delete-and-recreate). Mirrors TestUpdateMemoryPreservesSharingHandler's
// preserve-on-omit shape.
func TestUpdateMemoryTagsHandler(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:handler-upd-tags"
	id := "e6e6e6e6-0000-0000-0000-000000000001"
	defer func() { cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous())) }()

	// Seed a record with an initial tag, owned by the anonymous caller (sub == "").
	m := store.Memory{ID: id, Content: "v1", Scope: scope, Owner: "", Tags: []string{"old"}, CreatedAt: timeNow()}
	if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	before, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("get seed: %v", err)
	}

	// Supplying tags replaces them; id and created_at are preserved.
	newTags := []string{"alpha", "beta"}
	if _, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: id, Content: strp("v2"), Tags: &newTags}); err != nil {
		t.Fatalf("update with tags: %v", err)
	}
	got, err := d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("get after replace: %v", err)
	}
	if got.Content != "v2" {
		t.Errorf("content not updated: %q", got.Content)
	}
	if !slices.Equal(got.Tags, newTags) {
		t.Errorf("tags not replaced: got %v want %v", got.Tags, newTags)
	}
	if got.ID != id || !got.CreatedAt.Equal(before.CreatedAt) {
		t.Errorf("identity/history not preserved: id=%q created_at=%v want id=%q created_at=%v",
			got.ID, got.CreatedAt, id, before.CreatedAt)
	}

	// Omitting tags (nil) preserves the existing set.
	if _, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: id, Content: strp("v3")}); err != nil {
		t.Fatalf("update without tags: %v", err)
	}
	got, err = d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("get after omit: %v", err)
	}
	if got.Content != "v3" {
		t.Errorf("content not updated on omit: %q", got.Content)
	}
	if !slices.Equal(got.Tags, newTags) {
		t.Errorf("omitting tags did not preserve existing: got %v want %v", got.Tags, newTags)
	}

	// Supplying an empty slice clears all tags — distinct from nil-omit. This
	// guards the boundary: if the store gated on len(*tags)>0 instead of
	// tags!=nil, clear would silently degrade to preserve.
	empty := []string{}
	if _, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: id, Content: strp("v4"), Tags: &empty}); err != nil {
		t.Fatalf("update with empty tags: %v", err)
	}
	got, err = d.st.Get(ctx, id)
	if err != nil {
		t.Fatalf("get after clear: %v", err)
	}
	if len(got.Tags) != 0 {
		t.Errorf("empty slice did not clear tags: got %v", got.Tags)
	}
}

// TestUpdateMemoryEmbedNotCalledForNonOwner verifies that updateMemory does NOT
// invoke the embedder when the caller does not own the record (cost-amplification
// hardening for eu8.4/eu8.2). A non-owner call must return ErrNotFound with zero
// embed calls. The happy path (owner == record owner) must embed exactly once.
// Integration: needs Qdrant.
func TestUpdateMemoryEmbedNotCalledForNonOwner(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:upd-embed-gate"

	// Record stamped to "sub-owner"; anonymous caller (sub=="") is a non-owner.
	stampedID := "a7a7a7a7-0000-0000-0000-000000000001"
	stamped := store.Memory{
		ID: stampedID, Content: "original", Scope: scope,
		Owner: "sub-owner", Category: "convention",
		Source: "agent-inferred", CreatedAt: timeNow(),
	}
	if err := d.st.Upsert(ctx, stamped, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed stamped record: %v", err)
	}
	defer func() {
		cleanupErr(t, "Delete "+stampedID, d.st.Delete(ctx, stampedID, store.Authenticated("sub-owner")))
	}()

	// Swap in a counting embedder.
	counter := &countingEmbedder{}
	d.em = counter

	// Non-owner call (anonymous ctx → sub=="" ≠ "sub-owner") must fail without embedding.
	_, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: stampedID, Content: strp("hijack")})
	if err == nil {
		t.Fatal("non-owner updateMemory: expected error, got nil")
	}
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("non-owner updateMemory: want ErrNotFound, got %v", err)
	}
	if counter.calls != 0 {
		t.Errorf("non-owner updateMemory: embed must not be called; got %d call(s)", counter.calls)
	}

	// Happy path: ownerless record (owner=="") is in the anonymous bucket and must
	// succeed with exactly one embed call.
	ownerlessID := "a7a7a7a7-0000-0000-0000-000000000002"
	ownerless := store.Memory{
		ID: ownerlessID, Content: "v1", Scope: scope,
		Owner: "", Category: "convention",
		Source: "agent-inferred", CreatedAt: timeNow(),
	}
	if err := d.st.Upsert(ctx, ownerless, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed ownerless record: %v", err)
	}
	defer func() { cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(ctx, scope, store.Anonymous())) }()

	counter.calls = 0
	if _, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: ownerlessID, Content: strp("v2")}); err != nil {
		t.Fatalf("ownerless updateMemory: unexpected error: %v", err)
	}
	if counter.calls != 1 {
		t.Errorf("ownerless updateMemory: expected exactly 1 embed call, got %d", counter.calls)
	}
}

// TestAuthedCrossActorSharedReadHandlers verifies the authenticated read grant
// at the handler boundary: caller B (a distinct verified sub) CAN read caller
// A's shared record through searchMemory/listMemory, but NOT A's private record.
// This regression-guards the ownerOrSharedCondition tightening from PR #54.
// Integration: needs Qdrant.
func TestAuthedCrossActorSharedReadHandlers(t *testing.T) {
	d := testDeps(t)
	ctx := context.Background()
	scope := "iso-test:project:authed-xactor"

	sharedID := "b0000000-0000-0000-0000-000000000001"
	privateID := "b0000000-0000-0000-0000-000000000002"

	// Seed caller A's shared + private records.
	shared := store.Memory{
		ID: sharedID, Content: "shared content", Scope: scope,
		Owner: "actor-A", Visibility: "shared", Category: "convention",
		Source: "agent-inferred", CreatedAt: timeNow(),
	}
	if err := d.st.Upsert(ctx, shared, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed shared: %v", err)
	}
	priv := store.Memory{
		ID: privateID, Content: "private content", Scope: scope,
		Owner: "actor-A", Visibility: "private", Category: "convention",
		Source: "agent-inferred", CreatedAt: timeNow(),
	}
	if err := d.st.Upsert(ctx, priv, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed private: %v", err)
	}
	defer func() {
		cleanupErr(t, "Delete "+sharedID, d.st.Delete(ctx, sharedID, store.Authenticated("actor-A")))
		cleanupErr(t, "Delete "+privateID, d.st.Delete(ctx, privateID, store.Authenticated("actor-A")))
	}()

	// Caller B: a distinct authenticated subject.
	bctx := authedContext(t, "actor-B")
	bCaller := callerFor(bctx, t)

	// searchMemory: B sees A's shared, not A's private.
	hits, err := hitsOf(d.searchMemory(bctx, bCaller, coreSearchRequest{Query: "content", Scope: scope, K: 10}))
	if err != nil {
		t.Fatalf("searchMemory: %v", err)
	}
	assertVisibility(t, "searchMemory", hits, sharedID, privateID)

	// listMemory: same guarantee through the no-query handler path.
	mems, err := d.listMemory(bctx, bCaller, coreListRequest{Scope: scope, Limit: 10})
	if err != nil {
		t.Fatalf("listMemory: %v", err)
	}
	assertVisibility(t, "listMemory", mems.Memories, sharedID, privateID)
}

// assertVisibility checks that wantID appears in got and denyID does not.
func assertVisibility(t *testing.T, where string, got []store.Memory, wantID, denyID string) {
	t.Helper()
	var sawWant, sawDeny bool
	for _, m := range got {
		switch m.ID {
		case wantID:
			sawWant = true
		case denyID:
			sawDeny = true
		}
	}
	if !sawWant {
		t.Errorf("%s: shared record not visible to authenticated cross-actor caller", where)
	}
	if sawDeny {
		t.Errorf("%s: private record of another actor must NOT be visible", where)
	}
}

// timeNow is a tiny indirection so the test reads cleanly; store records require
// a CreatedAt.
func timeNow() time.Time { return time.Now().UTC().Truncate(time.Second) }

func TestRegisterReturnsErrorOnStoreInitFailure(t *testing.T) {
	// Point Qdrant at an address that fails fast so StoreFromEnv errors and
	// Register surfaces it instead of calling log.Fatal.
	t.Setenv("ENGRAM_QDRANT_ADDR", "bad-host:1") // SplitHostPort ok, dial later fails
	t.Setenv("ENGRAM_EMBED_DIM", "not-a-number") // forces StoreFromEnv error pre-dial
	s := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "test"}, nil)
	tm := telemetry.NewToolMetrics(otel.Meter("test"))
	if _, _, err := Register(context.Background(), s, http.NewServeMux(), tm, nil, nil, nil, nil, nil); err == nil {
		t.Fatal("Register must return an error when store init fails, not exit")
	}
}

// TestSubjectFromContextNoToken pins the auth-disabled half of the contract: no
// token in context yields (Anonymous, nil), NOT an error — otherwise a no-issuer
// deployment would reject every request. The fail-closed path (a validated token
// lacking a non-empty sub → error) cannot be unit-tested here: the go-sdk stores
// TokenInfo under an unexported context key, so there is no way to inject a
// subject-less validated token. authedContext always supplies a non-empty sub,
// so it covers only the Authenticated arm — the fail-closed branch has no direct
// test, but a discarded extraction error still denies at the store default arm.
func TestSubjectFromContextNoToken(t *testing.T) {
	subj, err := subjectFromContext(context.Background())
	if err != nil {
		t.Fatalf("no token: unexpected error %v", err)
	}
	if subj == nil || subj.Owner() != "" {
		t.Errorf("no token: want non-nil Anonymous (Owner==\"\"), got %#v", subj)
	}
}

func TestListScheduledTool(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "sub-A")
	// A far-future scheduled memory is hidden from normal recall but shows in list_scheduled.
	id, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), scheduleArgs{storeArgs: storeArgs{Content: "future",
		Scope: "ls:project:x", Source: "user-said", Category: "decision"},
		NotBefore: "2099-01-01T00:00:00Z"})
	if err != nil {
		t.Fatalf("schedule: %v", err)
	}
	t.Cleanup(func() { _ = d.st.Delete(context.Background(), id, store.Authenticated("sub-A")) })

	res, err := d.listScheduled(ctx, callerFor(ctx, t), listScheduledArgs{Scope: "ls:project:x"}) // default state=scheduled
	if err != nil {
		t.Fatalf("list_scheduled: %v", err)
	}
	found := false
	for _, m := range res.Memories {
		if m.ID == id {
			found = true
		}
	}
	if !found {
		t.Error("list_scheduled (default scheduled) did not return the future memory")
	}
}

func TestStoreAndEmbedderFromEnvNoEnsureValidatesConfig(t *testing.T) {
	// A malformed (non-empty) data-plane value reaches Config.Validate via
	// StoreAndEmbedderFromEnvNoEnsure's loadAndValidate. Validation runs BEFORE any
	// Qdrant client construction, so this returns fast and needs no live Qdrant.
	t.Setenv("ENGRAM_OPENAI_BASE_URL", "ftp://nope")
	_, _, _, _, _, err := StoreAndEmbedderFromEnvNoEnsure()
	if err == nil {
		t.Fatal("StoreAndEmbedderFromEnvNoEnsure with bad ENGRAM_OPENAI_BASE_URL = nil, want validation error")
	}
	if !strings.Contains(err.Error(), "invalid configuration") ||
		!strings.Contains(err.Error(), "ENGRAM_OPENAI_BASE_URL") {
		t.Errorf("error %q, want aggregated validation error naming ENGRAM_OPENAI_BASE_URL", err)
	}
}

// TestBuildDepsFromEnvLoadsConfigOnce pins the bead-635 invariant: wiring the
// store + embedder at startup must parse the env config exactly once, not once
// per dependency. The configLoad seam counts loads across the whole build.
func TestBuildDepsFromEnvLoadsConfigOnce(t *testing.T) {
	addr := storetest.Addr()
	if addr == "" {
		storetest.SkipOrFailNoQdrant(t)
	}
	// buildDepsFromEnv reads the data-plane config from the process env; point it
	// at the test Qdrant with a dedicated collection so EnsureCollection succeeds.
	// Also isolate from ambient ENGRAM_SUMMARY_* in the dev/CI shell (IN-02):
	// empty values preserve the registry default (the documented empty-env
	// invariant), so an ambient summary-on-write env can never start a real
	// summary queue this test never shuts down — that would leak 2 worker
	// goroutines for the test binary's lifetime.
	t.Setenv("ENGRAM_QDRANT_ADDR", addr)
	t.Setenv("ENGRAM_QDRANT_COLLECTION", testCollection("mem_load_once_test"))
	t.Setenv("ENGRAM_EMBED_DIM", "3")
	t.Setenv("ENGRAM_SUMMARY_MODEL", "")
	t.Setenv("ENGRAM_SUMMARY_ON_WRITE", "")
	// Isolate from any ambient ENGRAM_DECISIONS_PROVIDER in the dev/CI shell
	// (same IN-02 rationale as the summary isolation above): an empty
	// provider is the documented off default, and this test asserts
	// d.decider is nil on that path.
	t.Setenv("ENGRAM_DECISIONS_PROVIDER", "")
	// Same isolation for the search-path ranker (plan 04-03): an empty
	// ranker is the documented off default, and this test asserts
	// d.rankHook is nil on that path.
	t.Setenv("ENGRAM_SEARCH_RANKER", "")
	t.Setenv("ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL", "36h")
	t.Setenv("ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES", "4096")

	loads := 0
	orig := configLoad
	configLoad = func(flags *flag.FlagSet) (*config.Config, error) {
		loads++
		return orig(flags)
	}
	t.Cleanup(func() { configLoad = orig })

	d, err := buildDepsFromEnv(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("buildDepsFromEnv: %v", err)
	}

	if loads != 1 {
		t.Errorf("buildDepsFromEnv loaded config %d times, want exactly 1", loads)
	}

	// Review round-2 MEDIUM: prove the PRODUCTION builder actually computes a
	// non-empty identity — Task 4's sentinel tests set d.embedderIdentity
	// directly, which proves handlers PERSIST a provided identity but not
	// that buildDepsFromEnv COMPUTES one. A missed builder assignment would
	// ship an empty identity while every sentinel test stays green.
	if d.embedderIdentity == "" {
		t.Error("buildDepsFromEnv did not compute a non-empty embedderIdentity")
	}
	if !strings.HasPrefix(d.embedderIdentity, "v1:") {
		t.Errorf("buildDepsFromEnv embedderIdentity = %q, want v1: prefix", d.embedderIdentity)
	}
	if d.decider != nil {
		t.Error("buildDepsFromEnv with ENGRAM_DECISIONS_PROVIDER unset built a non-nil d.decider, want nil (DEC-01)")
	}
	if d.rankHook != nil {
		t.Error("buildDepsFromEnv with ENGRAM_SEARCH_RANKER unset built a non-nil d.rankHook, want nil (D-01)")
	}
	if d.discoveryNegativeMaxTTL != 36*time.Hour || d.discoveryNoteMaxContentBytes != 4096 {
		t.Errorf("discovery settings = %v, %d bytes, want the env values 36h and 4096",
			d.discoveryNegativeMaxTTL, d.discoveryNoteMaxContentBytes)
	}
}

// TestBuildDepsFromEnvRejectsUnknownProvider is hermetic (no Qdrant needed):
// an unknown ENGRAM_DECISIONS_PROVIDER fails buildDepsFromEnv through
// deciderFromConfig before any store dial, mirroring
// TestStoreAndEmbedderFromEnvNoEnsureValidatesConfig's fast-validation-error
// shape.
func TestBuildDepsFromEnvRejectsUnknownProvider(t *testing.T) {
	t.Setenv("ENGRAM_DECISIONS_PROVIDER", "bogus")

	_, err := buildDepsFromEnv(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("buildDepsFromEnv with ENGRAM_DECISIONS_PROVIDER=bogus = nil error, want an error naming ENGRAM_DECISIONS_PROVIDER")
	}
	if !strings.Contains(err.Error(), "ENGRAM_DECISIONS_PROVIDER") {
		t.Errorf("error %q, want it to name ENGRAM_DECISIONS_PROVIDER", err)
	}
}

// TestBuildDepsFromEnvConstructsDecider proves startup builds a non-nil
// d.decider when a provider is configured, and that constructing it makes no
// outbound call (no startup probe or health request, D-01).
func TestBuildDepsFromEnvConstructsDecider(t *testing.T) {
	addr := storetest.Addr()
	if addr == "" {
		storetest.SkipOrFailNoQdrant(t)
	}

	var count int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&count, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	t.Setenv("ENGRAM_QDRANT_ADDR", addr)
	t.Setenv("ENGRAM_QDRANT_COLLECTION", testCollection("mem_constructs_decider_test"))
	t.Setenv("ENGRAM_EMBED_DIM", "3")
	t.Setenv("ENGRAM_SUMMARY_MODEL", "")
	t.Setenv("ENGRAM_SUMMARY_ON_WRITE", "")
	t.Setenv("ENGRAM_DECISIONS_PROVIDER", "jev")
	t.Setenv("ENGRAM_DECISIONS_BASE_URL", srv.URL+"/api")
	t.Setenv("ENGRAM_DECISIONS_API_KEY", "k")

	d, err := buildDepsFromEnv(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("buildDepsFromEnv: %v", err)
	}
	if d.decider == nil {
		t.Fatal("buildDepsFromEnv with ENGRAM_DECISIONS_PROVIDER=jev built a nil d.decider, want non-nil")
	}
	if got := atomic.LoadInt64(&count); got != 0 {
		t.Errorf("decisions server received %d requests during startup, want 0 (no startup probe)", got)
	}
}

// TestBuildDepsFromEnvRankerDefaultIsInert proves T-04-01's core guarantee:
// with ENGRAM_DECISIONS_PROVIDER=jev set (as consolidate would configure it)
// but ENGRAM_SEARCH_RANKER left at its documented off default, buildDepsFromEnv
// builds a non-nil d.decider but a nil d.rankHook, logs no "search reranking
// enabled" line, and a search over seeded records makes ZERO requests to the
// Decisions server and returns no relevance — a provider configured for
// consolidate must never silently start reranking search results.
func TestBuildDepsFromEnvRankerDefaultIsInert(t *testing.T) {
	addr := storetest.Addr()
	if addr == "" {
		storetest.SkipOrFailNoQdrant(t)
	}

	var count int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&count, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	var logBuf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logBuf, nil)))
	t.Cleanup(func() { slog.SetDefault(prevLogger) })

	t.Setenv("ENGRAM_QDRANT_ADDR", addr)
	t.Setenv("ENGRAM_QDRANT_COLLECTION", testCollection("mem_ranker_default_inert_test"))
	t.Setenv("ENGRAM_EMBED_DIM", "3")
	t.Setenv("ENGRAM_SUMMARY_MODEL", "")
	t.Setenv("ENGRAM_SUMMARY_ON_WRITE", "")
	t.Setenv("ENGRAM_DECISIONS_PROVIDER", "jev")
	t.Setenv("ENGRAM_DECISIONS_BASE_URL", srv.URL+"/api")
	t.Setenv("ENGRAM_DECISIONS_API_KEY", "k")
	t.Setenv("ENGRAM_SEARCH_RANKER", "")

	d, err := buildDepsFromEnv(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("buildDepsFromEnv: %v", err)
	}
	if d.decider == nil {
		t.Fatal("d.decider = nil, want non-nil (ENGRAM_DECISIONS_PROVIDER=jev)")
	}
	if d.rankHook != nil {
		t.Fatal("d.rankHook = non-nil, want nil (ENGRAM_SEARCH_RANKER unset)")
	}
	if strings.Contains(logBuf.String(), "search reranking enabled") {
		t.Errorf("startup log contains %q, want no such line (ranker not configured)", "search reranking enabled")
	}

	// The embedder is real (built from ENGRAM_OPENAI_BASE_URL by
	// buildDepsFromEnv); swap in the fake for the search call below so this
	// test needs no live embeddings endpoint — buildDepsFromEnv's own wiring
	// (rankHook/decider/single config load) is what this test proves, not
	// the embedder.
	d.em = fakeEmbedder{}

	ctx := context.Background()
	scope := "ranker-default-inert:project:test"
	subj := store.Authenticated("actor-ranker-default-inert")
	m := store.Memory{ID: "e5555555-0000-0000-0000-000000000001", Content: "default ranker stays inert", Scope: scope, Owner: "actor-ranker-default-inert", CreatedAt: timeNow()}
	if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Cleanup(func() { cleanupErr(t, "Delete "+m.ID, d.st.Delete(ctx, m.ID, subj)) })

	hits, err := hitsOf(d.searchMemory(ctx, caller{Subj: subj}, coreSearchRequest{Scope: scope, Query: "default ranker stays inert", K: 5}))
	if err != nil {
		t.Fatalf("searchMemory: %v", err)
	}
	if len(hits) == 0 {
		t.Fatal("searchMemory returned no hits")
	}
	for _, h := range hits {
		if h.Relevance != nil {
			t.Errorf("hit %s carries Relevance %v with the ranker unset, want nil", h.ID, *h.Relevance)
		}
	}
	if got := atomic.LoadInt64(&count); got != 0 {
		t.Errorf("Decisions server received %d requests during search, want 0", got)
	}
}

// TestBuildDepsFromEnvUnderstandingDefaultFollowsProvider proves D-01's
// three resolutions end to end through buildDepsFromEnv, and D-15's startup
// disclosure line for the default and explicit paths (and its absence when
// off or when no provider is configured) — Qdrant-backed like
// TestBuildDepsFromEnvRankerDefaultIsInert.
func TestBuildDepsFromEnvUnderstandingDefaultFollowsProvider(t *testing.T) {
	addr := storetest.Addr()
	if addr == "" {
		storetest.SkipOrFailNoQdrant(t)
	}

	var count int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&count, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	srvHost := func() string {
		u, err := url.Parse(srv.URL)
		if err != nil {
			t.Fatalf("url.Parse(%q): %v", srv.URL, err)
		}
		return u.Host
	}()

	t.Setenv("ENGRAM_QDRANT_ADDR", addr)
	t.Setenv("ENGRAM_QDRANT_COLLECTION", testCollection("mem_understanding_default_test"))
	t.Setenv("ENGRAM_EMBED_DIM", "3")
	t.Setenv("ENGRAM_SUMMARY_MODEL", "")
	t.Setenv("ENGRAM_SUMMARY_ON_WRITE", "")
	t.Setenv("ENGRAM_DECISIONS_PROVIDER", "jev")
	t.Setenv("ENGRAM_DECISIONS_BASE_URL", srv.URL+"/api")
	t.Setenv("ENGRAM_DECISIONS_API_KEY", "k")

	captureLog := func(t *testing.T) *bytes.Buffer {
		var buf bytes.Buffer
		prev := slog.Default()
		slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
		t.Cleanup(func() { slog.SetDefault(prev) })
		return &buf
	}

	understandingWarnRecords := func(t *testing.T, buf *bytes.Buffer) []map[string]any {
		var recs []map[string]any
		for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
			if line == "" {
				continue
			}
			var rec map[string]any
			if err := json.Unmarshal([]byte(line), &rec); err != nil {
				t.Fatalf("unmarshal log line %q: %v", line, err)
			}
			if msg, _ := rec["msg"].(string); strings.HasPrefix(msg, "search understanding enabled: console query text is sent to ") {
				recs = append(recs, rec)
			}
		}
		return recs
	}

	t.Run("default", func(t *testing.T) {
		t.Setenv("ENGRAM_SEARCH_UNDERSTANDING", "")
		buf := captureLog(t)

		d, err := buildDepsFromEnv(context.Background(), nil, nil)
		if err != nil {
			t.Fatalf("buildDepsFromEnv: %v", err)
		}
		if d.understandDec == nil {
			t.Fatal("d.understandDec = nil, want non-nil (default follows ENGRAM_DECISIONS_PROVIDER=jev)")
		}
		recs := understandingWarnRecords(t, buf)
		if len(recs) != 1 {
			t.Fatalf("got %d 'search understanding enabled' records, want exactly 1: %v", len(recs), recs)
		}
		rec := recs[0]
		if msg, _ := rec["msg"].(string); !strings.HasSuffix(msg, srvHost) {
			t.Errorf("msg = %q, want suffix %q", msg, srvHost)
		}
		if rec["source"] != "default" {
			t.Errorf("source = %v, want default", rec["source"])
		}
		if rec["disable_with"] != "ENGRAM_SEARCH_UNDERSTANDING=off" {
			t.Errorf("disable_with = %v, want ENGRAM_SEARCH_UNDERSTANDING=off", rec["disable_with"])
		}
		if got := atomic.LoadInt64(&count); got != 0 {
			t.Errorf("decisions server received %d requests during startup, want 0", got)
		}
	})

	t.Run("explicit", func(t *testing.T) {
		t.Setenv("ENGRAM_SEARCH_UNDERSTANDING", "jev")
		buf := captureLog(t)

		d, err := buildDepsFromEnv(context.Background(), nil, nil)
		if err != nil {
			t.Fatalf("buildDepsFromEnv: %v", err)
		}
		if d.understandDec == nil {
			t.Fatal("d.understandDec = nil, want non-nil (ENGRAM_SEARCH_UNDERSTANDING=jev)")
		}
		recs := understandingWarnRecords(t, buf)
		if len(recs) != 1 {
			t.Fatalf("got %d 'search understanding enabled' records, want exactly 1: %v", len(recs), recs)
		}
		if recs[0]["source"] != "explicit" {
			t.Errorf("source = %v, want explicit", recs[0]["source"])
		}
		if got := atomic.LoadInt64(&count); got != 0 {
			t.Errorf("decisions server received %d requests during startup, want 0", got)
		}
	})

	t.Run("off", func(t *testing.T) {
		t.Setenv("ENGRAM_SEARCH_UNDERSTANDING", "off")
		buf := captureLog(t)

		d, err := buildDepsFromEnv(context.Background(), nil, nil)
		if err != nil {
			t.Fatalf("buildDepsFromEnv: %v", err)
		}
		if d.understandDec != nil {
			t.Error("d.understandDec = non-nil, want nil (ENGRAM_SEARCH_UNDERSTANDING=off)")
		}
		if d.decider == nil {
			t.Error("d.decider = nil, want non-nil (consolidate client is unaffected by understanding being off)")
		}
		if strings.Contains(buf.String(), "search understanding enabled") {
			t.Errorf("startup log contains the understanding disclosure with understanding off: %s", buf.String())
		}

		res, err := d.understandQuery(context.Background(), caller{}, understandArgs{Query: "two words"})
		if err != nil {
			t.Fatalf("understandQuery: %v", err)
		}
		if res.Enabled {
			t.Error("understandQuery Enabled = true, want false (understanding off)")
		}
		if got := atomic.LoadInt64(&count); got != 0 {
			t.Errorf("decisions server received %d requests, want 0", got)
		}
	})

	t.Run("audit while off", func(t *testing.T) {
		t.Setenv("ENGRAM_SEARCH_UNDERSTANDING", "off")
		t.Setenv("ENGRAM_SEARCH_UNDERSTANDING_AUDIT", "true")
		buf := captureLog(t)

		d, err := buildDepsFromEnv(context.Background(), nil, nil)
		if err != nil {
			t.Fatalf("buildDepsFromEnv: %v", err)
		}
		if d.understandDec != nil {
			t.Error("d.understandDec = non-nil, want nil (ENGRAM_SEARCH_UNDERSTANDING=off)")
		}
		if !strings.Contains(buf.String(), "nothing is suggested, so nothing is audited") {
			t.Errorf("startup log = %s, want the audit-does-nothing disclosure", buf.String())
		}
	})

	t.Run("audit on", func(t *testing.T) {
		t.Setenv("ENGRAM_SEARCH_UNDERSTANDING", "")
		t.Setenv("ENGRAM_SEARCH_UNDERSTANDING_AUDIT", "true")
		buf := captureLog(t)

		d, err := buildDepsFromEnv(context.Background(), nil, nil)
		if err != nil {
			t.Fatalf("buildDepsFromEnv: %v", err)
		}
		if d.understandDec == nil {
			t.Fatal("d.understandDec = nil, want non-nil (default follows ENGRAM_DECISIONS_PROVIDER=jev)")
		}
		if !strings.Contains(buf.String(), "search understanding audit capture enabled") {
			t.Errorf("startup log = %s, want the audit-capture-enabled disclosure", buf.String())
		}
	})

	t.Run("no provider", func(t *testing.T) {
		t.Setenv("ENGRAM_DECISIONS_PROVIDER", "")
		t.Setenv("ENGRAM_SEARCH_UNDERSTANDING", "")
		buf := captureLog(t)

		d, err := buildDepsFromEnv(context.Background(), nil, nil)
		if err != nil {
			t.Fatalf("buildDepsFromEnv: %v", err)
		}
		if d.understandDec != nil {
			t.Error("d.understandDec = non-nil, want nil (no decisions provider configured)")
		}
		if strings.Contains(buf.String(), "search understanding enabled") {
			t.Errorf("startup log contains the understanding disclosure with no provider: %s", buf.String())
		}
	})
}

// TestBuildDepsFromEnvRankerJev proves buildDepsFromEnv builds a non-nil
// d.rankHook when ENGRAM_SEARCH_RANKER=jev is set alongside a provider, and
// that constructing it makes no outbound call (no startup probe, mirroring
// TestBuildDepsFromEnvConstructsDecider's decider assertion).
func TestBuildDepsFromEnvRankerJev(t *testing.T) {
	addr := storetest.Addr()
	if addr == "" {
		storetest.SkipOrFailNoQdrant(t)
	}

	var count int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&count, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	t.Setenv("ENGRAM_QDRANT_ADDR", addr)
	t.Setenv("ENGRAM_QDRANT_COLLECTION", testCollection("mem_ranker_jev_test"))
	t.Setenv("ENGRAM_EMBED_DIM", "3")
	t.Setenv("ENGRAM_SUMMARY_MODEL", "")
	t.Setenv("ENGRAM_SUMMARY_ON_WRITE", "")
	t.Setenv("ENGRAM_DECISIONS_PROVIDER", "jev")
	t.Setenv("ENGRAM_DECISIONS_BASE_URL", srv.URL+"/api")
	t.Setenv("ENGRAM_DECISIONS_API_KEY", "k")
	t.Setenv("ENGRAM_SEARCH_RANKER", "jev")
	t.Setenv("ENGRAM_SEARCH_RERANK_TIMEOUT", "2s")

	d, err := buildDepsFromEnv(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("buildDepsFromEnv: %v", err)
	}
	if d.rankHook == nil {
		t.Fatal("d.rankHook = nil, want non-nil (ENGRAM_SEARCH_RANKER=jev)")
	}
	if got := atomic.LoadInt64(&count); got != 0 {
		t.Errorf("Decisions server received %d requests during startup, want 0 (no startup probe)", got)
	}
}

// TestBuildDepsFromEnvRejectsJevRankerWithoutProvider is hermetic (no Qdrant
// needed): ENGRAM_SEARCH_RANKER=jev with ENGRAM_DECISIONS_PROVIDER unset
// fails buildDepsFromEnv through loadAndValidate (Config.Validate) before any
// store dial, naming ENGRAM_SEARCH_RANKER — mirrors
// TestBuildDepsFromEnvRejectsUnknownProvider's fast-validation-error shape.
func TestBuildDepsFromEnvRejectsJevRankerWithoutProvider(t *testing.T) {
	t.Setenv("ENGRAM_DECISIONS_PROVIDER", "")
	t.Setenv("ENGRAM_SEARCH_RANKER", "jev")

	_, err := buildDepsFromEnv(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("buildDepsFromEnv with ENGRAM_SEARCH_RANKER=jev and no provider = nil error, want an error naming ENGRAM_SEARCH_RANKER")
	}
	if !strings.Contains(err.Error(), "ENGRAM_SEARCH_RANKER") {
		t.Errorf("error %q, want it to name ENGRAM_SEARCH_RANKER", err)
	}
}

// TestSearchRerankNoRetryAndTimeout proves D-09's search-path guarantees
// through the real configured wiring (searchRankHook(cfg), never a hand-built
// relevance.Hook): a provider failure costs exactly one request (no retry),
// and a stalled provider is bounded by ENGRAM_SEARCH_RERANK_TIMEOUT — in
// both cases the Connect search still succeeds, in the same order as a nil
// hook, with no relevance attached (D-03's fallback, RANK-03).
func TestSearchRerankNoRetryAndTimeout(t *testing.T) {
	d := testDeps(t)
	api := &engramAPI{d: d}
	scope := "search-rerank-no-retry:project:test"
	ctx := context.Background()
	now := timeNow()
	subj := store.Authenticated("actor-no-retry-timeout")

	recA := store.Memory{
		ID: "e6666666-0000-0000-0000-000000000001", Content: "alpha bravo charlie delta echo",
		Scope: scope, Owner: "actor-no-retry-timeout", CreatedAt: now,
	}
	recB := store.Memory{
		ID: "e6666666-0000-0000-0000-000000000002", Content: "foxtrot golf hotel india juliet",
		Scope: scope, Owner: "actor-no-retry-timeout", CreatedAt: now,
	}
	records := []store.Memory{recA, recB}
	for _, m := range records {
		if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed %s: %v", m.ID, err)
		}
	}
	t.Cleanup(func() {
		for _, m := range records {
			cleanupErr(t, "Delete "+m.ID, d.st.Delete(ctx, m.ID, subj))
		}
	})

	actx := withConnectTokenInfo(ctx, &mcpauth.TokenInfo{Extra: map[string]any{"owner_claim": "actor-no-retry-timeout"}})
	protoIDs := func(ms []*engramv1.Memory) []string {
		ids := make([]string, len(ms))
		for i, m := range ms {
			ids[i] = m.Id
		}
		return ids
	}
	const query = "alpha bravo charlie delta echo"

	t.Run("503_single_attempt", func(t *testing.T) {
		var reqCount atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			reqCount.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		cfg := &config.Config{}
		cfg.Decisions.Provider = "jev"
		cfg.Decisions.BaseURL = srv.URL
		cfg.Decisions.APIKey = "k"
		cfg.Search.Ranker = "jev"
		cfg.Search.RerankTimeout = "2s"
		hook, err := searchRankHook(cfg)
		if err != nil {
			t.Fatalf("searchRankHook: %v", err)
		}
		d.rankHook = hook
		t.Cleanup(func() { d.rankHook = nil })

		withHook, err := api.SearchMemories(actx, connect.NewRequest(&engramv1.SearchMemoriesRequest{Query: query, Scope: scope, K: 5}))
		if err != nil {
			t.Fatalf("Connect SearchMemories (503 hook): %v", err)
		}

		d.rankHook = nil
		withoutHook, err := api.SearchMemories(actx, connect.NewRequest(&engramv1.SearchMemoriesRequest{Query: query, Scope: scope, K: 5}))
		if err != nil {
			t.Fatalf("Connect SearchMemories (nil hook): %v", err)
		}

		gotIDs := protoIDs(withHook.Msg.Memories)
		wantIDs := protoIDs(withoutHook.Msg.Memories)
		if !slices.Equal(gotIDs, wantIDs) {
			t.Fatalf("fallback order = %v, want nil-hook lexical order %v", gotIDs, wantIDs)
		}
		for _, m := range withHook.Msg.Memories {
			if m.Relevance != nil {
				t.Errorf("memory %s carries Relevance %v after a 503, want nil", m.Id, m.GetRelevance())
			}
		}
		if got := reqCount.Load(); got != 1 {
			t.Errorf("Decisions request count = %d, want exactly 1 (no retry)", got)
		}
	})

	t.Run("stall_bounded_by_timeout", func(t *testing.T) {
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			select {
			case <-release:
			case <-time.After(2 * time.Second):
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer func() {
			close(release)
			srv.Close()
		}()

		cfg := &config.Config{}
		cfg.Decisions.Provider = "jev"
		cfg.Decisions.BaseURL = srv.URL
		cfg.Decisions.APIKey = "k"
		cfg.Search.Ranker = "jev"
		cfg.Search.RerankTimeout = "150ms"
		hook, err := searchRankHook(cfg)
		if err != nil {
			t.Fatalf("searchRankHook: %v", err)
		}
		d.rankHook = hook
		t.Cleanup(func() { d.rankHook = nil })

		start := time.Now()
		withHook, err := api.SearchMemories(actx, connect.NewRequest(&engramv1.SearchMemoriesRequest{Query: query, Scope: scope, K: 5}))
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("Connect SearchMemories (stalled hook): %v", err)
		}
		if elapsed >= 1*time.Second {
			t.Errorf("elapsed = %v, want under 1s (ENGRAM_SEARCH_RERANK_TIMEOUT=150ms not applied)", elapsed)
		}

		d.rankHook = nil
		withoutHook, err := api.SearchMemories(actx, connect.NewRequest(&engramv1.SearchMemoriesRequest{Query: query, Scope: scope, K: 5}))
		if err != nil {
			t.Fatalf("Connect SearchMemories (nil hook): %v", err)
		}

		gotIDs := protoIDs(withHook.Msg.Memories)
		wantIDs := protoIDs(withoutHook.Msg.Memories)
		if !slices.Equal(gotIDs, wantIDs) {
			t.Fatalf("fallback order = %v, want nil-hook lexical order %v", gotIDs, wantIDs)
		}
		for _, m := range withHook.Msg.Memories {
			if m.Relevance != nil {
				t.Errorf("memory %s carries Relevance %v after a stall, want nil", m.Id, m.GetRelevance())
			}
		}
	})
}

// TestStoreAndEmbedderFromEnvNoEnsureLoadsConfigOnce pins the engram-mbnw
// single-load invariant: the reindex build path must parse the env config
// exactly once, not once per dependency (previously StoreFromEnvNoEnsure +
// EmbedderFromEnv each loaded). No live Qdrant is needed: storeFromConfig only
// constructs the client. store.NewQdrantClient (which wraps qdrant.NewClient)
// does fire a one-shot version HealthCheck at construction, but against the
// refused loopback port it fast-fails and is ignored, so the build still
// completes in milliseconds.
func TestStoreAndEmbedderFromEnvNoEnsureLoadsConfigOnce(t *testing.T) {
	t.Setenv("ENGRAM_QDRANT_ADDR", "localhost:6334")
	t.Setenv("ENGRAM_EMBED_DIM", "3")

	loads := 0
	var loaded *config.Config
	orig := configLoad
	configLoad = func(flags *flag.FlagSet) (*config.Config, error) {
		loads++
		cfg, err := orig(flags)
		if err == nil {
			loaded = cfg
		}
		return cfg, err
	}
	t.Cleanup(func() { configLoad = orig })

	st, dim, em, identity, cfg, err := StoreAndEmbedderFromEnvNoEnsure()
	if err != nil {
		t.Fatalf("StoreAndEmbedderFromEnvNoEnsure: %v", err)
	}
	if st == nil || em == nil || dim != 3 {
		t.Fatalf("got store=%v dim=%d embedder=%v, want non-nil store/embedder and dim 3", st, dim, em)
	}

	if loads != 1 {
		t.Errorf("StoreAndEmbedderFromEnvNoEnsure loaded config %d times, want exactly 1", loads)
	}

	// D-14 (#354): the returned config must be the EXACT pointer the counting
	// wrapper recorded — the store and embedder are built from this SAME
	// config, never a second, independent load.
	if cfg != loaded {
		t.Errorf("StoreAndEmbedderFromEnvNoEnsure returned config %p, want the pointer configLoad produced %p", cfg, loaded)
	}
	if cfg.Embed.Dim != "3" {
		t.Errorf("StoreAndEmbedderFromEnvNoEnsure returned config with Embed.Dim = %q, want %q", cfg.Embed.Dim, "3")
	}

	// Review round-2 MEDIUM: behavior-test the returned identity, not just its
	// arity — a helper that returned an empty identity would still pass an
	// arity-only compile check. Load the expected cfg via the unwrapped
	// loader (orig) so this expected-value load does not inflate the loads
	// counter asserted above.
	expectedCfg, err := orig(nil)
	if err != nil {
		t.Fatalf("orig config load: %v", err)
	}
	wantIdentity, err := config.EmbedderIdentity(expectedCfg)
	if err != nil {
		t.Fatalf("config.EmbedderIdentity: %v", err)
	}
	if identity == "" {
		t.Error("StoreAndEmbedderFromEnvNoEnsure did not compute a non-empty embedder identity")
	}
	if !strings.HasPrefix(identity, "v1:") {
		t.Errorf("StoreAndEmbedderFromEnvNoEnsure identity = %q, want v1: prefix", identity)
	}
	if identity != wantIdentity {
		t.Errorf("StoreAndEmbedderFromEnvNoEnsure identity = %q, want %q (config.EmbedderIdentity for the same config)", identity, wantIdentity)
	}
}

func TestToMemorySetsClientSummarySource(t *testing.T) {
	withSummary := storeArgs{Content: "c", Scope: "s", Source: "user-said", Category: "decision", Summary: "terse"}
	m := withSummary.toMemory("owner", "actor", time.Now())
	if m.Summary != "terse" || m.SummarySource != store.SummarySourceClient {
		t.Fatalf("client summary not mapped: summary=%q source=%q", m.Summary, m.SummarySource)
	}
	noSummary := storeArgs{Content: "c", Scope: "s", Source: "user-said", Category: "decision"}
	m2 := noSummary.toMemory("owner", "actor", time.Now())
	if m2.Summary != "" || m2.SummarySource != store.SummarySourceNone {
		t.Fatalf("absent summary must leave source empty: %+v", m2)
	}
}

func TestListMemoryReturnsNextCursorField(t *testing.T) {
	d := testDeps(t) // skips without Qdrant
	ctx := authedContext(t, "sub-A")
	c := callerFor(ctx, t)
	scope := "tool:project:nextcursor"
	ids := []string{
		"f0000000-0000-0000-0000-000000000001",
		"f0000000-0000-0000-0000-000000000002",
	}
	// Distinct created_at so paging crosses a boundary deterministically.
	base := d.clock().UTC().Truncate(time.Second)
	for i, id := range ids {
		if err := d.st.Upsert(ctx, store.Memory{ID: id, Content: "c", Scope: scope,
			Owner: "sub-A", CreatedAt: base.Add(time.Duration(i) * time.Hour)}, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
		t.Cleanup(func() { _ = d.st.Delete(context.Background(), id, store.Authenticated("sub-A")) })
	}

	// Page 1: a full page (limit 1, two records) MUST issue a cursor. The core
	// no longer hard-codes cursor mode (round-6 MED, grok) — this deps-level
	// call sets CursorMode explicitly, mirroring the MCP list_memory closure.
	page1, err := d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 1, CursorMode: true})
	if err != nil {
		t.Fatalf("listMemory page 1: %v", err)
	}
	if len(page1.Memories) != 1 {
		t.Fatalf("page 1: got %d records want 1", len(page1.Memories))
	}
	if page1.NextToken == "" {
		t.Fatal("page 1: empty next_cursor on a full page; want a resume token")
	}

	// Page 2: resuming with that cursor returns the OTHER record.
	page2, err := d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 1, Cursor: page1.NextToken, CursorMode: true})
	if err != nil {
		t.Fatalf("listMemory page 2: %v", err)
	}
	if len(page2.Memories) != 1 {
		t.Fatalf("page 2: got %d records want 1", len(page2.Memories))
	}
	id1, id2 := page1.Memories[0].ID, page2.Memories[0].ID
	if id1 == id2 {
		t.Errorf("page 2 returned the same record as page 1 (%s); cursor did not advance", id1)
	}
}

// TestListMemorySupersetOffsetAndCursorModes proves the typed core list
// contract (D-07) preserves the FULL Connect list superset — offset,
// categories, visibility, and the exact matched total — on the shared path,
// not just the MCP-shaped subset. Round-4 HIGH-2: offset mode and cursor mode
// are mutually exclusive in the store (store.go:817/:865), so this SPLITS the
// assertion into two subtests rather than pairing Offset>0 with a
// non-empty-NextToken assertion (impossible against the live store; the prior
// combined assertion passed only against a token-fabricating fake).
func TestListMemorySupersetOffsetAndCursorModes(t *testing.T) {
	d := testDeps(t) // skips without Qdrant
	ctx := authedContext(t, "sub-A")
	c := callerFor(ctx, t)
	base := d.clock().UTC().Truncate(time.Second)

	t.Run("offset_mode_exact_total_no_next_token", func(t *testing.T) {
		scope := "tool:project:superset-offset"
		// Three private "decision" records (the matched set) plus one "gotcha"
		// record the category filter must exclude.
		decisionIDs := []string{
			"c0000000-0000-0000-0000-000000000001",
			"c0000000-0000-0000-0000-000000000002",
			"c0000000-0000-0000-0000-000000000003",
		}
		for i, id := range decisionIDs {
			if err := d.st.Upsert(ctx, store.Memory{ID: id, Content: "c", Scope: scope, Owner: "sub-A",
				Category: "decision", Visibility: "private", CreatedAt: base.Add(time.Duration(i) * time.Hour)},
				[]float32{0.1, 0.2, 0.3}); err != nil {
				t.Fatalf("seed %s: %v", id, err)
			}
			t.Cleanup(func() { _ = d.st.Delete(context.Background(), id, store.Authenticated("sub-A")) })
		}
		gotchaID := "c0000000-0000-0000-0000-000000000004"
		if err := d.st.Upsert(ctx, store.Memory{ID: gotchaID, Content: "c", Scope: scope, Owner: "sub-A",
			Category: "gotcha", Visibility: "private", CreatedAt: base}, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed %s: %v", gotchaID, err)
		}
		t.Cleanup(func() { _ = d.st.Delete(context.Background(), gotchaID, store.Authenticated("sub-A")) })

		// Offset + Categories + Visibility, a small Limit — Total must reflect
		// the full matched set (3 "decision" records), not the page length (1);
		// NextToken must be EMPTY (offset mode emits no token, store.go:817).
		res, err := d.listMemory(ctx, c, coreListRequest{
			Scope: scope, Offset: 1, Limit: 1, Categories: []string{"decision"}, Visibility: "private",
		})
		if err != nil {
			t.Fatalf("listMemory offset mode: %v", err)
		}
		if len(res.Memories) != 1 {
			t.Fatalf("offset mode: got %d records want 1 (page size)", len(res.Memories))
		}
		if res.Total != 3 {
			t.Errorf("offset mode: Total = %d, want 3 (exact matched count, not page length)", res.Total)
		}
		if res.NextToken != "" {
			t.Errorf("offset mode: NextToken = %q, want empty (offset and cursor mode are mutually exclusive)", res.NextToken)
		}
	})

	t.Run("cursor_mode_first_page_issues_next_token", func(t *testing.T) {
		scope := "tool:project:superset-cursor"
		ids := []string{
			"c1000000-0000-0000-0000-000000000001",
			"c1000000-0000-0000-0000-000000000002",
		}
		for i, id := range ids {
			if err := d.st.Upsert(ctx, store.Memory{ID: id, Content: "c", Scope: scope, Owner: "sub-A",
				CreatedAt: base.Add(time.Duration(i) * time.Hour)}, []float32{0.1, 0.2, 0.3}); err != nil {
				t.Fatalf("seed %s: %v", id, err)
			}
			t.Cleanup(func() { _ = d.st.Delete(context.Background(), id, store.Authenticated("sub-A")) })
		}

		// A full first page in cursor mode MUST issue a non-empty NextToken
		// (store.go:865) that resumes to the OTHER record on page 2.
		page1, err := d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 1, CursorMode: true})
		if err != nil {
			t.Fatalf("listMemory cursor mode page 1: %v", err)
		}
		if len(page1.Memories) != 1 {
			t.Fatalf("cursor mode page 1: got %d records want 1", len(page1.Memories))
		}
		if page1.NextToken == "" {
			t.Fatal("cursor mode page 1: empty NextToken on a full page; want a resume token")
		}
		page2, err := d.listMemory(ctx, c, coreListRequest{Scope: scope, Limit: 1, Cursor: page1.NextToken, CursorMode: true})
		if err != nil {
			t.Fatalf("listMemory cursor mode page 2: %v", err)
		}
		if len(page2.Memories) != 1 || page2.Memories[0].ID == page1.Memories[0].ID {
			t.Errorf("cursor mode page 2 did not advance: page1=%v page2=%v", page1.Memories, page2.Memories)
		}
	})
}

// TestListMemoryRejectsMalformedCursor pins g0ne.8 at the MCP boundary: a garbage
// cursor surfaces an error rather than silently returning the first page.
func TestListMemoryRejectsMalformedCursor(t *testing.T) {
	d := testDeps(t) // skips without Qdrant
	ctx := authedContext(t, "sub-A")
	if _, err := d.listMemory(ctx, callerFor(ctx, t), coreListRequest{Scope: "tool:project:badcursor", Limit: 1, Cursor: "!!!garbage!!!"}); err == nil {
		t.Error("malformed cursor accepted; want error")
	}
}

// TestListMemoryRejectsBadWindow pins the transport-boundary time parse
// (round-4 MED-6; relocated round-6 MED, grok): the typed core's
// CreatedAfter/CreatedBefore are time.Time and structurally cannot carry an
// invalid RFC3339 string, so the bad-window rejection now lives at
// parseRFC3339 — the exact call the MCP list_memory/search_memory tool
// closures make to build a coreListRequest/coreSearchRequest — not on
// deps.listMemory/deps.searchMemory. No test hands an invalid time string to
// the typed core.
func TestListMemoryRejectsBadWindow(t *testing.T) {
	if _, err := parseRFC3339("nope"); err == nil {
		t.Error("bad created_after accepted; want error")
	}
}

func TestEmbedderFromConfigPassesParamsAndInstructions(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode request: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"embedding": []float32{0.1}}},
		})
	}))
	defer srv.Close()

	cfg := &config.Config{
		OpenAI: config.OpenAIConfig{BaseURL: srv.URL, APIKey: "k"},
		Embed: config.EmbedConfig{
			Model:               "m",
			QueryParams:         `{"input_type":"search_query"}`,
			DocumentParams:      `{"input_type":"search_document"}`,
			DocumentInstruction: "passage: ",
		},
	}
	em, err := embedderFromConfig(cfg)
	if err != nil {
		t.Fatalf("embedderFromConfig: %v", err)
	}
	if em == nil {
		t.Fatal("embedderFromConfig returned nil")
	}

	if _, err := em.EmbedQuery(context.Background(), "q"); err != nil {
		t.Fatalf("EmbedQuery: %v", err)
	}
	if got["input_type"] != "search_query" || got["input"] != "q" {
		t.Errorf("EmbedQuery body = %v; want input_type=search_query, input=q", got)
	}

	got = nil
	if _, err := em.Embed(context.Background(), "d"); err != nil {
		t.Fatalf("Embed: %v", err)
	}
	if got["input_type"] != "search_document" || got["input"] != "passage: d" {
		t.Errorf("Embed body = %v; want input_type=search_document, input=%q", got, "passage: d")
	}
}

func TestByIDToolsAcceptShortID(t *testing.T) {
	d := testDeps(t)
	ctx := authedContext(t, "owner-A")
	id, sid, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "hi", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.getMemory(ctx, callerFor(ctx, t), idArgs{ID: sid})
	if err != nil || got.ID != id {
		t.Fatalf("get by short id → %q (err %v)", got.ID, err)
	}
	if _, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: sid, Content: strp("hi-edited")}); err != nil {
		t.Fatal(err)
	}
	after, err := d.st.Get(context.Background(), id)
	if err != nil || after.ShortID != sid || after.Content != "hi-edited" {
		t.Fatalf("update via short id: content=%q short=%q err=%v", after.Content, after.ShortID, err)
	}
	if _, err := d.setVisibility(ctx, callerFor(ctx, t), setVisibilityArgs{ID: sid, Shared: boolp(true)}); err != nil {
		t.Fatal(err)
	}
	if err := d.deleteMemory(ctx, callerFor(ctx, t), idArgs{ID: sid}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.st.Get(context.Background(), id); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("record not deleted (err %v)", err)
	}
}

func TestShortIDCrossOwnerVisibility(t *testing.T) {
	d := testDeps(t)
	ctxA := authedContext(t, "owner-A")
	privID, privSid, err := d.storeMemory(ctxA, callerFor(ctxA, t), storeArgs{Content: "secret", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatal(err)
	}
	sharedID, sharedSid, err := d.storeMemory(ctxA, callerFor(ctxA, t), storeArgs{Content: "public", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.setVisibility(ctxA, callerFor(ctxA, t), setVisibilityArgs{ID: sharedID, Shared: boolp(true)}); err != nil {
		t.Fatal(err)
	}
	// owner-B: resolution is owner-agnostic, the read gate governs.
	ctxB := authedContext(t, "owner-B")
	cB := callerFor(ctxB, t)
	// item 4: another owner's private record → ErrNotFound (404, not 403; no leak)
	_, err = d.getMemory(ctxB, cB, idArgs{ID: privSid})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-owner private must be ErrNotFound, got %v", err)
	}
	// no-leak: the gate resolved privSid to another owner's real UUID; the error
	// must echo only the caller-supplied short id, never that resolved UUID.
	if strings.Contains(err.Error(), privID) {
		t.Fatalf("error leaks resolved UUID: %v", err)
	}
	if !strings.Contains(err.Error(), privSid) {
		t.Fatalf("error should echo caller-supplied short id only: %v", err)
	}
	// item 5: another owner's shared record → readable
	if got, err := d.getMemory(ctxB, cB, idArgs{ID: sharedSid}); err != nil || got.ID != sharedID {
		t.Fatalf("cross-owner shared must be readable, got %q err %v", got.ID, err)
	}
	// updateMemory: same no-leak re-wrap as getMemory.
	_, err = d.updateMemory(ctxB, callerFor(ctxB, t), updateArgs{ID: privSid, Content: strp("x")})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-owner update must be ErrNotFound, got %v", err)
	}
	if strings.Contains(err.Error(), privID) {
		t.Fatalf("update error leaks resolved UUID: %v", err)
	}
	if !strings.Contains(err.Error(), privSid) {
		t.Fatalf("update error should echo caller-supplied short id only: %v", err)
	}
	// deleteMemory: same no-leak re-wrap as getMemory.
	err = d.deleteMemory(ctxB, callerFor(ctxB, t), idArgs{ID: privSid})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-owner delete must be ErrNotFound, got %v", err)
	}
	if strings.Contains(err.Error(), privID) {
		t.Fatalf("delete error leaks resolved UUID: %v", err)
	}
	if !strings.Contains(err.Error(), privSid) {
		t.Fatalf("delete error should echo caller-supplied short id only: %v", err)
	}
	// setVisibility: same no-leak re-wrap as getMemory.
	_, err = d.setVisibility(ctxB, callerFor(ctxB, t), setVisibilityArgs{ID: privSid, Shared: boolp(true)})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-owner set_visibility must be ErrNotFound, got %v", err)
	}
	if strings.Contains(err.Error(), privID) {
		t.Fatalf("set_visibility error leaks resolved UUID: %v", err)
	}
	if !strings.Contains(err.Error(), privSid) {
		t.Fatalf("set_visibility error should echo caller-supplied short id only: %v", err)
	}
	// the record must be unchanged/still present for owner-A after all three attempts.
	after, err := d.st.Get(context.Background(), privID)
	if err != nil || after.Content != "secret" || after.ShortID != privSid {
		t.Fatalf("cross-owner attempts mutated owner-A's record: content=%q short=%q err=%v", after.Content, after.ShortID, err)
	}
}

// TestGetMemoryEnqueuesUsageSignalOnSuccessOnly pins the D-01 counting
// boundary end-to-end: a successful get_memory enqueues exactly the fetched
// point id; a denied/ErrNotFound get_memory enqueues nothing.
// TestGetMemoryNeverSurfacesEmbedderIdentity is a D-06 regression guard
// (review round-1 HIGH blocker): get_memory's AddTool handler emits the raw
// store.Memory getMemory returns as its structured MCP result — one of the
// three verbatim full-response wire paths. With d.embedderIdentity set to a
// sentinel, the record round-trips through a real storeMemory + getMemory
// call, and the marshaled result must carry no embedder_identity key (the
// json:"-" struct tag on store.Memory.EmbedderIdentity is what makes this
// structurally impossible, not handler-level filtering).
func TestGetMemoryNeverSurfacesEmbedderIdentity(t *testing.T) {
	d := testDeps(t)
	d.embedderIdentity = "v1:deadbeefdeadbeef"
	ctx := authedContext(t, "sub-identity-wire")
	scope := "iso-test:project:identity-wire"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, d.st.DeleteAll(context.Background(), scope, store.Authenticated("sub-identity-wire")))
	}()

	id, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "wire check", Scope: scope, Source: "user-said", Category: "gotcha"})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}
	got, err := d.getMemory(ctx, callerFor(ctx, t), idArgs{ID: id})
	if err != nil {
		t.Fatalf("getMemory: %v", err)
	}
	if got.EmbedderIdentity != "v1:deadbeefdeadbeef" {
		t.Fatalf("sanity: persisted identity = %q, want sentinel (store layer must have stamped it)", got.EmbedderIdentity)
	}

	wire, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal get_memory structured result: %v", err)
	}
	if strings.Contains(string(wire), "embedder_identity") || strings.Contains(string(wire), "deadbeefdeadbeef") {
		t.Fatalf("get_memory leaked embedder identity onto the wire: %s", wire)
	}
}

func TestGetMemoryEnqueuesUsageSignalOnSuccessOnly(t *testing.T) {
	d, rec := testDepsWithUsageQueue(t, 2, 16)
	ctxA := authedContext(t, "owner-A")
	id, _, err := d.storeMemory(ctxA, callerFor(ctxA, t), storeArgs{Content: "hi", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.getMemory(ctxA, callerFor(ctxA, t), idArgs{ID: id}); err != nil {
		t.Fatal(err)
	}
	d.usageQueue.Wait()
	if got := rec.recorded(); len(got) != 1 || got[0] != id {
		t.Fatalf("successful get enqueued %v, want exactly [%s]", got, id)
	}

	// Denied: owner-B fetching owner-A's private record must not enqueue.
	ctxB := authedContext(t, "owner-B")
	if _, err := d.getMemory(ctxB, callerFor(ctxB, t), idArgs{ID: id}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-owner get must be ErrNotFound, got %v", err)
	}
	d.usageQueue.Wait()
	if got := rec.recorded(); len(got) != 1 {
		t.Fatalf("denied get must not enqueue; recorded = %v", got)
	}
}

// TestSearchListMemoryDoNotEnqueueUsageSignal pins the D-02 hard invariant:
// result-set membership in search_memory/list_memory/list_scheduled never
// increments the usage-signal payload counter, even when the same record that
// was just get-fetched (and did enqueue) appears in the result set.
func TestSearchListMemoryDoNotEnqueueUsageSignal(t *testing.T) {
	d, rec := testDepsWithUsageQueue(t, 2, 16)
	ctx := authedContext(t, "owner-A")
	scope := "usage-d02-scope"
	if _, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "hi", Scope: scope, Category: "gotcha", Source: "user-said"}); err != nil {
		t.Fatal(err)
	}
	future := timeNow().Add(time.Hour).Format(time.RFC3339)
	if _, _, err := d.scheduleMemory(ctx, callerFor(ctx, t), scheduleArgs{
		storeArgs: storeArgs{Content: "later", Scope: scope, Category: "gotcha", Source: "user-said"},
		NotBefore: future,
	}); err != nil {
		t.Fatal(err)
	}

	c := callerFor(ctx, t)
	// deps.searchMemory applies no internal k default (round-4 finding-7): the
	// core rejects K==0, so this direct call supplies the MCP lane's k=8.
	if _, err := d.searchMemory(ctx, c, coreSearchRequest{Query: "hi", Scope: scope, K: 8}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.listMemory(ctx, c, coreListRequest{Scope: scope}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.listScheduled(ctx, c, listScheduledArgs{Scope: scope}); err != nil {
		t.Fatal(err)
	}
	d.usageQueue.Wait()
	if got := rec.recorded(); len(got) != 0 {
		t.Fatalf("search/list/list_scheduled must never enqueue usage signals (D-02); recorded = %v", got)
	}
}

// TestUpdateMemoryIncrementsAccessCountOnceNoAsyncEnqueue pins D-04: the
// update path bumps access_count exactly once, synchronously, free inside
// store.Update — it does NOT also fire a usageQueue enqueue (that would
// double-count a single update as both a "get" and an "update").
func TestUpdateMemoryIncrementsAccessCountOnceNoAsyncEnqueue(t *testing.T) {
	d, rec := testDepsWithUsageQueue(t, 2, 16)
	ctx := authedContext(t, "owner-A")
	id, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "v1", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.updateMemory(ctx, callerFor(ctx, t), updateArgs{ID: id, Content: strp("v2")}); err != nil {
		t.Fatal(err)
	}
	after, err := d.st.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if after.AccessCount != 1 {
		t.Fatalf("access_count after one update = %d, want 1", after.AccessCount)
	}
	d.usageQueue.Wait()
	if got := rec.recorded(); len(got) != 0 {
		t.Fatalf("update_memory must not enqueue an async usage signal (free bump only); recorded = %v", got)
	}
}

// TestBuildUsageQueueConfigGate pins D-09: ENGRAM_USAGE_SIGNALS (parsed at
// point-of-use as cfg.Usage.Signals) false/unparseable disables the queue
// (nil, zero read-path counter writes); true builds and starts a live queue.
// A nil usageQueue must still let get_memory return the record (nil-safe
// no-op call site).
func TestBuildUsageQueueConfigGate(t *testing.T) {
	if q := buildUsageQueue(&config.Config{Usage: config.UsageConfig{Signals: "false"}}, nil, nil); q != nil {
		t.Fatalf("Signals=false must disable the queue, got %v", q)
	}
	if q := buildUsageQueue(&config.Config{Usage: config.UsageConfig{Signals: "not-a-bool"}}, nil, nil); q != nil {
		t.Fatalf("unparseable Signals must disable the queue, got %v", q)
	}

	d, st := testDepsWithStore(t)
	q := buildUsageQueue(&config.Config{Usage: config.UsageConfig{Signals: "true"}}, st, nil)
	if q == nil {
		t.Fatal("Signals=true must build a live queue")
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		q.Shutdown(ctx)
	})

	// Nil-safe call site: deps.usageQueue is nil by default (testDeps), and
	// get_memory must still return the record with zero counter writes.
	ctx := authedContext(t, "owner-A")
	id, _, err := d.storeMemory(ctx, callerFor(ctx, t), storeArgs{Content: "hi", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.getMemory(ctx, callerFor(ctx, t), idArgs{ID: id})
	if err != nil || got.ID != id {
		t.Fatalf("get with disabled usage queue: got %q err %v", got.ID, err)
	}
	if got.AccessCount != 0 {
		t.Fatalf("disabled usage queue must perform zero counter writes; access_count = %d", got.AccessCount)
	}
}

// TestStoreDiscoveryArgsIDSchemaAdvertisesShortID pins storeDiscoveryArgs.ID's
// jsonschema tag so a future silent drop of the short_id wording is caught —
// exactly how #303 was originally filed. Verification-only (#303): the field
// has already advertised short_id support since commit 92a6f610 (PR #288);
// this test asserts the existing wording, no production code change.
func TestStoreDiscoveryArgsIDSchemaAdvertisesShortID(t *testing.T) {
	f, ok := reflect.TypeOf(storeDiscoveryArgs{}).FieldByName("ID")
	if !ok {
		t.Fatal("storeDiscoveryArgs has no ID field")
	}
	tag := f.Tag.Get("jsonschema")
	if !strings.Contains(tag, "short_id") {
		t.Fatalf("storeDiscoveryArgs.ID jsonschema tag = %q, want it to mention short_id", tag)
	}
}

// TestStoreMemoryIdempotencyFingerprintCoversCitations pins that citations are
// part of the client-authored identity the idempotency fingerprint hashes
// (Phase 24 D-07, extended by Phase 26 D-04 which put Citations on the shared
// storeArgs). Without this, a keyed retry that changes ONLY its citations
// computes an identical fingerprint, is misclassified as a no-op replay, and
// returns success while silently discarding the caller's citations — a silent
// data-loss path that violates SC2's reject-on-mismatch contract.
func TestStoreMemoryIdempotencyFingerprintCoversCitations(t *testing.T) {
	d, st := testDepsWithStore(t)
	ctx := authedContext(t, "owner-cite-fp")
	scope := "iso-test:project:idempotency-citations"
	defer func() {
		cleanupErr(t, "DeleteAll "+scope, st.DeleteAll(context.Background(), scope, store.Authenticated("owner-cite-fp")))
	}()

	first := storeArgs{
		Content: "same content", Scope: scope, Source: "user-said", Category: "gotcha",
		IdempotencyKey: "key-citations",
		Citations:      []citationArg{{Kind: "file", Ref: "internal/store/store.go"}},
	}
	if _, _, err := d.storeMemory(ctx, callerFor(ctx, t), first); err != nil {
		t.Fatalf("storeMemory (first): %v", err)
	}

	// Same key, same content, DIFFERENT citations => different client-authored
	// identity => must reject, not silently replay-and-discard.
	second := first
	second.Citations = []citationArg{{Kind: "file", Ref: "internal/server/tools.go"}}
	if _, _, err := d.storeMemory(ctx, callerFor(ctx, t), second); !errors.Is(err, store.ErrIdempotencyConflict) {
		t.Fatalf("changed citations: want errors.Is(err, store.ErrIdempotencyConflict), got %v", err)
	}

	// Adding a citation where there was none is likewise a mismatch.
	third := first
	third.Citations = nil
	if _, _, err := d.storeMemory(ctx, callerFor(ctx, t), third); !errors.Is(err, store.ErrIdempotencyConflict) {
		t.Fatalf("removed citations: want errors.Is(err, store.ErrIdempotencyConflict), got %v", err)
	}

	// A genuine replay (byte-identical citations) must still succeed as a replay.
	if _, _, err := d.storeMemory(ctx, callerFor(ctx, t), first); err != nil {
		t.Fatalf("identical replay must succeed, got %v", err)
	}
}

// warnPendingMigrationsCaptureHandler is a minimal slog.Handler recording
// every emitted slog.Record for structured assertion — mirrors
// internal/store/store_test.go's capturingLogHandler.
type warnPendingMigrationsCaptureHandler struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *warnPendingMigrationsCaptureHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h *warnPendingMigrationsCaptureHandler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = append(h.records, r.Clone())
	return nil
}

func (h *warnPendingMigrationsCaptureHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *warnPendingMigrationsCaptureHandler) WithGroup(string) slog.Handler      { return h }

func (h *warnPendingMigrationsCaptureHandler) messages() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, len(h.records))
	for i, r := range h.records {
		out[i] = r.Message
	}
	return out
}

// recordFor returns the first captured record whose message contains
// substr, and whether one was found.
func (h *warnPendingMigrationsCaptureHandler) recordFor(substr string) (slog.Record, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, r := range h.records {
		if strings.Contains(r.Message, substr) {
			return r, true
		}
	}
	return slog.Record{}, false
}

// warnPendingMigrationsFindAttr returns the value of the first attribute
// named key in r, and whether it was present — mirrors
// internal/store/store_test.go's findAttr.
func warnPendingMigrationsFindAttr(r slog.Record, key string) (slog.Value, bool) {
	var v slog.Value
	found := false
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == key {
			v, found = a.Value, true
			return false
		}
		return true
	})
	return v, found
}

// dialWarnPendingMigrationsTestClient dials a raw *qdrant.Client through
// storetest, used only to inject raw schema_version values this test needs
// to construct pending/current/future fixtures — the same shared constructor
// testDepsWithStore's own dial uses.
func dialWarnPendingMigrationsTestClient(t *testing.T) *qdrant.Client {
	t.Helper()
	return storetest.Dial(t, storetest.RecvLimit)
}

// seedWarnPendingMigrationsRecord upserts an ordinary record through st
// (which stamps schema_version == migrate.CurrentVersion via the codec),
// then overrides the raw stored schema_version to v directly via c — the
// only way to construct a record at an arbitrary version (below, at, or
// above CurrentVersion).
func seedWarnPendingMigrationsRecord(ctx context.Context, t *testing.T, st *store.Store, c *qdrant.Client, collection, id string, v int) {
	t.Helper()
	mem := store.Memory{
		ID: id, Content: "warn test " + id, Scope: "warn-pending-test:project:" + id,
		Owner: "sub-warn-pending-test", Category: "note", CreatedAt: time.Now().UTC(),
	}
	if err := st.Upsert(ctx, mem, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed upsert(%s): %v", id, err)
	}
	if _, err := c.SetPayload(ctx, &qdrant.SetPayloadPoints{
		CollectionName: collection, Wait: qdrant.PtrOf(true),
		Payload:        qdrant.NewValueMap(map[string]any{"schema_version": v}),
		PointsSelector: qdrant.NewPointsSelectorIDs([]*qdrant.PointId{qdrant.NewID(id)}),
	}); err != nil {
		t.Fatalf("inject schema_version(%s): %v", id, err)
	}
}

// TestWarnPendingMigrations proves the H3-corrected predicate and the M4
// per-version future warning against a real *store.Store behind this
// package's own testcontainer (REVIEWS.md M5 — never a fake seam): a
// pending collection yields the pending-migrations warning; an
// already-current collection yields NONE (proving H3's corrected predicate
// did not regress into total-count behavior); a future-version collection
// yields only the compatibility warning, naming every distinct version,
// never the pending-migrations warning.
func TestWarnPendingMigrations(t *testing.T) {
	ctx := context.Background()
	c := dialWarnPendingMigrationsTestClient(t)

	t.Run("pending collection warns", func(t *testing.T) {
		collection := testCollection("warn_pending")
		_ = c.DeleteCollection(ctx, collection)
		t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), collection) })
		st := newTestStore(t, c, collection)
		if err := st.EnsureCollection(ctx, 3); err != nil {
			t.Fatalf("EnsureCollection: %v", err)
		}
		seedWarnPendingMigrationsRecord(ctx, t, st, c, collection, "cfd10000-0000-0000-0000-000000000001", 0)

		handler := &warnPendingMigrationsCaptureHandler{}
		prev := slog.Default()
		slog.SetDefault(slog.New(handler))
		t.Cleanup(func() { slog.SetDefault(prev) })

		warnPendingMigrations(st)

		found := false
		for _, m := range handler.messages() {
			if strings.Contains(m, "pending schema migrations exist") {
				found = true
			}
			if strings.Contains(m, "future schema version") {
				t.Errorf("unexpected future-version warning on a pending-only collection: %q", m)
			}
		}
		if !found {
			t.Errorf("messages = %v, want a pending-migrations warning", handler.messages())
		}
	})

	t.Run("already-current collection warns about nothing", func(t *testing.T) {
		collection := testCollection("warn_current")
		_ = c.DeleteCollection(ctx, collection)
		t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), collection) })
		st := newTestStore(t, c, collection)
		if err := st.EnsureCollection(ctx, 3); err != nil {
			t.Fatalf("EnsureCollection: %v", err)
		}
		// An ordinary Upsert stamps schema_version == CurrentVersion — no
		// raw injection needed.
		mem := store.Memory{
			ID: "cfd20000-0000-0000-0000-000000000001", Content: "current", Scope: "warn-pending-test:project:current",
			Owner: "sub-warn-pending-test", Category: "note", CreatedAt: time.Now().UTC(),
		}
		if err := st.Upsert(ctx, mem, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("seed upsert: %v", err)
		}

		handler := &warnPendingMigrationsCaptureHandler{}
		prev := slog.Default()
		slog.SetDefault(slog.New(handler))
		t.Cleanup(func() { slog.SetDefault(prev) })

		warnPendingMigrations(st)

		for _, m := range handler.messages() {
			if strings.Contains(m, "pending schema migrations exist") {
				t.Errorf("unexpected pending-migrations warning on an all-current collection (H3 regression to total-count behavior): messages = %v", handler.messages())
			}
		}
	})

	t.Run("future-version collection warns only the compatibility warning, naming every version", func(t *testing.T) {
		collection := testCollection("warn_future")
		_ = c.DeleteCollection(ctx, collection)
		t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), collection) })
		st := newTestStore(t, c, collection)
		if err := st.EnsureCollection(ctx, 3); err != nil {
			t.Fatalf("EnsureCollection: %v", err)
		}
		seedWarnPendingMigrationsRecord(ctx, t, st, c, collection, "cfd30000-0000-0000-0000-000000000001", 2)
		seedWarnPendingMigrationsRecord(ctx, t, st, c, collection, "cfd30000-0000-0000-0000-000000000002", 42)

		handler := &warnPendingMigrationsCaptureHandler{}
		prev := slog.Default()
		slog.SetDefault(slog.New(handler))
		t.Cleanup(func() { slog.SetDefault(prev) })

		warnPendingMigrations(st)

		for _, m := range handler.messages() {
			if strings.Contains(m, "pending schema migrations exist") {
				t.Errorf("unexpected pending-migrations warning on a future-only collection: messages = %v", handler.messages())
			}
		}
		rec, found := handler.recordFor("future schema version")
		if !found {
			t.Fatalf("messages = %v, want a future-version compatibility warning", handler.messages())
		}
		// M4: the warning names every DISTINCT future version, never just a
		// total — a collection holding both v2 and v42 must log both.
		val, ok := warnPendingMigrationsFindAttr(rec, "future_versions")
		if !ok {
			t.Fatal("future-version warning carries no future_versions attribute")
		}
		versions, ok := val.Any().([]int)
		if !ok {
			t.Fatalf("future_versions attribute is %T, want []int", val.Any())
		}
		if len(versions) != 2 || versions[0] != 2 || versions[1] != 42 {
			t.Errorf("future_versions = %v, want [2 42] — a scalar-total implementation cannot report two distinct versions", versions)
		}
	})
}

func TestListRulesDescription(t *testing.T) {
	tools := registeredTools(t)
	i := slices.IndexFunc(tools, func(tool *mcp.Tool) bool { return tool.Name == "list_rules" })
	if i < 0 {
		t.Fatal("list_rules is not registered")
	}
	tool := tools[i]

	t.Run("No client enforces rules", func(t *testing.T) {
		if want := "No client enforces rules at tool time, so the agent must follow them itself."; !strings.HasSuffix(tool.Description, want) {
			t.Errorf("description = %q, want it to end with %q", tool.Description, want)
		}
	})
	t.Run("Description and reference agree", func(t *testing.T) {
		for _, path := range []string{
			"../../docs-site/src/content/docs/reference/tools.md",
			"../../skill/engram/skills/curating-memory/SKILL.md",
		} {
			sentence, found, err := surfaces.ReadRegion(path, "rule-enforcement")
			if err != nil || !found || sentence == "" {
				t.Fatalf("%s: region = %q, found = %v, err = %v", path, sentence, found, err)
			}
			if !strings.HasSuffix(tool.Description, ". "+sentence) {
				t.Errorf("%s holds %q, and the description does not end with it", path, sentence)
			}
		}
	})
	t.Run("Input schema unchanged", func(t *testing.T) {
		var want any
		if err := json.Unmarshal([]byte(`{
			"type": "object",
			"additionalProperties": false,
			"properties": {
				"full": {"type": "boolean", "description": "true adds full content; default returns the compact index shape"},
				"scopes": {"type": ["null", "array"], "items": {"type": "string"},
					"description": "rule:* scopes to fetch the complete rule set from; omit or leave empty for every readable rule scope"},
				"tags": {"type": ["null", "array"], "items": {"type": "string"},
					"description": "restrict to rules carrying ALL listed tags (AND)"}
			}
		}`), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(tool.InputSchema, want) {
			t.Errorf("input schema = %v, want %v", tool.InputSchema, want)
		}
	})
}
