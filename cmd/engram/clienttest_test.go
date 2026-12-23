// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/gen/go/engram/v1/engramv1connect"
)

// errUnimplementedStub is returned by stubEngramService's RPC methods when
// the corresponding func field is unset.
var errUnimplementedStub = errors.New("stub RPC not configured")

// stubEngramService is an in-process, real Connect handler standing in for
// the engram server. It embeds UnimplementedEngramServiceHandler so it only
// needs to override the three RPCs this phase surfaces, and it records the
// Authorization header value and a per-RPC call counter for tests to assert
// on.
type stubEngramService struct {
	engramv1connect.UnimplementedEngramServiceHandler

	searchFn         func(context.Context, *engramv1.SearchMemoriesRequest) (*engramv1.SearchMemoriesResponse, error)
	listFn           func(context.Context, *engramv1.ListMemoriesRequest) (*engramv1.ListMemoriesResponse, error)
	storeFn          func(context.Context, *engramv1.StoreMemoryRequest) (*engramv1.StoreMemoryResponse, error)
	getFn            func(context.Context, *engramv1.GetMemoryRequest) (*engramv1.GetMemoryResponse, error)
	migrateStatusFn  func(context.Context, *engramv1.MigrateStatusRequest) (*engramv1.MigrateStatusResponse, error)
	listScopesFn     func(context.Context, *engramv1.ListScopesRequest) (*engramv1.ListScopesResponse, error)
	relatedFn        func(context.Context, *engramv1.RelatedMemoriesRequest) (*engramv1.RelatedMemoriesResponse, error)
	listFetchHostsFn func(context.Context, *engramv1.ListFetchHostsRequest) (*engramv1.ListFetchHostsResponse, error)
	listTagsFn       func(context.Context, *engramv1.ListTagsRequest) (*engramv1.ListTagsResponse, error)
	listRulesFn      func(context.Context, *engramv1.ListRulesRequest) (*engramv1.ListRulesResponse, error)
	listScheduledFn  func(context.Context, *engramv1.ListScheduledRequest) (*engramv1.ListScheduledResponse, error)
	searchDiscFn     func(context.Context, *engramv1.SearchDiscoveriesRequest) (*engramv1.SearchDiscoveriesResponse, error)
	listDueFn        func(context.Context, *engramv1.ListDueRequest) (*engramv1.ListDueResponse, error)

	// Write RPCs the parity verbs drive. Each is unimplemented when unset
	// and, under readOnly, fails the test before fn is consulted.
	storeDiscoveryFn func(context.Context, *engramv1.StoreDiscoveryRequest) (*engramv1.StoreDiscoveryResponse, error)
	storeRuleFn      func(context.Context, *engramv1.StoreRuleRequest) (*engramv1.StoreRuleResponse, error)
	updateFn         func(context.Context, *engramv1.UpdateMemoryRequest) (*engramv1.UpdateMemoryResponse, error)
	deleteFn         func(context.Context, *engramv1.DeleteMemoryRequest) (*engramv1.DeleteMemoryResponse, error)
	setVisibilityFn  func(context.Context, *engramv1.SetVisibilityRequest) (*engramv1.SetVisibilityResponse, error)
	scheduleFn       func(context.Context, *engramv1.ScheduleMemoryRequest) (*engramv1.ScheduleMemoryResponse, error)
	archiveFn        func(context.Context, *engramv1.ArchiveMemoryRequest) (*engramv1.ArchiveMemoryResponse, error)
	restoreFn        func(context.Context, *engramv1.RestoreMemoryRequest) (*engramv1.RestoreMemoryResponse, error)
	supersedeFn      func(context.Context, *engramv1.SupersedeMemoryRequest) (*engramv1.SupersedeMemoryResponse, error)
	fetchFn          func(context.Context, *engramv1.FetchSourceRequest) (*engramv1.FetchSourceResponse, error)
	markDueFn        func(context.Context, *engramv1.MarkDueRequest) (*engramv1.MarkDueResponse, error)

	// readOnly, when set, fails that test on any write RPC: the evidence
	// that the terminal console only reads.
	readOnly *testing.T

	mu sync.Mutex

	searchCalls        int
	listCalls          int
	storeCalls         int
	getCalls           int
	migrateStatusCalls int
	// writeCalls counts every write RPC the stub answered, by procedure
	// name, so a test can assert "exactly one call" or "no call at all".
	writeCalls map[string]int

	// lastAuthHeader is the Authorization header value observed on the most
	// recent request to any of the three overridden RPCs.
	lastAuthHeader string
}

