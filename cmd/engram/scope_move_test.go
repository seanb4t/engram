// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
	"github.com/seanb4t/engram/internal/surfaces"
)

// runScopeMove runs `engram scope move` with args and returns stdout, the
// text that Execute prints on stderr, and the exit code.
func runScopeMove(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	resetCommandFlagState(t, scopeMoveCmd)
	stdout, _, err := runClient(t, append([]string{"scope", "move"}, args...)...)
	if err != nil {
		stderr = err.Error()
	}
	return stdout, stderr, exitCodeFromError(err)
}

// useScopeMoveStore gives the command the store that open returns.
func useScopeMoveStore(t *testing.T, open func() (scopeMoveStore, error)) {
	t.Helper()
	saved := scopeMoveStoreFromEnv
	scopeMoveStoreFromEnv = open
	t.Cleanup(func() { scopeMoveStoreFromEnv = saved })
}

func TestScopeMoveValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"A scope in place of an id", []string{"repo:github.com/a/app", "github.com/b/app"}, []string{"<old-id>", "holds no scope prefix"}},
		{"A colon in the new id", []string{"github.com/a/app", "rule:user", "--apply"}, []string{"<new-id>"}},
		{"An empty id", []string{"", "github.com/b/app"}, []string{"<old-id>"}},
		{"The same id twice", []string{"github.com/a/app", "github.com/a/app"}, []string{"are the same id"}},
		{"A new id with a suffix that no clone derives", []string{"github.com/a/app", "github.com/b/app.git", "--apply"}, []string{"<new-id>", `"github.com/b/app"`}},
		{"A new id with a slash at its end", []string{"github.com/a/app", "github.com/b/app/"}, []string{"<new-id>", `"github.com/b/app"`}},
		{"One argument", []string{"github.com/a/app"}, []string{"<new-id>"}},
		{"Three arguments", []string{"github.com/a/app", "github.com/b/app", "github.com/c/app"}, []string{"got 3 arguments"}},
		{"A blank id", []string{"github.com/a/app", "  "}, []string{"<new-id>", "is empty"}},
		{"A new id with a space at its end", []string{"github.com/a/app", "github.com/b/app "}, []string{"<new-id>", `"github.com/b/app"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useScopeMoveStore(t, func() (scopeMoveStore, error) {
				t.Error("the command opened the store")
				return nil, nil
			})
			_, stderr, code := runScopeMove(t, tc.args...)
			if code != exitUsage {
				t.Fatalf("exit code = %d, want %d; stderr = %q", code, exitUsage, stderr)
			}
			for _, want := range tc.want {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr = %q, want it to hold %q", stderr, want)
				}
			}
		})
	}
}

// scopeMoveFixture is a store on a Qdrant collection of its own, which the
// command opens.
func scopeMoveFixture(t *testing.T) *store.Store {
	t.Helper()
	c := storetest.Dial(t, storetest.RecvLimit)
	name := "cmd_scope_move_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	st := store.New(c, name)
	if err := st.EnsureCollection(context.Background(), 3); err != nil {
		t.Fatalf("EnsureCollection: %v", err)
	}
	t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), name) })
	useScopeMoveStore(t, func() (scopeMoveStore, error) { return st, nil })
	return st
}

// scopeMoveIDs returns two repository ids that no other subtest uses.
func scopeMoveIDs() (a, b string) {
	run := uuid.NewString()
	return "github.com/a/app-" + run, "github.com/b/app-" + run
}

// seedScope stores n records in sc and returns their ids.
func seedScope(t *testing.T, st *store.Store, sc string, n int) []string {
	t.Helper()
	ids := make([]string, n)
	for i := range ids {
		ids[i] = uuid.NewString()
		m := store.Memory{ID: ids[i], Content: "a record", Scope: sc, Category: "decision", Owner: "alice", CreatedAt: time.Now().UTC()}
		if err := st.Upsert(context.Background(), m, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("Upsert into %s: %v", sc, err)
		}
	}
	return ids
}

// wantAllIn asserts that each record is in sc with the former scopes former.
func wantAllIn(t *testing.T, st *store.Store, ids []string, sc string, former ...string) {
	t.Helper()
	for _, id := range ids {
		m, err := st.Get(context.Background(), id)
		if err != nil {
			t.Fatalf("Get %s: %v", id, err)
		}
		if m.Scope != sc || !slices.Equal(m.FormerScopes, former) {
			t.Fatalf("record %s: scope %q with former scopes %v, want %q with %v", id, m.Scope, m.FormerScopes, sc, former)
		}
	}
}

func wantHolds(t *testing.T, label, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("%s = %q, want it to hold %q", label, text, want)
		}
	}
}

// decodeScopeMoveDoc reads stdout as exactly one JSON document.
func decodeScopeMoveDoc(t *testing.T, stdout string) scopeMoveDoc {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(stdout))
	dec.DisallowUnknownFields()
	var doc scopeMoveDoc
	if err := dec.Decode(&doc); err != nil {
		t.Fatalf("stdout is no scope move document: %v\n%s", err, stdout)
	}
	if dec.More() {
		t.Fatalf("stdout holds more than one JSON document:\n%s", stdout)
	}
	return doc
}

// scopeMoveViewFixtures returns the documents of scope move that the view
// identity gate reads: a preview with a used target, a clean apply, and an
// apply that left a record.
func scopeMoveViewFixtures() map[string][]any {
	a, b := "github.com/a/app", "github.com/b/app"
	spine := store.ScopeMove{From: "repo:" + a, To: "repo:" + b, Records: 77, TargetRecords: 9}
	rules := store.ScopeMove{From: "rule:repo:" + a, To: "rule:repo:" + b, Records: 5}
	moved := []store.ScopeMove{
		{From: spine.From, To: spine.To, Records: 77, Moved: 77, Remaining: 1},
		{From: rules.From, To: rules.To, Records: 5, Moved: 5},
	}
	return map[string][]any{
		"scope move": {
			newScopeMoveDoc(a, b, store.MoveScopeResult{Scopes: []store.ScopeMove{spine, rules}}, true),
			newScopeMoveDoc(a, b, store.MoveScopeResult{WriteSent: true, Scopes: moved[1:]}, false),
			newScopeMoveDoc(a, b, store.MoveScopeResult{WriteSent: true, Scopes: moved}, false),
		},
	}
}

// fakeScopeMoveStore answers the listing with listed and the apply with
// applied, each with its error.
type fakeScopeMoveStore struct {
	listed, applied       store.MoveScopeResult
	listedErr, appliedErr error
}

func (f fakeScopeMoveStore) MoveScope(_ context.Context, _, _ string, apply bool) (store.MoveScopeResult, error) {
	if apply {
		return f.applied, f.appliedErr
	}
	return f.listed, f.listedErr
}

func TestScopeMoveRun(t *testing.T) {
	st := scopeMoveFixture(t)
	ctx := context.Background()

	t.Run("A preview", func(t *testing.T) {
		a, b := scopeMoveIDs()
		spine, rules := seedScope(t, st, "repo:"+a, 77), seedScope(t, st, "rule:repo:"+a, 5)
		stdout, stderr, code := runScopeMove(t, a, b, "--output", "text")
		if code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		wantHolds(t, "stdout", stdout, "82 record(s)", "--apply", "repo:"+a, "rule:repo:"+a, "repo:"+b, "rule:repo:"+b)
		for _, row := range []string{
			fmt.Sprintf("from=repo:%s to=repo:%s records=77 target_records=0", a, b),
			fmt.Sprintf("from=rule:repo:%s to=rule:repo:%s records=5 target_records=0", a, b),
		} {
			if !strings.Contains(strings.Join(strings.Fields(stdout), " "), row) {
				t.Errorf("stdout = %q, want it to hold the row %q", stdout, row)
			}
		}
		wantAllIn(t, st, spine, "repo:"+a)
		wantAllIn(t, st, rules, "rule:repo:"+a)
	})

	t.Run("A preview with a target that holds records", func(t *testing.T) {
		a, b := scopeMoveIDs()
		seedScope(t, st, "repo:"+a, 4)
		seedScope(t, st, "repo:"+b, 9)
		stdout, stderr, code := runScopeMove(t, a, b, "--output", "text")
		if code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		wantHolds(t, "stdout", stdout, "target_records=9", "--merge")
	})

	t.Run("A preview as JSON", func(t *testing.T) {
		a, b := scopeMoveIDs()
		ids := seedScope(t, st, "repo:"+a, 77)
		stdout, stderr, code := runScopeMove(t, a, b, "--output", "json")
		if code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		want := scopeMoveDoc{
			DryRun: true, OldRepo: a, NewRepo: b, WouldMove: 77,
			Scopes: []store.ScopeMove{{From: "repo:" + a, To: "repo:" + b, Records: 77}},
		}
		if got := decodeScopeMoveDoc(t, stdout); !slices.Equal(got.Scopes, want.Scopes) || got.DryRun != want.DryRun ||
			got.OldRepo != a || got.NewRepo != b || got.WouldMove != 77 || got.Moved != 0 || got.Remaining != 0 {
			t.Fatalf("document = %+v, want %+v", got, want)
		}
		wantAllIn(t, st, ids, "repo:"+a)
	})

	t.Run("A used target without the flag", func(t *testing.T) {
		a, b := scopeMoveIDs()
		moved, kept := seedScope(t, st, "repo:"+a, 4), seedScope(t, st, "repo:"+b, 9)
		_, stderr, code := runScopeMove(t, a, b, "--apply")
		if code != exitUsage {
			t.Fatalf("exit code = %d, want %d; stderr = %q", code, exitUsage, stderr)
		}
		wantHolds(t, "stderr", stderr, "--merge", "repo:"+b)
		wantAllIn(t, st, moved, "repo:"+a)
		wantAllIn(t, st, kept, "repo:"+b)
	})

	t.Run("Only the rule scope of the target holds records", func(t *testing.T) {
		a, b := scopeMoveIDs()
		spine, rules := seedScope(t, st, "repo:"+a, 4), seedScope(t, st, "rule:repo:"+a, 2)
		kept := seedScope(t, st, "rule:repo:"+b, 1)
		_, stderr, code := runScopeMove(t, a, b, "--apply")
		if code != exitUsage {
			t.Fatalf("exit code = %d, want %d; stderr = %q", code, exitUsage, stderr)
		}
		wantHolds(t, "stderr", stderr, "--merge", "rule:repo:"+b)
		wantAllIn(t, st, spine, "repo:"+a)
		wantAllIn(t, st, rules, "rule:repo:"+a)
		wantAllIn(t, st, kept, "rule:repo:"+b)
	})

	t.Run("A merge", func(t *testing.T) {
		a, b := scopeMoveIDs()
		moved, kept := seedScope(t, st, "repo:"+a, 4), seedScope(t, st, "repo:"+b, 9)
		if _, stderr, code := runScopeMove(t, a, b, "--merge", "--apply"); code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		wantAllIn(t, st, moved, "repo:"+b, "repo:"+a)
		wantAllIn(t, st, kept, "repo:"+b)
	})

	t.Run("The flag with an empty target", func(t *testing.T) {
		a, b := scopeMoveIDs()
		ids := seedScope(t, st, "repo:"+a, 4)
		if _, stderr, code := runScopeMove(t, a, b, "--merge", "--apply"); code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		wantAllIn(t, st, ids, "repo:"+b, "repo:"+a)
	})

	t.Run("A clean apply", func(t *testing.T) {
		a, b := scopeMoveIDs()
		spine, rules := seedScope(t, st, "repo:"+a, 77), seedScope(t, st, "rule:repo:"+a, 5)
		stdout, stderr, code := runScopeMove(t, a, b, "--apply", "--output", "text")
		if code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		wantHolds(t, "stdout", stdout, "moved 82 record(s)", "0 remain")
		wantAllIn(t, st, spine, "repo:"+b, "repo:"+a)
		wantAllIn(t, st, rules, "rule:repo:"+b, "rule:repo:"+a)
	})

	t.Run("An apply as JSON", func(t *testing.T) {
		a, b := scopeMoveIDs()
		seedScope(t, st, "repo:"+a, 77)
		seedScope(t, st, "rule:repo:"+a, 5)
		stdout, stderr, code := runScopeMove(t, a, b, "--apply", "--output", "json")
		if code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		if got := decodeScopeMoveDoc(t, stdout); got.DryRun || got.Moved != 82 || got.Remaining != 0 || got.WouldMove != 0 {
			t.Fatalf("document = %+v, want dry_run false, moved 82 and remaining 0", got)
		}
	})

	t.Run("A second run without the merge flag", func(t *testing.T) {
		a, b := scopeMoveIDs()
		first := seedScope(t, st, "repo:"+a, 3)
		if _, err := st.MoveScope(ctx, a, b, true); err != nil {
			t.Fatalf("MoveScope: %v", err)
		}
		left := seedScope(t, st, "repo:"+a, 1)
		_, stderr, code := runScopeMove(t, a, b, "--apply")
		if code != exitUsage {
			t.Fatalf("exit code = %d, want %d; stderr = %q", code, exitUsage, stderr)
		}
		wantHolds(t, "stderr", stderr, "--merge")
		wantAllIn(t, st, left, "repo:"+a)
		wantAllIn(t, st, first, "repo:"+b, "repo:"+a)
	})

	t.Run("A second run", func(t *testing.T) {
		a, b := scopeMoveIDs()
		seedScope(t, st, "repo:"+a, 3)
		if _, err := st.MoveScope(ctx, a, b, true); err != nil {
			t.Fatalf("MoveScope: %v", err)
		}
		left := seedScope(t, st, "repo:"+a, 1)
		stdout, stderr, code := runScopeMove(t, a, b, "--merge", "--apply", "--output", "text")
		if code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		wantHolds(t, "stdout", stdout, "moved 1 record(s)", "0 remain")
		wantAllIn(t, st, left, "repo:"+b, "repo:"+a)
	})

	t.Run("Nothing to move", func(t *testing.T) {
		a, b := scopeMoveIDs()
		kept := seedScope(t, st, "repo:"+b, 2)
		stdout, stderr, code := runScopeMove(t, a, b, "--apply", "--output", "text")
		if code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		wantHolds(t, "stdout", stdout, "moved 0 record(s)")
		wantAllIn(t, st, kept, "repo:"+b)

		stdout, stderr, code = runScopeMove(t, a, b, "--output", "text")
		if code != exitOK {
			t.Fatalf("preview: exit code = %d, want 0; stderr = %q", code, stderr)
		}
		wantHolds(t, "the preview", stdout, "no scope of", "moves 0 records")
	})

	t.Run("An old id in a form that no clone derives", func(t *testing.T) {
		_, b := scopeMoveIDs()
		ids := seedScope(t, st, "repo:"+b+".git", 1)
		if _, stderr, code := runScopeMove(t, b+".git", b, "--apply"); code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		wantAllIn(t, st, ids, "repo:"+b, "repo:"+b+".git")
	})

	t.Run("A record enters an old scope during the move", func(t *testing.T) {
		a, b := scopeMoveIDs()
		useScopeMoveStore(t, func() (scopeMoveStore, error) {
			return fakeScopeMoveStore{
				listed:  store.MoveScopeResult{Scopes: []store.ScopeMove{{From: "repo:" + a, To: "repo:" + b, Records: 82}}},
				applied: store.MoveScopeResult{WriteSent: true, Scopes: []store.ScopeMove{{From: "repo:" + a, To: "repo:" + b, Records: 82, Moved: 82, Remaining: 1}}},
			}, nil
		})
		stdout, stderr, code := runScopeMove(t, a, b, "--apply", "--output", "text")
		if code != exitPartial {
			t.Fatalf("exit code = %d, want %d; stderr = %q", code, exitPartial, stderr)
		}
		headline, _, _ := strings.Cut(stdout, "\n")
		wantHolds(t, "the headline", headline, "moved 82 record(s)", "1 remain", "--merge --apply")
		wantHolds(t, "stderr", stderr, "--merge")

		stdout, stderr, code = runScopeMove(t, a, b, "--apply", "--output", "json")
		if code != exitPartial {
			t.Fatalf("json: exit code = %d, want %d; stderr = %q", code, exitPartial, stderr)
		}
		var doc scopeMoveDoc
		if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
			t.Fatalf("stdout is no JSON document: %v\n%s", err, stdout)
		}
		if doc.Moved != 82 || doc.Remaining != 1 {
			t.Fatalf("document: moved %d, remaining %d, want 82 and 1", doc.Moved, doc.Remaining)
		}
	})

	t.Run("A workspace name with a control rune", func(t *testing.T) {
		a, b := scopeMoveIDs()
		seedScope(t, st, "repo:"+a+":ws:fea\x1b[31mture", 1)
		seedScope(t, st, "repo:"+b+":ws:fea\x1b[31mture", 1)
		stdout, stderr, code := runScopeMove(t, a, b, "--output", "text")
		if code != exitOK {
			t.Fatalf("exit code = %d, want 0; stderr = %q", code, stderr)
		}
		_, gate, code := runScopeMove(t, a, b, "--apply", "--output", "text")
		if code != exitUsage {
			t.Fatalf("exit code = %d, want %d; stderr = %q", code, exitUsage, gate)
		}
		wantHolds(t, "stdout", stdout, "fea")
		wantHolds(t, "stderr", gate, "fea")
		if strings.ContainsRune(stdout, 0x1b) || strings.ContainsRune(gate, 0x1b) {
			t.Fatalf("an escape rune reached the terminal:\nstdout %q\nstderr %q", stdout, gate)
		}
	})
}

func TestScopeMoveFailedApply(t *testing.T) {
	a, b := "github.com/a/app", "github.com/b/app"
	listed := store.MoveScopeResult{Scopes: []store.ScopeMove{
		{From: "repo:" + a, To: "repo:" + b, Records: 4},
		{From: "rule:repo:" + a, To: "rule:repo:" + b, Records: 2},
	}}
	down := status.Error(codes.Unavailable, "the store is unreachable")

	t.Run("The store fails after the first scope", func(t *testing.T) {
		useScopeMoveStore(t, func() (scopeMoveStore, error) {
			applied := store.MoveScopeResult{WriteSent: true, Scopes: listed.Scopes}
			return fakeScopeMoveStore{listed: listed, applied: applied, appliedErr: down}, nil
		})
		_, stderr, code := runScopeMove(t, a, b, "--apply")
		if code != exitUnavailable {
			t.Fatalf("exit code = %d, want %d; stderr = %q", code, exitUnavailable, stderr)
		}
		wantHolds(t, "stderr", stderr, "some records may have moved", "--merge")
	})

	t.Run("The store fails before any write", func(t *testing.T) {
		useScopeMoveStore(t, func() (scopeMoveStore, error) {
			return fakeScopeMoveStore{listedErr: down, appliedErr: down}, nil
		})
		for _, args := range [][]string{{a, b, "--apply"}, {a, b, "--merge", "--apply"}} {
			_, stderr, code := runScopeMove(t, args...)
			if code != exitUnavailable {
				t.Fatalf("%v: exit code = %d, want %d; stderr = %q", args, code, exitUnavailable, stderr)
			}
			if strings.Contains(stderr, "--merge") {
				t.Fatalf("%v: stderr = %q, want no --merge", args, stderr)
			}
		}
	})
}

func TestScopeMoveIsOperatorOnly(t *testing.T) {
	t.Run("The catalog entry", func(t *testing.T) {
		var out bytes.Buffer
		if err := json.NewEncoder(&out).Encode(buildCatalog(rootCmd)); err != nil {
			t.Fatalf("encode the catalog: %v", err)
		}
		var doc catalogDoc
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatalf("decode the catalog: %v", err)
		}
		i := slices.IndexFunc(doc.Commands, func(c catalogCommand) bool { return c.Name == "scope move" })
		if i < 0 {
			t.Fatal("the catalog holds no command scope move")
		}
		if got, want := doc.Commands[i].BlastRadius, (catalogBlastRadius{Destructive: true, Idempotent: true}); got != want {
			t.Fatalf("blast radius = %+v, want %+v", got, want)
		}
	})

	t.Run("No tool and no RPC", func(t *testing.T) {
		movesScope := func(name string) bool {
			lower := strings.ToLower(name)
			return strings.Contains(lower, "scope") && strings.Contains(lower, "move")
		}
		// The operations table is the registry of the MCP tools: the server
		// tests hold the registered tools equal to it.
		tools := 0
		for _, op := range surfaces.Operations() {
			if op.MCPTool == "" {
				continue
			}
			tools++
			if movesScope(op.MCPTool) {
				t.Errorf("the MCP tool %s moves a scope", op.MCPTool)
			}
		}
		methods := 0
		services := engramv1.File_engram_v1_engram_proto.Services()
		for i := range services.Len() {
			ms := services.Get(i).Methods()
			for j := range ms.Len() {
				methods++
				if name := ms.Get(j).Name(); movesScope(string(name)) {
					t.Errorf("the Connect RPC %s moves a scope", name)
				}
			}
		}
		if tools == 0 || methods == 0 {
			t.Fatalf("walked %d MCP tools and %d Connect RPCs, want both above 0", tools, methods)
		}
	})
}
