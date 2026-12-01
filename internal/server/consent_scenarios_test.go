// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/seanb4t/engram/internal/store"
)

const (
	protocolLegacy  = "2025-11-25"
	protocolCurrent = "2026-07-28"
)

var consentProtocols = []string{protocolCurrent, protocolLegacy}

// consentEnv is one MCP server over a real store, served the way production
// routes it: stateless for the current protocol, stateful for a legacy one. A
// request's bearer token is its owner.
type consentEnv struct {
	st    *store.Store
	d     *deps
	scope string
	urls  map[string]string
	// server is the MCP server behind urls, for in-memory connections.
	server *mcp.Server
	clock  atomic.Pointer[time.Time]
}

func newConsentEnv(t *testing.T) *consentEnv {
	t.Helper()
	d, st := testDepsWithStore(t)
	d.summaryMaxChars = 280
	e := &consentEnv{st: st, d: d, scope: "consent-test:" + uuid.NewString(), urls: map[string]string{}}
	start := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	e.clock.Store(&start)
	signer, err := newConsentSigner(nil, func() time.Time { return *e.clock.Load() })
	if err != nil {
		t.Fatalf("newConsentSigner: %v", err)
	}
	d.consent = signer

	server := mcp.NewServer(&mcp.Implementation{Name: "engram-test", Version: "test"}, nil)
	if err := registerTools(server, d); err != nil {
		t.Fatalf("registerTools: %v", err)
	}
	e.server = server
	getServer := func(*http.Request) *mcp.Server { return server }
	verify := func(_ context.Context, token string, _ *http.Request) (*mcpauth.TokenInfo, error) {
		return &mcpauth.TokenInfo{Expiration: time.Now().Add(time.Hour), UserID: token, Extra: map[string]any{"owner_claim": token}}, nil
	}
	for version, opts := range map[string]*mcp.StreamableHTTPOptions{protocolCurrent: {Stateless: true}, protocolLegacy: {}} {
		srv := httptest.NewServer(mcpauth.RequireBearerToken(verify, nil)(mcp.NewStreamableHTTPHandler(getServer, opts)))
		t.Cleanup(srv.Close)
		e.urls[version] = srv.URL
	}
	t.Cleanup(func() {
		for _, owner := range []string{"alice", "bob"} {
			cleanupErr(t, "DeleteAll "+e.scope, st.DeleteAll(context.Background(), e.scope, store.Authenticated(owner)))
		}
	})
	return e
}

func (e *consentEnv) advance(d time.Duration) {
	next := e.clock.Load().Add(d)
	e.clock.Store(&next)
}

type seedOpts struct {
	owner    string
	shared   bool
	archived bool
}

func (e *consentEnv) seed(t *testing.T, o seedOpts) store.Memory {
	t.Helper()
	ctx := context.Background()
	short, err := e.st.MintShortID(ctx, nil)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	m := store.Memory{
		ID: uuid.NewString(), ShortID: short, Scope: e.scope, Owner: o.owner, Content: "content",
		Summary: "summary of " + short, Visibility: "private", CreatedAt: time.Now().UTC(),
	}
	if o.shared {
		m.Visibility = "shared"
	}
	if o.archived {
		at := time.Now().UTC()
		m.ArchivedAt = &at
	}
	if err := e.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return m
}

// state reads a record by id, so recall-hidden records count.
func (e *consentEnv) state(t *testing.T, m store.Memory) string {
	t.Helper()
	got, err := e.st.Get(context.Background(), m.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return "deleted"
	case err != nil:
		t.Errorf("get %s: %v", m.ID, err)
		return "unreadable"
	case got.ArchivedAt != nil:
		return "archived"
	}
	return "live"
}

func (e *consentEnv) wantStates(t *testing.T, want string, ms ...store.Memory) {
	t.Helper()
	for _, m := range ms {
		if got := e.state(t, m); got != want {
			t.Errorf("record %s is %s, want %s", m.ShortID, got, want)
		}
	}
}

// consentClient answers every form with action and records what it was asked.
type consentClient struct {
	cs     *mcp.ClientSession
	mu     sync.Mutex
	forms  []string
	action string
	// onAsk runs while the form is open, before the answer is returned.
	onAsk func()
}

func (c *consentClient) asked() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.forms...)
}

type bearerTransport string