func (s *stubEngramService) SearchMemories(ctx context.Context, req *connect.Request[engramv1.SearchMemoriesRequest]) (*connect.Response[engramv1.SearchMemoriesResponse], error) {
	s.searchCalls++
	s.lastAuthHeader = req.Header().Get("Authorization")
	if s.searchFn == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, errUnimplementedStub)
	}
	resp, err := s.searchFn(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (s *stubEngramService) ListMemories(ctx context.Context, req *connect.Request[engramv1.ListMemoriesRequest]) (*connect.Response[engramv1.ListMemoriesResponse], error) {
	// engram prime calls ListMemories concurrently.
	s.mu.Lock()
	s.listCalls++
	s.lastAuthHeader = req.Header().Get("Authorization")
	s.mu.Unlock()
	if s.listFn == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, errUnimplementedStub)
	}
	resp, err := s.listFn(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (s *stubEngramService) StoreMemory(ctx context.Context, req *connect.Request[engramv1.StoreMemoryRequest]) (*connect.Response[engramv1.StoreMemoryResponse], error) {
	if s.readOnly != nil {
		return nil, s.rejectWrite("StoreMemory")
	}
	s.storeCalls++
	s.lastAuthHeader = req.Header().Get("Authorization")
	if s.storeFn == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, errUnimplementedStub)
	}
	resp, err := s.storeFn(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (s *stubEngramService) GetMemory(ctx context.Context, req *connect.Request[engramv1.GetMemoryRequest]) (*connect.Response[engramv1.GetMemoryResponse], error) {
	s.getCalls++
	s.lastAuthHeader = req.Header().Get("Authorization")
	if s.getFn == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, errUnimplementedStub)
	}
	resp, err := s.getFn(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (s *stubEngramService) MigrateStatus(ctx context.Context, req *connect.Request[engramv1.MigrateStatusRequest]) (*connect.Response[engramv1.MigrateStatusResponse], error) {
	s.migrateStatusCalls++
	s.lastAuthHeader = req.Header().Get("Authorization")
	if s.migrateStatusFn == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, errUnimplementedStub)
	}
	resp, err := s.migrateStatusFn(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

// stubRead runs fn for a read RPC, or answers unimplemented when it is unset.
func stubRead[Req, Resp any](ctx context.Context, req *connect.Request[Req], fn func(context.Context, *Req) (*Resp, error)) (*connect.Response[Resp], error) {
	if fn == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, errUnimplementedStub)
	}
	resp, err := fn(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (s *stubEngramService) ListScopes(ctx context.Context, req *connect.Request[engramv1.ListScopesRequest]) (*connect.Response[engramv1.ListScopesResponse], error) {
	return stubRead(ctx, req, s.listScopesFn)
}

func (s *stubEngramService) RelatedMemories(ctx context.Context, req *connect.Request[engramv1.RelatedMemoriesRequest]) (*connect.Response[engramv1.RelatedMemoriesResponse], error) {
	return stubRead(ctx, req, s.relatedFn)
}

func (s *stubEngramService) ListTags(ctx context.Context, req *connect.Request[engramv1.ListTagsRequest]) (*connect.Response[engramv1.ListTagsResponse], error) {
	return stubRead(ctx, req, s.listTagsFn)
}

func (s *stubEngramService) ListFetchHosts(ctx context.Context, req *connect.Request[engramv1.ListFetchHostsRequest]) (*connect.Response[engramv1.ListFetchHostsResponse], error) {
	return stubRead(ctx, req, s.listFetchHostsFn)
}

func (s *stubEngramService) ListRules(ctx context.Context, req *connect.Request[engramv1.ListRulesRequest]) (*connect.Response[engramv1.ListRulesResponse], error) {
	return stubRead(ctx, req, s.listRulesFn)
}

func (s *stubEngramService) ListScheduled(ctx context.Context, req *connect.Request[engramv1.ListScheduledRequest]) (*connect.Response[engramv1.ListScheduledResponse], error) {
	return stubRead(ctx, req, s.listScheduledFn)
}

// rejectWrite fails the readOnly test, if one is set, and answers
// unimplemented. Errorf, not Fatalf: it runs on the server's goroutine.
func (s *stubEngramService) rejectWrite(procedure string) error {
	if s.readOnly != nil {
		s.readOnly.Errorf("the server received the write RPC %s", procedure)
	}
	return connect.NewError(connect.CodeUnimplemented, errUnimplementedStub)
}

func (s *stubEngramService) SearchDiscoveries(ctx context.Context, req *connect.Request[engramv1.SearchDiscoveriesRequest]) (*connect.Response[engramv1.SearchDiscoveriesResponse], error) {
	return stubRead(ctx, req, s.searchDiscFn)
}

// stubWrite answers a write RPC: it fails a readOnly test before anything
// else, counts the call under procedure, records the Authorization
// header, and then runs fn like stubRead does.
func stubWrite[Req, Resp any](ctx context.Context, s *stubEngramService, procedure string, req *connect.Request[Req], fn func(context.Context, *Req) (*Resp, error)) (*connect.Response[Resp], error) {
	if s.readOnly != nil {
		return nil, s.rejectWrite(procedure)
	}
	s.mu.Lock()
	if s.writeCalls == nil {
		s.writeCalls = map[string]int{}
	}
	s.writeCalls[procedure]++
	s.lastAuthHeader = req.Header().Get("Authorization")
	s.mu.Unlock()
	return stubRead(ctx, req, fn)
}

func (s *stubEngramService) StoreDiscovery(ctx context.Context, req *connect.Request[engramv1.StoreDiscoveryRequest]) (*connect.Response[engramv1.StoreDiscoveryResponse], error) {
	return stubWrite(ctx, s, "StoreDiscovery", req, s.storeDiscoveryFn)
}

// FetchSource counts as a write call: it is CSRF-gated on the server.
func (s *stubEngramService) FetchSource(ctx context.Context, req *connect.Request[engramv1.FetchSourceRequest]) (*connect.Response[engramv1.FetchSourceResponse], error) {
	return stubWrite(ctx, s, "FetchSource", req, s.fetchFn)
}

func (s *stubEngramService) StoreRule(ctx context.Context, req *connect.Request[engramv1.StoreRuleRequest]) (*connect.Response[engramv1.StoreRuleResponse], error) {
	return stubWrite(ctx, s, "StoreRule", req, s.storeRuleFn)
}

func (s *stubEngramService) UpdateMemory(ctx context.Context, req *connect.Request[engramv1.UpdateMemoryRequest]) (*connect.Response[engramv1.UpdateMemoryResponse], error) {
	return stubWrite(ctx, s, "UpdateMemory", req, s.updateFn)
}

func (s *stubEngramService) DeleteMemory(ctx context.Context, req *connect.Request[engramv1.DeleteMemoryRequest]) (*connect.Response[engramv1.DeleteMemoryResponse], error) {
	return stubWrite(ctx, s, "DeleteMemory", req, s.deleteFn)
}

func (s *stubEngramService) SetVisibility(ctx context.Context, req *connect.Request[engramv1.SetVisibilityRequest]) (*connect.Response[engramv1.SetVisibilityResponse], error) {
	return stubWrite(ctx, s, "SetVisibility", req, s.setVisibilityFn)
}

func (s *stubEngramService) ScheduleMemory(ctx context.Context, req *connect.Request[engramv1.ScheduleMemoryRequest]) (*connect.Response[engramv1.ScheduleMemoryResponse], error) {
	return stubWrite(ctx, s, "ScheduleMemory", req, s.scheduleFn)
}

func (s *stubEngramService) ArchiveMemory(ctx context.Context, req *connect.Request[engramv1.ArchiveMemoryRequest]) (*connect.Response[engramv1.ArchiveMemoryResponse], error) {
	return stubWrite(ctx, s, "ArchiveMemory", req, s.archiveFn)
}

func (s *stubEngramService) RestoreMemory(ctx context.Context, req *connect.Request[engramv1.RestoreMemoryRequest]) (*connect.Response[engramv1.RestoreMemoryResponse], error) {
	return stubWrite(ctx, s, "RestoreMemory", req, s.restoreFn)
}

func (s *stubEngramService) ListDue(ctx context.Context, req *connect.Request[engramv1.ListDueRequest]) (*connect.Response[engramv1.ListDueResponse], error) {
	return stubRead(ctx, req, s.listDueFn)
}

func (s *stubEngramService) MarkDue(ctx context.Context, req *connect.Request[engramv1.MarkDueRequest]) (*connect.Response[engramv1.MarkDueResponse], error) {
	return stubWrite(ctx, s, "MarkDue", req, s.markDueFn)
}

func (s *stubEngramService) SupersedeMemory(ctx context.Context, req *connect.Request[engramv1.SupersedeMemoryRequest]) (*connect.Response[engramv1.SupersedeMemoryResponse], error) {
	return stubWrite(ctx, s, "SupersedeMemory", req, s.supersedeFn)
}

// startStubServer mounts svc's real generated Connect handler on an
// httptest.Server and returns its base URL. This is the real generated
// Connect handler over the real Connect wire protocol and codec — not a
// hand-written HTTP stub — so the client's own error wrapping, codec, and
// header handling are all exercised.
func startStubServer(t *testing.T, svc engramv1connect.EngramServiceHandler) string {
	t.Helper()
	mux := http.NewServeMux()
	path, handler := engramv1connect.NewEngramServiceHandler(svc)
	mux.Handle(path, handler)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// resetClientFlags restores every package-level client flag var to its zero
// value via t.Cleanup, AND resets pflag's own Changed/value state for
// rootCmd and every direct subcommand, both immediately and via t.Cleanup.
// The whole package shares one rootCmd and one set of flag vars across the
// test binary, and a leaked --tags, --scope, or --insecure would silently
// contaminate a later test.
//
// The five shared client flags (--server, --token-file, --output,
// --insecure, --timeout) no longer have package-level Go vars to reset
// (D-04): they are read once per invocation from cfg.Client inside
// clientFromFlags, via config.Load(cmd.Flags()). Before this plan, a test
// that forgot to pair a runClient(t, "search", "--insecure", ...) call with
// its own resetCommandFlagState(t, searchCmd) was silently protected by
// resetClientFlags zeroing the package-level clientInsecure Go var in
// t.Cleanup — independent of whether pflag's own Changed latch was ever
// cleared. Deleting that var (D-04) removed that accidental safety net and
// surfaced several such gaps as full-suite-only failures (individually
// green, failing only under `go test ./...`'s shared test-binary flag
// state) — TestInsecureIsNotSetByEnvironment being the one that actually
// tripped. Rather than auditing every runClient call site in this package
// for a missing resetCommandFlagState pairing, resetClientFlags now folds
// resetEveryCommandFlagState(rootCmd) into itself: every one of the dozens
// of existing resetClientFlags(t) call sites gets the broader reset for
// free, and a future test that calls resetClientFlags but forgets
// resetCommandFlagState is protected the same way the deleted Go vars used
// to protect it.
func resetClientFlags(t *testing.T) {
	t.Helper()
	resetEveryCommandFlagState(t, rootCmd)
	t.Cleanup(func() {
		// The StringSliceVar-backed vars MUST be reset too (REVIEW.md CR-01).
		// pflag's stringSliceValue.Set APPENDS once its internal `changed`
		// bool has latched true, and cobra's commands are package-level vars
		// shared by every test in this binary — so without this, a second
		// invocation of the same command accumulates: --tags foo,bar twice
		// yields [foo bar foo bar]. That is dormant under `task test`
		// (-count=1, no shuffle) but turns real under -count=2 or
		// -shuffle=on, which is exactly when a suite is being trusted most.
		//
		// Resetting the Go var is sufficient: pflag holds a pointer to it,
		// so the latched append targets the freshly-nil slice. `changed`
		// itself is unexported and cannot be cleared from here.
		storeTags = nil
		searchTags = nil
		searchCategories = nil
		searchScope = ""
		searchCrossSpine = false
		listTags = nil
		listCategories = nil
		listScope = ""
		listCrossSpine = false
		listFormerScopes = nil
		spineArchiveIDs = nil
		spineRestoreIDs = nil
		spinePurgeClass = nil
		spinePurgeTags = nil
		// 02-01-PLAN.md Task 1: setupRuntime is StringSliceVar-backed too.
		setupRuntime = nil
		// 02-03-PLAN.md Task 1: setupHeaders is StringSliceVar-backed too —
		// same append-latch reason as setupRuntime above.
		setupHeaders = nil
		// cli-parity: the StringSliceVar-backed flags of the parity verbs.
		rulesScopes = nil
		rulesTags = nil
		updateTags = nil
		supersedeTargets = nil
		supersedeCitations = nil
		supersedeFields.tags = nil
		scheduleFields.tags = nil
		storeDiscoveryCitations = nil
		storeDiscoveryTags = nil
		storeRuleTags = nil
		// discovery-research-notes: the research-note list flags.
		storeDiscoveryQueries = nil
		storeDiscoveryProviders = nil
		storeDiscoverySupersedes = nil
		updateQueries = nil
	})
}

// resetCommandFlagState clears pflag's Changed latch for every flag on cmd
// AND on the root command's persistent flags, via t.Cleanup. It is the
// complement of resetClientFlags, not a replacement: resetClientFlags resets
// the Go variables a flag writes into; this resets pflag's own bookkeeping
// about whether a flag was supplied on this invocation.
//
// Why it is required: every cobra command in this binary is a package-level
// var shared across the whole test binary, and pflag.Flag.Changed latches
// true the first time a flag is supplied and never clears itself. Every
// mechanism this phase introduces (ValidateFlagGroups,
// MarkFlagsMutuallyExclusive, MarkFlagsOneRequired, and koanf's
// changed-flag overlay in config.Load) branches on Changed, not on the
// flag's value. Without this reset, row N+1 in a table-driven test sees row
// N's supplied flags as still supplied and silently reports the wrong exit
// code.
//
// pflag.Flag.Changed is an exported struct field, so it can be cleared
// directly from this package. f.Value.Set(f.DefValue)'s error is ignored:
// for a StringSliceVar-backed flag, calling Set is skipped entirely rather
// than attempted — DefValue for such a flag is the bracketed DISPLAY string
// ("[]" or "[a,b]"), not a value Set ever expects to receive back, and
// stringSliceValue.Set APPENDS rather than replaces once its own unexported
// changed bit has latched, so feeding it "[]" corrupts the slice with a
// spurious literal "[]" element instead of restoring the zero value.
// resetClientFlags already handles the zero-value reset for these flags by
// nilling the Go var directly; this helper's job for them is limited to the
// pflag.Flag.Changed bit.
func resetCommandFlagState(t *testing.T, cmd *cobra.Command) {
	t.Helper()
	resetOne := func(f *pflag.Flag) {
		f.Changed = false
		if t := f.Value.Type(); t == "stringSlice" || t == "stringArray" {
			return
		}
		_ = f.Value.Set(f.DefValue)
	}
	doReset := func() {
		cmd.Flags().VisitAll(resetOne)
		cmd.Root().PersistentFlags().VisitAll(resetOne)
	}
	doReset()
	t.Cleanup(doReset)
}

// runClient sets rootCmd's output/error writers to two independent buffers,
// runs it against args, and returns the captured stdout, stderr, and the
// error rootCmd.Execute() returned.
//
// args must be a non-nil slice: passing nil here is a trap, because cobra
// then falls back to os.Args[1:], which under `go test` is the test
// binary's own flags (e.g. -test.run=...), not the intended command line.
func runClient(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	rootCmd.SetOut(&outBuf)
	rootCmd.SetErr(&errBuf)
	rootCmd.SetArgs(args)
	t.Cleanup(func() {
		rootCmd.SetArgs(nil)
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
	})
	err = rootCmd.Execute()
	return outBuf.String(), errBuf.String(), err
}

// TestResetCommandFlagState proves the latch is actually cleared: run list
// once with --offset 1 (against a server that refuses the connection, so the
// command still returns quickly), call the helper, then assert
// listCmd.Flags().Changed("offset") is false.
func TestResetCommandFlagState(t *testing.T) {
	resetClientFlags(t)
	resetCommandFlagState(t, listCmd)

	_, _, _ = runClient(t, "list", "--server", "http://127.0.0.1:1", "--scope", "s", "--offset", "1")

	if !listCmd.Flags().Changed("offset") {
		t.Fatal("precondition failed: --offset should be Changed immediately after being supplied")
	}

	resetCommandFlagState(t, listCmd)

	if listCmd.Flags().Changed("offset") {
		t.Error(`listCmd.Flags().Changed("offset") = true after resetCommandFlagState, want false`)
	}
}
