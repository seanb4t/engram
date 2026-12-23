// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"buf.build/go/protovalidate"
	"connectrpc.com/connect"
	"connectrpc.com/otelconnect"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/gen/go/engram/v1/engramv1connect"
	"github.com/seanb4t/engram/internal/auth"
	"github.com/seanb4t/engram/internal/migrate"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/surfaces"
)

// engramAPI implements the generated EngramServiceHandler. It reuses the same
// *deps (store + embedder) as the MCP handlers; the caller's Subject is resolved
// from the Connect request context by the interceptor (see connectauth.go).
type engramAPI struct {
	engramv1connect.UnimplementedEngramServiceHandler
	d *deps
}

// citationsToProto maps store-layer discovery citations to their proto
// counterpart. Returns nil (not an empty slice) for empty input so
// non-discovery memories round-trip with Citations == nil.
func citationsToProto(cs []store.Citation) []*engramv1.Citation {
	if len(cs) == 0 {
		return nil
	}
	out := make([]*engramv1.Citation, len(cs))
	for i, c := range cs {
		out[i] = &engramv1.Citation{Kind: c.Kind, Ref: c.Ref, Locator: c.Locator, Pin: c.Pin, Excerpt: c.Excerpt, UrlPin: urlPinToProto(c.URLPin)}
	}
	return out
}

func urlPinToProto(p *store.URLPin) *engramv1.UrlPin {
	if p == nil {
		return nil
	}
	return &engramv1.UrlPin{
		Ref: p.Ref, Etag: p.ETag, LastModified: p.LastModified, ContentHash: p.ContentHash, MediaClass: p.MediaClass,
		FetchedAt: timestamppb.New(p.FetchedAt), CheckedAt: timestamppb.New(p.CheckedAt),
	}
}

func memoryToProto(m store.Memory) *engramv1.Memory {
	// LastAccessedAt is nil for never-accessed records; leave the proto field
	// unset rather than emitting a year-1 (0001-01-01) Timestamp.
	var lastAccessed *timestamppb.Timestamp
	if m.LastAccessedAt != nil {
		lastAccessed = timestamppb.New(*m.LastAccessedAt)
	}
	// NotBefore/NotAfter/ArchivedAt are nil for the common case; leave the
	// proto field unset rather than emitting a year-1 (0001-01-01) Timestamp.
	// The store encodes NotBefore/NotAfter at whole-second granularity, so the
	// outward rounding applied on the write path makes read-side rounding a
	// no-op by construction; none is performed here.
	var notBefore *timestamppb.Timestamp
	if m.NotBefore != nil {
		notBefore = timestamppb.New(*m.NotBefore)
	}
	var notAfter *timestamppb.Timestamp
	if m.NotAfter != nil {
		notAfter = timestamppb.New(*m.NotAfter)
	}
	var archivedAt *timestamppb.Timestamp
	if m.ArchivedAt != nil {
		archivedAt = timestamppb.New(*m.ArchivedAt)
	}
	// SummaryEgressAt is a non-pointer time.Time; IsZero() is its emit-only-
	// if-set guard, mirroring the pointer guards above.
	var summaryEgressAt *timestamppb.Timestamp
	if !m.SummaryEgressAt.IsZero() {
		summaryEgressAt = timestamppb.New(m.SummaryEgressAt)
	}
	// Relevance is nil unless a Phase 4 RankHook ran and succeeded for this
	// hit (transient like Score); proto.Float64 copies the value rather
	// than aliasing the store's own pointer.
	var relevance *float64
	if m.Relevance != nil {
		relevance = proto.Float64(*m.Relevance)
	}
	return &engramv1.Memory{
		Id: m.ID, Content: m.Content, Scope: m.Scope,
		Repo: m.Repo, Workspace: m.Workspace, Worktree: m.Worktree, BaseDir: m.BaseDir,
		Source: m.Source, Category: m.Category, Tags: m.Tags,
		Actor: m.Actor, Owner: m.Owner, Visibility: m.Visibility,
		CreatedAt:      timestamppb.New(m.CreatedAt),
		Summary:        m.Summary,
		SummarySource:  string(m.SummarySource),
		Score:          m.Score,
		ShortId:        m.ShortID,
		AccessCount:    m.AccessCount,
		LastAccessedAt: lastAccessed,
		Kind:           m.Kind,
		Citations:      citationsToProto(m.Citations),
		SupersededBy:   m.SupersededBy,
		Supersedes:     m.Supersedes,
		NotBefore:      notBefore,
		NotAfter:       notAfter,
		ArchivedAt:     archivedAt,
		// SchemaVersion/SummaryModel are assigned UNCONDITIONALLY (D-14 §3):
		// protojson omits an unset optional field even with
		// EmitDefaultValues set, so a conditional assignment would drop the
		// key from every rendered JSON document for a zero-valued record.
		SchemaVersion:   proto.Uint32(uint32(m.SchemaVersion)),
		SummaryModel:    proto.String(m.SummaryModel),
		SummaryEgressAt: summaryEgressAt,
		Relevance:       relevance,
		DueNoticedKind:  optionalString(m.DueNoticedKind),
		DueNoticedAt:    optionalTimestamp(m.DueNoticedAt),
		DueAckKind:      optionalString(m.DueAckKind),
		DueAckAt:        optionalTimestamp(m.DueAckAt),
		DueDoneAt:       optionalTimestamp(m.DueDoneAt),
		Queries:         m.Queries,
		Providers:       m.Providers,
		Origin:          m.Origin,
		Notice:          m.Notice,
		StaleAt:         optionalTimestamp(m.StaleAt),
		StaleReason:     m.StaleReason,
		FormerScopes:    m.FormerScopes,
	}
}