func (b bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

// connect dials the server of version as owner. configure may change the
// client options, for example to drop or reshape the elicitation capability.
func (e *consentEnv) connect(t *testing.T, version, owner string, configure ...func(*mcp.ClientOptions)) *consentClient {
	t.Helper()
	c := &consentClient{action: "accept"}
	opts := &mcp.ClientOptions{ElicitationHandler: func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		c.mu.Lock()
		c.forms = append(c.forms, req.Params.Message)
		action, onAsk := c.action, c.onAsk
		c.mu.Unlock()
		if onAsk != nil {
			onAsk()
		}
		return &mcp.ElicitResult{Action: action}, nil
	}}
	for _, f := range configure {
		f(opts)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "engram-test-client", Version: "test"}, opts).Connect(ctx,
		&mcp.StreamableClientTransport{Endpoint: e.urls[version], HTTPClient: &http.Client{Transport: bearerTransport(owner)}, MaxRetries: -1},
		&mcp.ClientSessionOptions{ProtocolVersion: version})
	if err != nil {
		t.Fatalf("connect %s: %v", version, err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	if got := cs.InitializeResult().ProtocolVersion; got != version {
		t.Fatalf("negotiated %s, want %s", got, version)
	}
	c.cs = cs
	return c
}

func (c *consentClient) call(t *testing.T, params *mcp.CallToolParams) *mcp.CallToolResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := c.cs.CallTool(ctx, params)
	if err != nil {
		t.Fatalf("%s: %v", params.Name, err)
	}
	return res
}

func (c *consentClient) tool(t *testing.T, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	return c.call(t, &mcp.CallToolParams{Name: name, Arguments: args})
}

