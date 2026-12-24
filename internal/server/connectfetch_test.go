// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"connectrpc.com/connect"

	"github.com/seanb4t/engram/gen/go/engram/v1/engramv1connect"
	"github.com/seanb4t/engram/internal/auth"
	"github.com/seanb4t/engram/internal/config"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
)

func mountFetchConnect(t *testing.T, d *deps, resolve connectResolver) engramv1connect.EngramServiceClient {
	t.Helper()
	mux := http.NewServeMux()
	if err := d.mountConnect(mux, resolve, csrfTestVerify, nil); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return engramv1connect.NewEngramServiceClient(http.DefaultClient, srv.URL)
}

func fetchOverConnect(t *testing.T, c engramv1connect.EngramServiceClient, h csrfHeaders) (*engramv1.FetchSourceResponse, error) {
	t.Helper()
	var out *engramv1.FetchSourceResponse
	err := doCSRFWrite(context.Background(), func(ctx context.Context, req *connect.Request[engramv1.FetchSourceRequest]) (*connect.Response[engramv1.FetchSourceResponse], error) {
		resp, err := c.FetchSource(ctx, req)
		if err == nil {
			out = resp.Msg
		}
		return resp, err
	}, &engramv1.FetchSourceRequest{Url: docURL, Question: "What bounds a request?"}, h)
	return out, err
}

func TestFetchSourceConnect(t *testing.T) {
	const owner = "actor-A"
	withToken := csrfHeaders{actor: owner, hasCookie: true, cookieValue: csrfTestToken(owner), hasHeader: true, headerValue: csrfTestToken(owner)}

	t.Run("The Connect lane on a server with the default configuration", func(t *testing.T) {
		c := mountFetchConnect(t, &deps{}, csrfStubResolve)
		resp, err := fetchOverConnect(t, c, withToken)
		if err != nil || resp.GetEnabled() || resp.GetAnswer() != "" || resp.GetSource() != nil {
			t.Fatalf("got %v, %v; want enabled=false and no answer", resp, err)
		}
	})
	t.Run("The external mark on the Connect lane", func(t *testing.T) {
		r := newFetchRig(t, htmlPage("text"), "Client.Timeout bounds it.", 2000, 60000)
		resp, err := fetchOverConnect(t, mountFetchConnect(t, r.d, csrfStubResolve), withToken)
		if err != nil || resp.GetOrigin() != "external" || resp.GetNotice() != fetchNotice || resp.GetAnswer() != "Client.Timeout bounds it." ||
			resp.GetSource().GetStatus() != 200 || resp.GetSource().GetMediaClass() != "html" || resp.GetReceipt() == "" {
			t.Fatalf("got %v, %v", resp, err)
		}
		if got, ok := r.d.receipts.verifyReceipt(resp.GetReceipt()); !ok || got.Owner != owner {
			t.Fatalf("receipt = %+v, %v; want owner %s", got, ok, owner)
		}
	})
	t.Run("a multi-byte answer crosses the wire whole", func(t *testing.T) {
		r := newFetchRig(t, htmlPage("text"), strings.Repeat("€", 300), 100, 60000)
		resp, err := fetchOverConnect(t, mountFetchConnect(t, r.d, csrfStubResolve), withToken)
		if err != nil || resp.GetAnswer() != strings.Repeat("€", 100) || !utf8.ValidString(resp.GetAnswer()) {
			t.Fatalf("answer has %d runes, %v", utf8.RuneCountInString(resp.GetAnswer()), err)
		}
	})
	t.Run("A cookie caller with no CSRF token", func(t *testing.T) {
		r := newFetchRig(t, htmlPage("text"), "answer", 2000, 60000)
		_, err := fetchOverConnect(t, mountFetchConnect(t, r.d, csrfStubResolve), csrfHeaders{actor: owner})
		if connect.CodeOf(err) != connect.CodePermissionDenied || r.prov.calls.Load() != 0 || r.model.calls() != 0 {
			t.Fatalf("code %v, fetches %d, model calls %d; want PermissionDenied and no request", connect.CodeOf(err), r.prov.calls.Load(), r.model.calls())
		}
	})
	t.Run("a bearer caller passes with no CSRF token", func(t *testing.T) {
		r := newFetchRig(t, htmlPage("text"), "answer", 2000, 60000)
		resp, err := fetchOverConnect(t, mountFetchConnect(t, r.d, csrfStubResolveWithLane(auth.LaneBearer)), csrfHeaders{actor: owner})
		if err != nil || resp.GetAnswer() != "answer" {
			t.Fatalf("got %v, %v", resp, err)
		}
	})
	t.Run("a rejected input names its field", func(t *testing.T) {
		c := mountFetchConnect(t, &deps{}, csrfStubResolve)
		err := doCSRFWrite(context.Background(), c.FetchSource, &engramv1.FetchSourceRequest{Question: "q"}, withToken)
		if connect.CodeOf(err) != connect.CodeInvalidArgument || !strings.Contains(err.Error(), "field=url hint=required") {
			t.Fatalf("err = %v, want invalid_argument field=url hint=required", err)
		}
	})
}