// optionalString leaves the proto field unset for an empty string.
func optionalString(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

// optionalTimestamp leaves the proto field unset for a nil time.
func optionalTimestamp(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

func memoriesToProto(ms []store.Memory) []*engramv1.Memory {
	out := make([]*engramv1.Memory, len(ms))
	for i, m := range ms {
		out[i] = memoryToProto(m)
	}
	return out
}

// parseRFC3339 maps an optional RFC3339 string to a time.Time; empty → zero.
func parseRFC3339(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, s)
}

// parseConnectWindowBound parses an optional RFC3339 window bound at the
// Connect handler boundary (ListMemories/SearchMemories's created_after and
// created_before). On failure it builds the same classified *argError the
// MCP lane's inline closures build (04-04, RESEARCH rows 18-21) — field
// named, classMalformed, HintFormat, stating the RFC3339 requirement — and
// never carries the caller's raw string forward (D-12): a bare time.Parse
// error embeds it verbatim. The caller hands the result to connectError, the
// single mapper, rather than hand-wrapping a code here.
func parseConnectWindowBound(field, raw string) (time.Time, error) {
	t, err := parseRFC3339(raw)
	if err != nil {
		return time.Time{}, argErrf(classMalformed, HintFormat, field, "%s must be RFC3339", field)
	}
	return t, nil
}

// shapeProtoMemories mirrors the MCP recall contract over the Connect wire: when
// not full, clear Content and surface a summary-or-truncation so default callers
// pay summary-sized payloads. Callers opt into full content with full=true.
//
// Citations and Kind are ALSO cleared in the non-full branch (D-07): MCP's
// recallView (summary.go) already omits them from the compact view for free
// by being a hand-written allow-list struct with no citations field, but this
// shaper starts from the complete memoryToProto message and must clear them
// explicitly, or a curated memory carrying up to 50 citations with 16 KiB
// excerpts each would ride the default (compact) Connect response and defeat
// the token budget this view exists to protect.
func shapeProtoMemories(ms []store.Memory, full bool, maxChars int) []*engramv1.Memory {
	out := make([]*engramv1.Memory, len(ms))
	for i, m := range ms {
		pb := memoryToProto(m)
		if !full {
			summary, _ := summaryOrTruncation(m, maxChars)
			pb.Content = ""
			pb.Summary = summary
			pb.Citations = nil
			pb.Kind = ""
		}
		out[i] = pb
	}
	return out
}

// ListScopes is the ONE documented D-07 exception: no MCP-side
// deps.listScopes counterpart exists (read-only scope-count listing —
// research OQ2), so this handler still calls a.d.st.ListScopes directly.
func (a *engramAPI) ListScopes(ctx context.Context, _ *connect.Request[engramv1.ListScopesRequest]) (*connect.Response[engramv1.ListScopesResponse], error) {
	subj, err := subjectFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	scopes, approx, err := a.d.st.ListScopes(ctx, subj)
	if err != nil {
		return nil, connectError(ctx, err)
	}
	resp := &engramv1.ListScopesResponse{Approximate: approx}
	for _, sc := range scopes {
		resp.Scopes = append(resp.Scopes, &engramv1.ScopeCount{Scope: sc.Scope, Count: sc.Count})
	}
	return connect.NewResponse(resp), nil
}

// MigrateStatus is a whole-collection read RPC (07-06, D-06): any
// AUTHENTICATED caller receives the SAME schema-version histogram
// Store.MigrateStatus computes, with NO owner filter — "will running engram
// migrate do work?" is a whole-collection property, and an owner-scoped
// histogram could read zero while a large legacy backlog exists. Mirrors
// ListScopes' shape exactly: subjectFromConnectContext for the auth check
// (the resolved subject is discarded — no Subject parameter is passed to
// the store), connectError(ctx, err) for the single failure mapper. This is
// the same "any authenticated caller, no owner filter" reasoning
// ListScopes already uses; an admin-only gate is NOT substituted here
// because internal/authz/entities.go deliberately omits roles from the
// principal entity (reserved for a later milestone).
func (a *engramAPI) MigrateStatus(ctx context.Context, _ *connect.Request[engramv1.MigrateStatusRequest]) (*connect.Response[engramv1.MigrateStatusResponse], error) {
	if _, err := subjectFromConnectContext(ctx); err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	status, err := a.d.st.MigrateStatus(ctx)
	if err != nil {
		return nil, connectError(ctx, err)
	}
	resp := &engramv1.MigrateStatusResponse{
		Absent:         status.Absent,
		FutureTotal:    status.FutureTotal,
		Total:          status.Total,
		CurrentVersion: int32(migrate.CurrentVersion),
		Pending:        status.Pending(),
	}
	for _, b := range status.Buckets {
		resp.Buckets = append(resp.Buckets, &engramv1.SchemaVersionBucket{Version: int32(b.Version), Count: b.Count})
	}
	for _, b := range status.Future {
		resp.Future = append(resp.Future, &engramv1.SchemaVersionBucket{Version: int32(b.Version), Count: b.Count})
	}
	return connect.NewResponse(resp), nil
}

// ListMemories is rewired onto the 17-06 typed core deps.listMemory (D-07):
// every Connect field (offset/categories/visibility/exact total/cursor/
// cursor_mode/tags/created window) survives, and Limit is passed through
// UNCHANGED — 0 resolves to the maximum, 1000 (04-CONTEXT.md D-01; see
// store.MaxRecallLimit), NOT silently capped to 20 (round-4 finding-7; 17-06
// removed the shared Limit==0->20 default from the core, so no lane may
// re-introduce it here). created_after/before are
// parsed to time.Time AT THIS BOUNDARY, building the classified *argError the
// MCP lane builds, and handed to connectError (D-11) so the failure CLASS —
// not a hand-wrapped code — selects the Connect code. Hand-wrapping
// connect.CodeInvalidArgument at a boundary check like this one is exactly
// what would override that class and silently defeat D-11: connectError is
// the single mapper for every rejection in this handler, with no exception.
func (a *engramAPI) ListMemories(ctx context.Context, req *connect.Request[engramv1.ListMemoriesRequest]) (*connect.Response[engramv1.ListMemoriesResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	after, err := parseConnectWindowBound("created_after", req.Msg.CreatedAfter)
	if err != nil {
		return nil, connectError(ctx, err)
	}
	before, err := parseConnectWindowBound("created_before", req.Msg.CreatedBefore)
	if err != nil {
		return nil, connectError(ctx, err)
	}
	// Enforce the cursor_mode/offset mutual exclusion (documented on the proto
	// field) at the handler, alongside the created_after/before validation
	// above. store.List also rejects this, but a fail-fast guard keeps the
	// wire contract self-evident at its boundary. This is a RELATIONAL
	// rejection between two individually-valid fields (D-11/D-20), so it
	// names BOTH fields and classifies as classPrecondition ->
	// CodeFailedPrecondition, not CodeInvalidArgument — the one Connect-native
	// check with no tools.go MCP counterpart to inherit from, since MCP's
	// listArgs carries no offset field at all.
	if req.Msg.CursorMode && req.Msg.Offset > 0 {
		rule, _ := surfaces.RuleByID(surfaces.RulePagingMutuallyExclusive)
		return nil, connectError(ctx, conditionalErrf(classPrecondition, rule))
	}
	// D-04: read cross_spine EXPLICITLY. Unlike SearchDiscoveries
	// (connectapi.go, below), this handler never maps Scope == "" to
	// cross-spine — memories have no pre-typed-core contract to preserve, and
	// inferring it would silently widen every existing empty-scope Connect
	// call from "returns nothing" to "returns everything readable". This
	// boundary call to effectiveSearchScope is a fail-fast duplicate of the
	// same guard deps.listMemory carries — effectiveSearchScope already
	// returns a classified *argError (04-04), so it is simply handed to
	// connectError like everything else in this handler.
	if _, err := effectiveSearchScope(req.Msg.Scope, req.Msg.CrossSpine); err != nil {
		return nil, connectError(ctx, err)
	}
	res, err := a.d.listMemory(ctx, c, coreListRequest{
		Scope:         req.Msg.Scope,
		Limit:         req.Msg.Limit, // 0 resolves to the maximum, 1000 (D-01) — no 20-default re-introduced here (round-4 finding-7)
		Offset:        req.Msg.Offset,
		Categories:    req.Msg.Categories,
		Visibility:    req.Msg.Visibility,
		Tags:          req.Msg.Tags,
		CreatedAfter:  after,
		CreatedBefore: before,
		Cursor:        req.Msg.PageToken,
		// CursorMode is the explicit opt-in (engram-3hp9): a pure-Connect client
		// sets cursor_mode=true to bootstrap cursor paging on the tokenless first
		// page. PageToken != "" keeps resume working whether or not the flag is
		// re-sent. Default (both false) stays offset-for-UI (ADR engram-1frj).
		CursorMode:        req.Msg.CursorMode || req.Msg.PageToken != "",
		CrossSpine:        req.Msg.CrossSpine,
		IncludeArchived:   req.Msg.IncludeArchived,
		IncludeSuperseded: req.Msg.IncludeSuperseded,
		IncludeScheduled:  req.Msg.IncludeScheduled,
		// 04-05: the store must fetch what shapeProtoMemories(req.Msg.Full,
		// ...) below is about to render — req.Msg.Full alone no longer
		// suffices once the store's own default fetch is summary-shaped.
		Full:         req.Msg.Full,
		FormerScopes: req.Msg.FormerScopes,
	})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	// (*deps).searchedScopes is the same helper both MCP closures call, so the
	// two lanes cannot report different spans for the same query. On a
	// scope-confined call it returns the zero-value scopeCoverage, which
	// proto3 serializes as absent — no explicit omission branch needed for
	// the D-14 byte-identical guarantee. It carries no error (D-06): the
	// coverage-unknown case (D-01) is a value, not a failure, so res.Memories
	// (already computed above) is never discarded here.
	cov := a.d.searchedScopes(ctx, c, req.Msg.CrossSpine)
	// approximate (field 3) is deprecated and always false since totals became
	// exact (Count). It is deliberately NOT assigned here: false is the proto3
	// zero value for a non-optional bool, so omitting the assignment is
	// byte-identical on the wire while keeping this handler free of any
	// reference to the deprecated field (staticcheck SA1019).
	return connect.NewResponse(&engramv1.ListMemoriesResponse{
		Memories:         shapeProtoMemories(res.Memories, req.Msg.Full, a.d.summaryMaxChars),
		Total:            res.Total,
		NextPageToken:    res.NextToken,
		SearchedScopes:   cov.Scopes,
		ScopesTruncated:  cov.Truncated,
		ScopesUnknown:    cov.Unknown,
		RecallGateHidden: res.Hidden.toProto(),
	}), nil
}

// SearchMemories is rewired onto the 17-06 typed core deps.searchMemory
// (D-07). The Connect k=20 default is applied HERE, before the call —
// deps.searchMemory carries no internal default. The handler no longer
// embeds the query itself (round-5 MED, grok): deps.searchMemory embeds the
// query internally, so a handler-local embed step would double-embed.
func (a *engramAPI) SearchMemories(ctx context.Context, req *connect.Request[engramv1.SearchMemoriesRequest]) (*connect.Response[engramv1.SearchMemoriesResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	k := req.Msg.K
	if k == 0 {
		k = 20
	}
	after, err := parseConnectWindowBound("created_after", req.Msg.CreatedAfter)
	if err != nil {
		return nil, connectError(ctx, err)
	}
	before, err := parseConnectWindowBound("created_before", req.Msg.CreatedBefore)
	if err != nil {
		return nil, connectError(ctx, err)
	}
	// D-04: read cross_spine EXPLICITLY, never inferred from Scope == "" —
	// see the identical note on ListMemories above and the SearchDiscoveries
	// comment below for what this handler deliberately does NOT copy. The
	// boundary call to effectiveSearchScope is a fail-fast duplicate of the
	// same guard deps.searchMemory carries — it already returns a classified
	// *argError (04-04), handed to connectError like everything else here.
	if _, err := effectiveSearchScope(req.Msg.Scope, req.Msg.CrossSpine); err != nil {
		return nil, connectError(ctx, err)
	}
	res, err := a.d.searchMemory(ctx, c, coreSearchRequest{
		Scope: req.Msg.Scope, Query: req.Msg.Query, K: k, Tags: req.Msg.Tags,
		CreatedAfter: after, CreatedBefore: before, Categories: req.Msg.Categories,
		CrossSpine:        req.Msg.CrossSpine,
		IncludeArchived:   req.Msg.IncludeArchived,
		IncludeSuperseded: req.Msg.IncludeSuperseded,
		IncludeScheduled:  req.Msg.IncludeScheduled,
	})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	// Same helper the MCP closures use — see the identical note on
	// ListMemories; the zero-value scopeCoverage on a scope-confined call
	// serializes as absent with no explicit omission branch needed (D-14),
	// and carries no error (D-06) so res.Memories (already computed above) is
	// never discarded here.
	cov := a.d.searchedScopes(ctx, c, req.Msg.CrossSpine)
	return connect.NewResponse(&engramv1.SearchMemoriesResponse{
		Memories:         shapeProtoMemories(res.Memories, req.Msg.Full, a.d.summaryMaxChars),
		SearchedScopes:   cov.Scopes,
		ScopesTruncated:  cov.Truncated,
		ScopesUnknown:    cov.Unknown,
		RecallGateHidden: res.Hidden.toProto(),
	}), nil
}

// GetMemory is rewired onto deps.getMemory (D-07); the ErrNotFound
// original-input re-wrap already lives inside deps.getMemory, so the handler
// does not duplicate it (D-11). deps.getMemory is now the SOLE
// usage-enqueue point (tools.go:1000-1003) — the handler-level enqueue call
// this method used to make is REMOVED so AccessCount increments exactly
// once per Connect get, not twice (round-4 MED, consensus Codex+grok).
func (a *engramAPI) GetMemory(ctx context.Context, req *connect.Request[engramv1.GetMemoryRequest]) (*connect.Response[engramv1.GetMemoryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	m, err := a.d.getMemory(ctx, c, idArgs{ID: req.Msg.GetId()})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(&engramv1.GetMemoryResponse{Memory: memoryToProto(m)}), nil
}

// SearchDiscoveries is rewired onto deps.searchDiscovery (D-07). Two
// adaptations preserve today's Connect contract across the rewire (round-4
// HIGH-3, finding 7): an EMPTY request scope maps to CrossSpine=true (while
// preserving any non-empty caller Scope) so an empty Connect scope still
// spans ALL discovery scopes — deps.searchDiscovery's effectiveDiscoveryScope
// rejects an empty scope unless CrossSpine=true, whereas the old direct
// Store.SearchDiscovery call treated empty as "all" implicitly; and the
// Connect k=20 default is applied HERE, before the call — deps.
// searchDiscovery's internal default (8) is MCP-lane only. The handler no
// longer embeds the query itself (round-5 MED, grok): deps.searchDiscovery
// embeds the query internally, so a handler-local embed step would
// double-embed.
//
// DELIBERATE DIVERGENCE (D-04, phase 03-04): the `req.Msg.Scope == ""`
// inference immediately below is NOT a pattern to copy onto SearchMemories or
// ListMemories. It exists only to preserve a Connect contract that predates
// the typed core (see the round-4 HIGH-3 note above); memories have no such
// contract, and inferring it there would silently widen every existing
// empty-scope Connect call from "returns nothing" to "returns everything
// readable" — a behavior change no caller opted into. SearchMemories and
// ListMemories read an explicit `cross_spine` proto field instead, and
// TestConnectCrossSpineNotInferred pins that asymmetry as intentional. Do not
// "fix" this inconsistency by making the three handlers agree.
func (a *engramAPI) SearchDiscoveries(ctx context.Context, req *connect.Request[engramv1.SearchDiscoveriesRequest]) (*connect.Response[engramv1.SearchDiscoveriesResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	// A query search keeps the Connect default of 20. A URL lookup takes the
	// default of the core, 8, as the MCP lane does.
	k := req.Msg.K
	if k == 0 && req.Msg.Url == "" {
		k = 20
	}
	ms, err := a.d.searchDiscovery(ctx, c, searchDiscoveryArgs{
		Query:      req.Msg.Query,
		URL:        req.Msg.Url,
		Scope:      req.Msg.Scope,
		K:          k,
		CrossSpine: req.Msg.Scope == "",
	})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(&engramv1.SearchDiscoveriesResponse{Discoveries: memoriesToProto(ms)}), nil
}

// The write Connect RPCs below are thin adapters (SC2): resolve the caller
// via callerFromConnectContext, convert the proto request to args via the
// 17-03 protoconv layer, call the SAME deps.* method the MCP tool calls, map
// the result via protoconv, and map any error via the single connectError
// mapper (D-11) — never the store directly, never a hand-rolled per-handler
// error mapping, never an ownership comparison (DEC-cgb). The original six
// (StoreMemory..ScheduleMemory) plus milestone 2026-09-25.01 Phase 3's
// ArchiveMemory/RestoreMemory/SupersedeMemory all follow this shape.

func (a *engramAPI) StoreMemory(ctx context.Context, req *connect.Request[engramv1.StoreMemoryRequest]) (*connect.Response[engramv1.StoreMemoryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	id, shortID, err := a.d.storeMemory(ctx, c, storeMemoryRequestToArgs(req.Msg))
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(idsToStoreMemoryResponse(id, shortID)), nil
}

func (a *engramAPI) StoreDiscovery(ctx context.Context, req *connect.Request[engramv1.StoreDiscoveryRequest]) (*connect.Response[engramv1.StoreDiscoveryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	id, shortID, err := a.d.storeDiscovery(ctx, c, storeDiscoveryRequestToArgs(req.Msg))
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(idsToStoreDiscoveryResponse(id, shortID)), nil
}

// FetchSource is the fetch_source MCP tool's Connect lane. It delegates to
// the same deps.fetchSource core, so the off answer, the failure classes, the
// external mark and every field=/hint= rejection match on both lanes. It is a
// CSRF-gated call, because a cross-site request must not start an outbound
// request.
func (a *engramAPI) FetchSource(ctx context.Context, req *connect.Request[engramv1.FetchSourceRequest]) (*connect.Response[engramv1.FetchSourceResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	res, err := a.d.fetchSource(ctx, c, fetchSourceArgs{URL: req.Msg.GetUrl(), Question: req.Msg.GetQuestion()})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(fetchResultToResponse(res)), nil
}

// ListFetchHosts names the sites that FetchSource can read. It starts no
// outbound request, so it needs no CSRF token. The mod of the Claude Code plugin reads it
// through the CLI, so no MCP tool exists.
func (a *engramAPI) ListFetchHosts(ctx context.Context, _ *connect.Request[engramv1.ListFetchHostsRequest]) (*connect.Response[engramv1.ListFetchHostsResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	enabled, hosts := a.d.fetchHosts(ctx, c)
	return connect.NewResponse(&engramv1.ListFetchHostsResponse{Enabled: enabled, Hosts: hosts}), nil
}

func fetchResultToResponse(r fetchSourceResult) *engramv1.FetchSourceResponse {
	out := &engramv1.FetchSourceResponse{
		Enabled: r.Enabled, Answer: r.Answer, Origin: r.Origin, Notice: r.Notice,
		Truncated: r.Truncated, Failure: r.Failure, Receipt: r.Receipt,
	}
	if s := r.Source; s != nil {
		out.Source = &engramv1.FetchedSource{
			Url: s.URL, FinalUrl: s.FinalURL, Status: int32(s.Status), MediaClass: s.MediaClass,
			Etag: s.ETag, LastModified: s.LastModified, ContentHash: s.ContentHash, FetchedAt: s.FetchedAt,
			TextChars: int32(s.TextChars),
		}
	}
	return out
}

// StoreRule (change cli-parity) is the store_rule MCP tool's Connect lane:
// the same thin-adapter shape as StoreDiscovery, delegating to the SAME
// deps.storeRule core, so the tier-derived visibility, the short_id
// preservation on replace, the not-found collapse for a non-owned id and
// every field=/hint= rejection are identical on both lanes.
func (a *engramAPI) StoreRule(ctx context.Context, req *connect.Request[engramv1.StoreRuleRequest]) (*connect.Response[engramv1.StoreRuleResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	id, shortID, err := a.d.storeRule(ctx, c, storeRuleRequestToArgs(req.Msg))
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(idsToStoreRuleResponse(id, shortID)), nil
}

// UpdateMemory maps the returned mutationResult{ID, ShortID} into the response
// WITHOUT a re-fetch — deps.updateMemory already resolved the canonical id/
// short_id from the fetched record (17-REVIEWS.md response-conversion finding).
func (a *engramAPI) UpdateMemory(ctx context.Context, req *connect.Request[engramv1.UpdateMemoryRequest]) (*connect.Response[engramv1.UpdateMemoryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	// MCP has no mask: an empty add_queries there is simply absent. On
	// Connect the mask names the path, so an empty list is a mistake, not a
	// no-op that would skip the discovery-only rule.
	if slices.Contains(req.Msg.GetUpdateMask().GetPaths(), "add_queries") && len(req.Msg.GetAddQueries()) == 0 {
		return nil, connectError(ctx, argErrf(classMalformed, HintRequired, "add_queries", "add_queries is in update_mask, so it needs at least one query"))
	}
	res, err := a.d.updateMemory(ctx, c, updateMemoryRequestToArgs(req.Msg))
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(mutationResultToUpdateMemoryResponse(res)), nil
}

func (a *engramAPI) DeleteMemory(ctx context.Context, req *connect.Request[engramv1.DeleteMemoryRequest]) (*connect.Response[engramv1.DeleteMemoryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	if err := a.d.deleteMemory(ctx, c, idArgs{ID: req.Msg.GetId()}); err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(&engramv1.DeleteMemoryResponse{}), nil
}

// SetVisibility maps the returned mutationResult{ID, ShortID} into the
// response WITHOUT a re-fetch, mirroring UpdateMemory.
func (a *engramAPI) SetVisibility(ctx context.Context, req *connect.Request[engramv1.SetVisibilityRequest]) (*connect.Response[engramv1.SetVisibilityResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	res, err := a.d.setVisibility(ctx, c, setVisibilityRequestToArgs(req.Msg))
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(mutationResultToSetVisibilityResponse(res)), nil
}

func (a *engramAPI) ScheduleMemory(ctx context.Context, req *connect.Request[engramv1.ScheduleMemoryRequest]) (*connect.Response[engramv1.ScheduleMemoryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	id, shortID, err := a.d.scheduleMemory(ctx, c, scheduleMemoryRequestToArgs(req.Msg))
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(idsToScheduleMemoryResponse(id, shortID)), nil
}

// ArchiveMemory/RestoreMemory (milestone 2026-09-25.01 Phase 3, D-06/D-07)
// follow the same thin-adapter shape as the six write RPCs above: resolve
// the caller, call the SAME deps.* batch core the archive_memory/
// restore_memory MCP tools call (Task 3), map the result via protoconv, map
// any error via connectError. A per-id not_found row is never an error path
// (Pitfall 1) — only a shape violation (empty list, over-cap list, malformed
// entry) reaches connectError here.

func (a *engramAPI) ArchiveMemory(ctx context.Context, req *connect.Request[engramv1.ArchiveMemoryRequest]) (*connect.Response[engramv1.ArchiveMemoryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	rs, err := a.d.archiveMemory(ctx, c, archiveArgs{IDs: req.Msg.GetIds()})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(&engramv1.ArchiveMemoryResponse{Results: archiveResultsToProto(rs)}), nil
}

func (a *engramAPI) RestoreMemory(ctx context.Context, req *connect.Request[engramv1.RestoreMemoryRequest]) (*connect.Response[engramv1.RestoreMemoryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	rs, err := a.d.restoreMemory(ctx, c, archiveArgs{IDs: req.Msg.GetIds()})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(&engramv1.RestoreMemoryResponse{Results: archiveResultsToProto(rs)}), nil
}

// SupersedeMemory (milestone 2026-09-25.01 Phase 3 plan 03-02, D-08/D-09)
// follows the same thin-adapter shape as the other write RPCs: resolve the
// caller, call the SAME deps.supersede dispatch the supersede_memory MCP
// tool calls (through d.supersede, never d.supersedeMemory/
// d.validateSupersede directly, so validate_only can never reach the real
// write on this lane either), map the result via protoconv, map any error
// via connectError.
func (a *engramAPI) SupersedeMemory(ctx context.Context, req *connect.Request[engramv1.SupersedeMemoryRequest]) (*connect.Response[engramv1.SupersedeMemoryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	out, err := a.d.supersede(ctx, c, supersedeMemoryRequestToArgs(req.Msg))
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(supersedeOutcomeToResponse(out, a.d.summaryMaxChars)), nil
}

// ListScheduled (plan 03-03, D-11) delegates to the SAME d.listScheduled
// core the list_scheduled MCP tool calls, mapping the request via
// listScheduledRequestToArgs and any error via connectError — the same
// thin-adapter shape as every other RPC in this file. Coverage comes from
// the one searchedScopes helper every cross-spine surface uses, exactly like
// ListMemories above. Records are returned in full (no full/summary knob —
// no surface exposes one for this method, 04-RESEARCH.md Pitfall 6).
func (a *engramAPI) ListScheduled(ctx context.Context, req *connect.Request[engramv1.ListScheduledRequest]) (*connect.Response[engramv1.ListScheduledResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	res, err := a.d.listScheduled(ctx, c, listScheduledRequestToArgs(req.Msg))
	if err != nil {
		return nil, connectError(ctx, err)
	}
	cov := a.d.searchedScopes(ctx, c, req.Msg.GetCrossSpine())
	return connect.NewResponse(&engramv1.ListScheduledResponse{
		Memories:        memoriesToProto(res.Memories),
		NextPageToken:   res.NextCursor,
		SearchedScopes:  cov.Scopes,
		ScopesTruncated: cov.Truncated,
		ScopesUnknown:   cov.Unknown,
	}), nil
}

// ListDue and MarkDue (server-worker-due-detection) call the SAME
// d.listDue and d.markDue cores as the list_due and mark_due MCP tools, so
// both lanes return the same records, outcomes and rejections.
func (a *engramAPI) ListDue(ctx context.Context, req *connect.Request[engramv1.ListDueRequest]) (*connect.Response[engramv1.ListDueResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	res, err := a.d.listDue(ctx, c, listDueRequestToArgs(req.Msg))
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(&engramv1.ListDueResponse{Records: dueRecordsToProto(res.Records), NextPageToken: res.NextCursor}), nil
}

func (a *engramAPI) MarkDue(ctx context.Context, req *connect.Request[engramv1.MarkDueRequest]) (*connect.Response[engramv1.MarkDueResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	rs, err := a.d.markDue(ctx, c, markDueArgs{IDs: req.Msg.GetIds(), Action: req.Msg.GetAction(), Until: req.Msg.GetUntil()})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	out := make([]*engramv1.MarkDueResult, 0, len(rs))
	for _, r := range rs {
		out = append(out, &engramv1.MarkDueResult{Requested: r.Requested, Id: r.ID, Outcome: r.Outcome})
	}
	return connect.NewResponse(&engramv1.MarkDueResponse{Results: out}), nil
}

// ListRules (plan 03-04, D-10) delegates to the SAME d.listRuleRecords core
// the list_rules MCP tool calls, mapping the request via
// listRulesRequestToArgs and any error via connectError — the same
// thin-adapter shape as every other RPC in this file. Coverage comes from
// the SAME searchedScopes helper every cross-spine surface uses, filtered to
// rule:* scopes by ruleScopeCoverage (T-03-18: never a raw searchedScopes
// call on this RPC). Rules are shaped through shapeProtoMemories exactly
// like ListMemories, so args.Full governs the compact-vs-full projection on
// this lane too.
func (a *engramAPI) ListRules(ctx context.Context, req *connect.Request[engramv1.ListRulesRequest]) (*connect.Response[engramv1.ListRulesResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	args := listRulesRequestToArgs(req.Msg)
	rules, advisory, err := a.d.listRuleRecords(ctx, c, args)
	if err != nil {
		return nil, connectError(ctx, err)
	}
	allScopes := len(args.Scopes) == 0
	cov := a.d.ruleScopeCoverage(ctx, c, allScopes)
	return connect.NewResponse(&engramv1.ListRulesResponse{
		Rules:           shapeProtoMemories(rules, args.Full, a.d.summaryMaxChars),
		Advisory:        advisory,
		SearchedScopes:  cov.Scopes,
		ScopesTruncated: cov.Truncated,
		ScopesUnknown:   cov.Unknown,
	}), nil
}

// RelatedMemories (plan 03-05, RPC-04) delegates to the SAME
// d.relatedMemories core the related_memories MCP tool calls, mapping the
// request fields directly and any error via connectError — the same thin-
// adapter shape as every other RPC in this file. The response is shaped
// through relatedResultToProto, which composes shapeProtoMemories exactly
// like every other read RPC, so req.Msg.GetFull() governs the compact-vs-
// full projection on this lane too (D-13).
func (a *engramAPI) RelatedMemories(ctx context.Context, req *connect.Request[engramv1.RelatedMemoriesRequest]) (*connect.Response[engramv1.RelatedMemoriesResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	res, err := a.d.relatedMemories(ctx, c, relatedArgs{ID: req.Msg.GetId(), K: req.Msg.GetK(), Full: req.Msg.GetFull()})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(relatedResultToProto(res, req.Msg.GetFull(), a.d.summaryMaxChars)), nil
}

// ListTags (plan 03-06, RPC-04) delegates to the SAME a.d.listTags core the
// list_tags MCP tool calls, mapping the request fields directly and any
// error via connectError — the same thin-adapter shape as every other RPC
// in this file.
func (a *engramAPI) ListTags(ctx context.Context, req *connect.Request[engramv1.ListTagsRequest]) (*connect.Response[engramv1.ListTagsResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	ts, more, err := a.d.listTags(ctx, c, listTagsArgs{Scope: req.Msg.GetScope(), Limit: req.Msg.GetLimit()})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(&engramv1.ListTagsResponse{Tags: tagCountsToProto(ts), More: more}), nil
}

// UnderstandQuery is Connect-only by design (milestone 2026-09-25.01 Phase 6
// D-02): suggestion chips are a console affordance and a second lane would
// be another path sending query text to the provider, so no MCP tool or CLI
// verb exists.
func (a *engramAPI) UnderstandQuery(ctx context.Context, req *connect.Request[engramv1.UnderstandQueryRequest]) (*connect.Response[engramv1.UnderstandQueryResponse], error) {
	c, err := callerFromConnectContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	m := req.Msg
	r, err := a.d.understandQuery(ctx, c, understandArgs{
		Query:         m.GetQuery(),
		Scope:         m.GetScope(),
		CrossSpine:    m.GetCrossSpine(),
		Categories:    m.GetCategories(),
		Tags:          m.GetTags(),
		CreatedAfter:  m.GetCreatedAfter(),
		CreatedBefore: m.GetCreatedBefore(),
	})
	if err != nil {
		return nil, connectError(ctx, err)
	}
	return connect.NewResponse(understandResultToProto(r)), nil
}

// connectResolver supplies the per-request identity TokenInfo for the
// Connect lane, plus WHICH credential family authenticated it (auth.Lane,
// D-07). NewConnectResolver composes the bearer half and the webauth
// cookie/OIDC half (passed in by the caller, serve.go); the lane it returns
// is decided exclusively by which half actually succeeded, never by a
// second read of the request (D-02). A nil resolver means Connect is NOT
// mounted at all (R1): mountConnect returns immediately without registering
// any handler.
type connectResolver func(context.Context, connect.AnyRequest) (*mcpauth.TokenInfo, auth.Lane, error)

func (d *deps) mountConnect(mux *http.ServeMux, resolve connectResolver, csrfVerify func(owner, token string) bool, reseal resealFunc) error {
	if resolve == nil {
		return nil // R1: no resolver => UI disabled => Connect not mounted at all.
	}
	otelIc, err := otelconnect.NewInterceptor()
	if err != nil {
		return fmt.Errorf("otelconnect interceptor: %w", err)
	}
	if err := d.ensureReceiptSigner(); err != nil {
		return err
	}
	validator, err := protovalidate.New()
	if err != nil {
		return fmt.Errorf("protovalidate.New: %w", err)
	}
	path, h := engramv1connect.NewEngramServiceHandler(
		&engramAPI{d: d},
		// Order: otel outermost (spans cover auth + logging), then access-log,
		// then the subject interceptor that resolves identity (401), then the
		// CSRF double-submit token interceptor (PermissionDenied, write-only,
		// D-02), then the validate interceptor (400) — auth must run before
		// CSRF and CSRF before validation (D-10/D-02) so neither an
		// unauthenticated nor a CSRF-forged caller ever sees field-level
		// request detail. The reseal interceptor runs LAST/innermost, after
		// validate: it wraps the handler itself, so it only ever touches a
		// fully-authorized, valid, successful response (D-04) and — unlike
		// every interceptor above it — is NOT procedure-gated: it re-seals
		// both read and write responses (D-03).
		connect.WithInterceptors(
			otelIc,
			newConnectAccessLogInterceptor(slog.Default()),
			newConnectSubjectInterceptor(resolve),
			newConnectCSRFInterceptor(csrfVerify),
			newConnectValidateInterceptor(validator),
			newConnectResealInterceptor(reseal),
		),
	)
	mux.Handle(path, h)
	return nil
}