func resultText(res *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func wantOK(t *testing.T, res *mcp.CallToolResult) {
	t.Helper()
	if res.IsError || res.NeedsInput() {
		t.Fatalf("call did not complete: isError=%v needsInput=%v %s", res.IsError, res.NeedsInput(), resultText(res))
	}
}

func wantRefusal(t *testing.T, res *mcp.CallToolResult, field string) {
	t.Helper()
	want := "field=" + field + " hint=consent_declined"
	if !res.IsError || !strings.Contains(resultText(res), want) {
		t.Fatalf("result isError=%v %q, want an error containing %q", res.IsError, resultText(res), want)
	}
}

func results(t *testing.T, res *mcp.CallToolResult) []archiveResult {
	t.Helper()
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out struct {
		Results []archiveResult `json:"results"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal %s: %v", b, err)
	}
	return out.Results
}

func outcomes(t *testing.T, res *mcp.CallToolResult) []string {
	t.Helper()
	rs := results(t, res)
	words := make([]string, 0, len(rs))
	for _, r := range rs {
		words = append(words, r.Outcome)
	}
	return words
}

func ids(ms ...store.Memory) map[string]any {
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.ID)
	}
	return map[string]any{"ids": out}
}

func wantForms(t *testing.T, c *consentClient, n int) []string {
	t.Helper()
	forms := c.asked()
	if len(forms) != n {
		t.Fatalf("client saw %d forms, want %d: %q", len(forms), n, forms)
	}
	return forms
}

// gatedCall is one consent-gated tool over a freshly seeded target.
type gatedCall struct {
	tool, field   string
	seed          seedOpts
	args          func(e *consentEnv, m store.Memory) map[string]any
	before, after string
	// refused names the declining or cancelling spec scenario per action.
	refused map[string]string
	// several seeds a second target for the scenarios that name more than one.
	several bool
}

func gatedCalls() []gatedCall {
	byIDs := func(_ *consentEnv, m store.Memory) map[string]any { return ids(m) }
	return []gatedCall{
		{tool: "archive_memory", field: "ids", args: byIDs, before: "live", after: "archived", several: true, refused: map[string]string{"decline": "Declined archive"}},
		{tool: "restore_memory", field: "ids", seed: seedOpts{archived: true}, args: byIDs, before: "archived", after: "live", refused: map[string]string{"decline": "Declined restore_memory"}},
		{tool: "delete_memory", field: "id", args: func(_ *consentEnv, m store.Memory) map[string]any { return map[string]any{"id": m.ID} }, before: "live", after: "deleted", refused: map[string]string{"decline": "Declined delete_memory"}},
		{tool: "delete_all", field: "scope", args: func(e *consentEnv, _ store.Memory) map[string]any { return map[string]any{"scope": e.scope} }, before: "live", after: "deleted", several: true, refused: map[string]string{"cancel": "Cancelled delete_all"}},
	}
}

func TestConsent(t *testing.T) {
	for _, version := range consentProtocols {
		t.Run(version, func(t *testing.T) {
			for _, g := range gatedCalls() {
				t.Run(g.tool+" asks first", func(t *testing.T) {
					e := newConsentEnv(t)
					g.seed.owner = "alice"
					m := e.seed(t, g.seed)
					targets, args := []store.Memory{m}, g.args(e, m)
					if g.several {
						targets = append(targets, e.seed(t, g.seed))
						if g.field == "ids" {
							args = ids(targets...)
						}
					}
					c := e.connect(t, version, "alice")
					var open []string
					c.onAsk = func() {
						for _, target := range targets {
							open = append(open, e.state(t, target))
						}
					}
					wantOK(t, c.tool(t, g.tool, args))
					wantForms(t, c, 1)
					if want := slices.Repeat([]string{g.before}, len(targets)); !slices.Equal(open, want) {
						t.Errorf("states while the form was open = %v, want %v", open, want)
					}
					e.wantStates(t, g.after, targets...)
				})
				for _, action := range []string{"decline", "cancel"} {
					name := g.tool + " " + action + " changes nothing"
					if title := g.refused[action]; title != "" {
						name = title
					}
					t.Run(name, func(t *testing.T) {
						e := newConsentEnv(t)
						g.seed.owner = "alice"
						m := e.seed(t, g.seed)
						c := e.connect(t, version, "alice")
						c.action = action
						wantRefusal(t, c.tool(t, g.tool, g.args(e, m)), g.field)
						wantForms(t, c, 1)
						e.wantStates(t, g.before, m)
					})
				}
			}

			t.Run("Archive form lists only the caller's records that change", func(t *testing.T) {
				e := newConsentEnv(t)
				live := e.seed(t, seedOpts{owner: "alice"})
				archived := e.seed(t, seedOpts{owner: "alice", archived: true})
				foreign := e.seed(t, seedOpts{owner: "bob"})
				c := e.connect(t, version, "alice")
				res := c.tool(t, "archive_memory", ids(live, archived, foreign))
				wantOK(t, res)
				form := wantForms(t, c, 1)[0]
				if !strings.Contains(form, live.ShortID+": "+live.Summary) {
					t.Errorf("form lacks %s and its summary: %q", live.ShortID, form)
				}
				for _, m := range []store.Memory{archived, foreign} {
					if strings.Contains(form, m.ShortID) {
						t.Errorf("form names %s: %q", m.ShortID, form)
					}
				}
			})

			t.Run("Archive form leaves out another caller's shared record", func(t *testing.T) {
				e := newConsentEnv(t)
				own := e.seed(t, seedOpts{owner: "alice"})
				shared := e.seed(t, seedOpts{owner: "bob", shared: true})
				c := e.connect(t, version, "alice")
				wantOK(t, c.tool(t, "archive_memory", ids(own, shared)))
				form := wantForms(t, c, 1)[0]
				if strings.Contains(form, shared.ShortID) || strings.Contains(form, shared.Summary) {
					t.Errorf("form names another caller's shared record: %q", form)
				}
				e.wantStates(t, "live", shared)
			})

			t.Run("delete_all form names the scope", func(t *testing.T) {
				e := newConsentEnv(t)
				e.seed(t, seedOpts{owner: "alice"})
				c := e.connect(t, version, "alice")
				wantOK(t, c.tool(t, "delete_all", map[string]any{"scope": e.scope}))
				if form := wantForms(t, c, 1)[0]; !strings.Contains(form, e.scope) {
					t.Errorf("form lacks the scope: %q", form)
				}
			})

			t.Run("Accepted archive", func(t *testing.T) {
				e := newConsentEnv(t)
				a, b := e.seed(t, seedOpts{owner: "alice"}), e.seed(t, seedOpts{owner: "alice"})
				c := e.connect(t, version, "alice")
				res := c.tool(t, "archive_memory", ids(b, a))
				wantOK(t, res)
				want := []archiveResult{
					{Requested: b.ID, ID: b.ID, Outcome: outcomeArchived},
					{Requested: a.ID, ID: a.ID, Outcome: outcomeArchived},
				}
				if got := results(t, res); !slices.Equal(got, want) {
					t.Errorf("results = %+v, want the caller's order %+v", got, want)
				}
				e.wantStates(t, "archived", a, b)
			})

			t.Run("Accepted delete_all", func(t *testing.T) {
				e := newConsentEnv(t)
				own := e.seed(t, seedOpts{owner: "alice"})
				foreign := e.seed(t, seedOpts{owner: "bob"})
				c := e.connect(t, version, "alice")
				res := c.tool(t, "delete_all", map[string]any{"scope": e.scope})
				wantOK(t, res)
				if got := resultText(res); got != "scope cleared" {
					t.Errorf("result = %q", got)
				}
				e.wantStates(t, "deleted", own)
				e.wantStates(t, "live", foreign)
			})

			noForm := []struct {
				name, tool string
				seed       seedOpts
				outcome    string
				isError    bool
			}{
				{name: "Every id is not found", tool: "archive_memory", seed: seedOpts{owner: "bob"}, outcome: "not_found"},
				{name: "Every id is already archived", tool: "archive_memory", seed: seedOpts{owner: "alice", archived: true}, outcome: "already_archived"},
				{name: "delete_memory for a record the caller does not own", tool: "delete_memory", seed: seedOpts{owner: "bob"}, isError: true},
				{name: "delete_memory for another caller's shared record", tool: "delete_memory", seed: seedOpts{owner: "bob", shared: true}, isError: true},
				{name: "delete_all on a scope with no owned record", tool: "delete_all", seed: seedOpts{owner: "bob"}},
			}
			for _, tc := range noForm {
				t.Run(tc.name, func(t *testing.T) {
					e := newConsentEnv(t)
					m := e.seed(t, tc.seed)
					c := e.connect(t, version, "alice")
					args := map[string]any{"ids": []string{m.ID}}
					switch tc.tool {
					case "delete_memory":
						args = map[string]any{"id": m.ID}
					case "delete_all":
						args = map[string]any{"scope": e.scope}
					}
					res := c.tool(t, tc.tool, args)
					wantForms(t, c, 0)
					// A client without elicitation takes the path that existed
					// before the gate: its answer is what "today" means.
					today := e.connect(t, version, "alice", func(o *mcp.ClientOptions) { o.ElicitationHandler = nil }).tool(t, tc.tool, args)
					if res.IsError != today.IsError || resultText(res) != resultText(today) {
						t.Errorf("result (%v %q) differs from today's (%v %q)", res.IsError, resultText(res), today.IsError, resultText(today))
					}
					var want string
					switch tc.tool {
					case "delete_memory":
						want = "not found: " + m.ID
					case "delete_all":
						want = "scope cleared"
					}
					if want != "" && resultText(res) != want {
						t.Errorf("result = %q, want %q", resultText(res), want)
					}
					if res.IsError != tc.isError {
						t.Fatalf("isError = %v, want %v: %s", res.IsError, tc.isError, resultText(res))
					}
					if tc.isError && strings.Contains(resultText(res), "consent") {
						t.Errorf("refusal mentions consent: %s", resultText(res))
					}
					if tc.outcome != "" {
						if got := strings.Join(outcomes(t, res), ","); got != tc.outcome {
							t.Errorf("outcomes = %s, want %s", got, tc.outcome)
						}
					}
					before := "live"
					if tc.seed.archived {
						before = "archived"
					}
					e.wantStates(t, before, m)
				})
			}

			t.Run("Client without elicitation archives", func(t *testing.T) {
				e := newConsentEnv(t)
				m := e.seed(t, seedOpts{owner: "alice"})
				c := e.connect(t, version, "alice", func(o *mcp.ClientOptions) { o.ElicitationHandler = nil })
				wantOK(t, c.tool(t, "archive_memory", ids(m)))
				e.wantStates(t, "archived", m)
			})

			t.Run("Client with only URL elicitation deletes", func(t *testing.T) {
				e := newConsentEnv(t)
				m := e.seed(t, seedOpts{owner: "alice"})
				c := e.connect(t, version, "alice", func(o *mcp.ClientOptions) {
					o.Capabilities = &mcp.ClientCapabilities{Elicitation: &mcp.ElicitationCapabilities{URL: &mcp.URLElicitationCapabilities{}}}
				})
				wantOK(t, c.tool(t, "delete_memory", map[string]any{"id": m.ID}))
				wantForms(t, c, 0)
				e.wantStates(t, "deleted", m)
			})

			t.Run("Client with an empty elicitation object", func(t *testing.T) {
				e := newConsentEnv(t)
				m := e.seed(t, seedOpts{owner: "alice"})
				c := e.connect(t, version, "alice", func(o *mcp.ClientOptions) {
					o.Capabilities = &mcp.ClientCapabilities{Elicitation: &mcp.ElicitationCapabilities{}}
				})
				wantOK(t, c.tool(t, "archive_memory", ids(m)))
				wantForms(t, c, 1)
				e.wantStates(t, "archived", m)
			})
		})
	}

	t.Run("2026-07-28 call gets an input-required result", func(t *testing.T) {
		e := newConsentEnv(t)
		m := e.seed(t, seedOpts{owner: "alice"})
		c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
		res := c.tool(t, "archive_memory", ids(m))
		if !res.NeedsInput() || len(res.InputRequests) != 1 || res.RequestState == "" {
			t.Fatalf("needsInput=%v requests=%d state=%q", res.NeedsInput(), len(res.InputRequests), res.RequestState)
		}
		e.wantStates(t, "live", m)
	})

	t.Run("Legacy session gets an elicitation request", func(t *testing.T) {
		e := newConsentEnv(t)
		m := e.seed(t, seedOpts{owner: "alice"})
		c := e.connect(t, protocolLegacy, "alice")
		var openState string
		c.onAsk = func() { openState = e.state(t, m) }
		wantOK(t, c.tool(t, "archive_memory", ids(m)))
		wantForms(t, c, 1)
		if openState != "live" {
			t.Errorf("state while the form was open = %s", openState)
		}
		e.wantStates(t, "archived", m)
	})

	t.Run("Legacy session sees the records change", func(t *testing.T) {
		e := newConsentEnv(t)
		named := e.seed(t, seedOpts{owner: "alice"})
		later := e.seed(t, seedOpts{owner: "alice", archived: true})
		c := e.connect(t, protocolLegacy, "alice")
		c.onAsk = func() { e.restore(t, later) }
		wantRefusal(t, c.tool(t, "archive_memory", ids(named, later)), "ids")
		wantForms(t, c, 1)
		e.wantStates(t, "live", named, later)
	})

	t.Run("Legacy session answers after expiry", func(t *testing.T) {
		e := newConsentEnv(t)
		m := e.seed(t, seedOpts{owner: "alice"})
		c := e.connect(t, protocolLegacy, "alice")
		c.onAsk = func() { e.advance(consentStateTTL + time.Second) }
		wantRefusal(t, c.tool(t, "archive_memory", ids(m)), "ids")
		wantForms(t, c, 1)
		e.wantStates(t, "live", m)
	})
}

// restore clears archived_at outside the gated tools.
func (e *consentEnv) restore(t *testing.T, m store.Memory) {
	t.Helper()
	if _, err := e.st.Restore(context.Background(), m.ID); err != nil {
		t.Errorf("restore: %v", err)
	}
}

// manualRoundTrips makes the client return input-required results to the test
// instead of answering them itself.
func manualRoundTrips(o *mcp.ClientOptions) {
	o.MultiRoundTrip = &mcp.MultiRoundTripOptions{Disabled: true}
}

// formID returns the one input request id of a pending result.
func formID(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if !res.NeedsInput() || len(res.InputRequests) != 1 {
		t.Fatalf("want one pending form, got needsInput=%v requests=%d %s", res.NeedsInput(), len(res.InputRequests), resultText(res))
	}
	for id := range res.InputRequests {
		return id
	}
	return ""
}

func accepted(id string) mcp.InputResponseMap {
	return mcp.InputResponseMap{id: &mcp.ElicitResult{Action: "accept"}}
}

func TestConsentForgedState(t *testing.T) {
	// retry answers an issued form as owner with the given arguments.
	retry := func(t *testing.T, c *consentClient, tool string, args map[string]any, from *mcp.CallToolResult) *mcp.CallToolResult {
		t.Helper()
		return c.call(t, &mcp.CallToolParams{Name: tool, Arguments: args, InputResponses: accepted(formID(t, from)), RequestState: from.RequestState})
	}
	// wantFreshForm asserts the answer was ignored and the client asked again.
	wantFreshForm := func(t *testing.T, res, old *mcp.CallToolResult) {
		t.Helper()
		formID(t, res)
		if old != nil && res.RequestState == old.RequestState {
			t.Error("the new form reuses the old request state")
		}
	}

	t.Run("Answer without a server request", func(t *testing.T) {
		e := newConsentEnv(t)
		m := e.seed(t, seedOpts{owner: "alice"})
		c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
		res := c.call(t, &mcp.CallToolParams{Name: "delete_all", Arguments: map[string]any{"scope": e.scope}, InputResponses: accepted("consent-forged")})
		wantFreshForm(t, res, nil)
		e.wantStates(t, "live", m)
	})

	t.Run("Request state from a different call", func(t *testing.T) {
		e := newConsentEnv(t)
		a, b := e.seed(t, seedOpts{owner: "alice"}), e.seed(t, seedOpts{owner: "alice"})
		c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
		forA := c.tool(t, "delete_memory", map[string]any{"id": a.ID})
		res := retry(t, c, "delete_memory", map[string]any{"id": b.ID}, forA)
		wantFreshForm(t, res, forA)
		e.wantStates(t, "live", a, b)
	})

	t.Run("Request state from another caller", func(t *testing.T) {
		e := newConsentEnv(t)
		x := e.seed(t, seedOpts{owner: "alice"})
		y := e.seed(t, seedOpts{owner: "bob"})
		args := ids(x, y)
		forX := e.connect(t, protocolCurrent, "alice", manualRoundTrips).tool(t, "archive_memory", args)
		res := retry(t, e.connect(t, protocolCurrent, "bob", manualRoundTrips), "archive_memory", args, forX)
		wantFreshForm(t, res, forX)
		e.wantStates(t, "live", x, y)
	})

	t.Run("Records changed since the form", func(t *testing.T) {
		e := newConsentEnv(t)
		named := e.seed(t, seedOpts{owner: "alice"})
		later := e.seed(t, seedOpts{owner: "alice", archived: true})
		c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
		first := c.tool(t, "archive_memory", ids(named, later))
		e.restore(t, later)
		res := retry(t, c, "archive_memory", ids(named, later), first)
		wantFreshForm(t, res, first)
		e.wantStates(t, "live", named, later)
		wantOK(t, retry(t, c, "archive_memory", ids(named, later), res))
		e.wantStates(t, "archived", named, later)
	})

	t.Run("delete_all scope changed since the form", func(t *testing.T) {
		e := newConsentEnv(t)
		gone := e.seed(t, seedOpts{owner: "alice"})
		kept := e.seed(t, seedOpts{owner: "alice"})
		c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
		args := map[string]any{"scope": e.scope}
		first := c.tool(t, "delete_all", args)
		// One record leaves and one arrives, so the count is unchanged.
		if err := e.st.Delete(context.Background(), gone.ID, store.Authenticated("alice")); err != nil {
			t.Fatalf("delete: %v", err)
		}
		added := e.seed(t, seedOpts{owner: "alice"})
		wantFreshForm(t, retry(t, c, "delete_all", args, first), first)
		e.wantStates(t, "live", kept, added)
	})

	t.Run("Declined after the records stopped changing", func(t *testing.T) {
		e := newConsentEnv(t)
		m := e.seed(t, seedOpts{owner: "alice", archived: true})
		c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
		first := c.tool(t, "restore_memory", ids(m))
		e.restore(t, m)
		res := c.call(t, &mcp.CallToolParams{Name: "restore_memory", Arguments: ids(m), RequestState: first.RequestState,
			InputResponses: mcp.InputResponseMap{formID(t, first): &mcp.ElicitResult{Action: "decline"}}})
		wantRefusal(t, res, "ids")
	})

	for _, tc := range []struct {
		name    string
		age     time.Duration
		restore bool
	}{
		{name: "Request state just inside its lifetime", age: consentStateTTL - time.Second, restore: true},
		{name: "Expired request state", age: consentStateTTL + time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newConsentEnv(t)
			m := e.seed(t, seedOpts{owner: "alice", archived: true})
			c := e.connect(t, protocolCurrent, "alice", manualRoundTrips)
			first := c.tool(t, "restore_memory", ids(m))
			e.advance(tc.age)
			res := retry(t, c, "restore_memory", ids(m), first)
			if tc.restore {
				wantOK(t, res)
				e.wantStates(t, "live", m)
				return
			}
			wantFreshForm(t, res, first)
			e.wantStates(t, "archived", m)
		})
	}
}