func TestListFetchHosts(t *testing.T) {
	// A caller with a session cookie and no CSRF token: the call is a read.
	list := func(t *testing.T, cfg *config.Config, actor string) (*engramv1.ListFetchHostsResponse, error) {
		t.Helper()
		f, err := fetcherFromConfig(cfg)
		if err != nil {
			t.Fatal(err)
		}
		req := connect.NewRequest(&engramv1.ListFetchHostsRequest{})
		if actor != "" {
			req.Header().Set("X-Test-Actor", actor)
		}
		resp, err := mountFetchConnect(t, &deps{fetch: f}, csrfStubResolve).ListFetchHosts(t.Context(), req)
		if err != nil {
			return nil, err
		}
		return resp.Msg, nil
	}
	on := &config.Config{
		Fetch:  config.FetchConfig{Provider: "builtin", MaxAnswerChars: "2000", ReduceInputChars: "1000", ReduceTimeout: "60s"},
		Egress: config.EgressConfig{AllowedHosts: "pkg.go.dev,docs.rs", Timeout: "10s", MaxBytes: "2097152"},
	}
	on.Summarize.Model = "m"

	t.Run("The fetch is on", func(t *testing.T) {
		got, err := list(t, on, "actor-A")
		if err != nil || !got.GetEnabled() || !slices.Equal(got.GetHosts(), []string{"docs.rs", "pkg.go.dev"}) {
			t.Fatalf("got %v, %v; want enabled and docs.rs, pkg.go.dev", got, err)
		}
	})
	t.Run("The fetch is off and the allowlist is set", func(t *testing.T) {
		off := &config.Config{Egress: config.EgressConfig{AllowedHosts: "docs.rs", Timeout: "10s", MaxBytes: "2097152"}}
		got, err := list(t, off, "actor-A")
		if err != nil || got.GetEnabled() || len(got.GetHosts()) != 0 {
			t.Fatalf("got %v, %v; want enabled=false and no host", got, err)
		}
	})
	t.Run("No login on a server with a login", func(t *testing.T) {
		got, err := list(t, on, "")
		if connect.CodeOf(err) != connect.CodeUnauthenticated || strings.Contains(err.Error(), "docs.rs") {
			t.Fatalf("got %v, %v; want unauthenticated and no host", got, err)
		}
	})
}

func TestFetchSourceTextCharsConnect(t *testing.T) {
	const owner = "actor-A"
	r := newFetchRig(t, htmlPage(strings.Repeat("x", 1500)), "answer", 2000, 1000)
	resp, err := fetchOverConnect(t, mountFetchConnect(t, r.d, csrfStubResolve),
		csrfHeaders{actor: owner, hasCookie: true, cookieValue: csrfTestToken(owner), hasHeader: true, headerValue: csrfTestToken(owner)})
	if err != nil || !resp.GetTruncated() || resp.GetSource().GetTextChars() != 1500 {
		t.Fatalf("got %v, %v; want truncated and text_chars 1500", resp, err)
	}
}
