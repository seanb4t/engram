// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"strings"
	"testing"
	"time"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
)

func dueRow(shortID, scope, kind, at string) *engramv1.DueRecord {
	return &engramv1.DueRecord{Memory: &engramv1.Memory{ShortId: shortID, Scope: scope, Summary: "s " + shortID}, DueKind: kind, DueAt: at}
}

// markDueStub answers MarkDue with outcome for every id and records the
// request.
func markDueStub(outcome string, got **engramv1.MarkDueRequest) *stubEngramService {
	return &stubEngramService{markDueFn: func(_ context.Context, req *engramv1.MarkDueRequest) (*engramv1.MarkDueResponse, error) {
		*got = req
		resp := &engramv1.MarkDueResponse{}
		for _, id := range req.GetIds() {
			resp.Results = append(resp.Results, &engramv1.MarkDueResult{Requested: id, Outcome: outcome})
		}
		return resp, nil
	}}
}

func TestClientDue(t *testing.T) {
	reset := func(t *testing.T) {
		t.Helper()
		resetClientFlags(t)
		resetEveryCommandFlagState(t, rootCmd)
	}

	t.Run("Every scope by default", func(t *testing.T) {
		reset(t)
		var got *engramv1.ListDueRequest
		svc := &stubEngramService{listDueFn: func(_ context.Context, req *engramv1.ListDueRequest) (*engramv1.ListDueResponse, error) {
			got = req
			return &engramv1.ListDueResponse{Records: []*engramv1.DueRecord{
				dueRow("AAAAAAAAAA", "repo:a", "revealed", "2026-12-02T10:00:00Z"),
				dueRow("BBBBBBBBBB", "repo:b", "expired", "2026-12-01T10:00:00Z"),
			}}, nil
		}}
		stdout, _, err := runClient(t, "due", "--server", startStubServer(t, svc), "--output", "text")
		if err != nil {
			t.Fatalf("engram due: %v", err)
		}
		if got.GetScope() != "" {
			t.Fatalf("request scope = %q, want none", got.GetScope())
		}
		for _, want := range []string{"AAAAAAAAAA", "repo:a", "revealed", "BBBBBBBBBB", "repo:b", "expired", "2026-12-01T10:00:00Z"} {
			if !strings.Contains(stdout, want) {
				t.Fatalf("stdout = %q, want %q", stdout, want)
			}
		}
	})

	t.Run("Flags reach the request", func(t *testing.T) {
		reset(t)
		var got *engramv1.ListDueRequest
		svc := &stubEngramService{listDueFn: func(_ context.Context, req *engramv1.ListDueRequest) (*engramv1.ListDueResponse, error) {
			got = req
			return &engramv1.ListDueResponse{Records: []*engramv1.DueRecord{dueRow("AAAAAAAAAA", "repo:a", "expiring", "x")}, NextPageToken: "next"}, nil
		}}
		stdout, _, err := runClient(t, "due", "--server", startStubServer(t, svc), "--scope", "repo:a", "--kind", "expiring",
			"--tag", "handoff", "--tag", "x", "--include-acknowledged", "--limit", "5", "--cursor", "c1", "--output", "text")
		if err != nil {
			t.Fatalf("engram due: %v", err)
		}
		if got.GetScope() != "repo:a" || got.GetKind() != "expiring" || strings.Join(got.GetTags(), ",") != "handoff,x" ||
			!got.GetIncludeAcknowledged() || got.GetLimit() != 5 || got.GetPageToken() != "c1" {
			t.Fatalf("request = %v", got)
		}
		if !strings.Contains(stdout, "next_page_token: next") {
			t.Fatalf("stdout = %q, want the next page token", stdout)
		}
	})

	t.Run("Unknown kind", func(t *testing.T) {
		reset(t)
		const envelope = "field=kind hint=enum: kind must be one of revealed, expiring, expired"
		svc := &stubEngramService{listDueFn: func(context.Context, *engramv1.ListDueRequest) (*engramv1.ListDueResponse, error) {
			return nil, invalidArg(envelope)
		}}
		_, _, err := runClient(t, "due", "--server", startStubServer(t, svc), "--kind", "overdue")
		assertEnvelopePassthrough(t, err, envelope)
	})

	t.Run("Nothing is due", func(t *testing.T) {
		reset(t)
		svc := &stubEngramService{listDueFn: func(context.Context, *engramv1.ListDueRequest) (*engramv1.ListDueResponse, error) {
			return &engramv1.ListDueResponse{}, nil
		}}
		stdout, _, err := runClient(t, "due", "--server", startStubServer(t, svc), "--output", "text")
		if err != nil {
			t.Fatalf("engram due: %v", err)
		}
		if strings.TrimSpace(stdout) != "no record is due" {
			t.Fatalf("stdout = %q, want the no-record line", stdout)
		}
	})

	t.Run("Acknowledge two records", func(t *testing.T) {
		reset(t)
		var got *engramv1.MarkDueRequest
		svc := markDueStub("acknowledged", &got)
		stdout, _, err := runClient(t, "due", "ack", "id1", "id2", "--server", startStubServer(t, svc), "--output", "text")
		if err != nil {
			t.Fatalf("due ack: %v", err)
		}
		if got.GetAction() != "acknowledge" || strings.Join(got.GetIds(), ",") != "id1,id2" || got.GetUntil() != "" {
			t.Fatalf("request = %v", got)
		}
		i1, i2 := strings.Index(stdout, "id1"), strings.Index(stdout, "id2")
		if i1 < 0 || i2 < i1 || strings.Count(stdout, "acknowledged") != 2 {
			t.Fatalf("stdout = %q, want acknowledged for id1 then id2", stdout)
		}
		if svc.writeCalls["MarkDue"] != 1 {
			t.Fatalf("MarkDue calls = %d, want 1", svc.writeCalls["MarkDue"])
		}
	})

	t.Run("Snooze for a duration", func(t *testing.T) {
		reset(t)
		now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
		orig := cliNow
		t.Cleanup(func() { cliNow = orig })
		cliNow = func() time.Time { return now }
		var got *engramv1.MarkDueRequest
		svc := markDueStub("snoozed", &got)
		stdout, _, err := runClient(t, "due", "snooze", "id1", "--for", "2h", "--server", startStubServer(t, svc), "--output", "text")
		if err != nil {
			t.Fatalf("due snooze: %v", err)
		}
		if got.GetAction() != "snooze" || got.GetUntil() != "2026-12-02T14:00:00Z" {
			t.Fatalf("request = %v, want snooze until two hours after now", got)
		}
		if !strings.Contains(stdout, "snoozed") {
			t.Fatalf("stdout = %q, want snoozed", stdout)
		}
	})

	t.Run("Snooze until a time", func(t *testing.T) {
		reset(t)
		var got *engramv1.MarkDueRequest
		svc := markDueStub("snoozed", &got)
		if _, _, err := runClient(t, "due", "snooze", "id1", "--until", "2027-01-01T00:00:00Z", "--server", startStubServer(t, svc)); err != nil {
			t.Fatalf("due snooze: %v", err)
		}
		if got.GetUntil() != "2027-01-01T00:00:00Z" {
			t.Fatalf("until = %q", got.GetUntil())
		}
	})

	for _, c := range []struct {
		name string
		args []string
	}{
		{"Snooze with both time flags", []string{"--until", "2027-01-01T00:00:00Z", "--for", "2h"}},
		{"Snooze with no time flag", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			reset(t)
			var got *engramv1.MarkDueRequest
			svc := markDueStub("snoozed", &got)
			args := append([]string{"due", "snooze", "id1", "--server", startStubServer(t, svc)}, c.args...)
			_, _, err := runClient(t, args...)
			assertExitCode(t, err, exitUsage)
			if !strings.Contains(err.Error(), "--until") || !strings.Contains(err.Error(), "--for") {
				t.Fatalf("error %q does not name --until and --for", err)
			}
			if svc.writeCalls["MarkDue"] != 0 {
				t.Fatal("a request was sent")
			}
		})
	}

	t.Run("Done for a record of another caller", func(t *testing.T) {
		reset(t)
		var got *engramv1.MarkDueRequest
		svc := markDueStub("not_found", &got)
		stdout, _, err := runClient(t, "due", "done", "theirs", "--server", startStubServer(t, svc), "--output", "text")
		if err != nil {
			t.Fatalf("due done: %v", err)
		}
		if got.GetAction() != "done" || !strings.Contains(stdout, "not_found") {
			t.Fatalf("request %v, stdout %q, want done and not_found", got, stdout)
		}
	})
}
