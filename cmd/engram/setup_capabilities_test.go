// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/engram/internal/setup"
	"github.com/seanb4t/engram/internal/surfaces"
)

// wantDeclaredLevels fails unless row holds each capability once, in registry
// order, at the level that the registry declares for the row's runtime.
func wantDeclaredLevels(t *testing.T, row setupRuntimeRow) {
	t.Helper()
	var names []string
	for pair := range strings.SplitSeq(row.Capabilities, ", ") {
		name, level, _ := strings.Cut(pair, "=")
		names = append(names, name)
		if d, _ := surfaces.DeclarationFor(row.Name, name); string(d.Level) != level {
			t.Errorf("%s: %q, want the level %q", row.Name, pair, d.Level)
		}
	}
	if !slices.Equal(names, surfaces.Capabilities()) {
		t.Errorf("%s: capabilities = %v, want %v", row.Name, names, surfaces.Capabilities())
	}
}

func TestSetupCapabilities(t *testing.T) {
	const url = "https://engram.example/mcp"

	t.Run("JSON row carries the levels", func(t *testing.T) {
		doc := setupPreviewDoc(t, fakeSetupEnv("claude", "codex"), "--url", url, "--output", "json")
		if len(doc.Runtimes) == 0 {
			t.Fatal("the report has no rows")
		}
		for _, row := range doc.Runtimes {
			wantDeclaredLevels(t, row)
		}
	})

	t.Run("Claude Code row", func(t *testing.T) {
		doc := setupPreviewDoc(t, fakeSetupEnv("claude"), "--url", url, "--runtime", "claude-code", "--output", "json")
		for _, want := range []string{"session-primer=supported", "rule-judge=planned"} {
			if got := doc.Runtimes[0].Capabilities; !strings.Contains(got, want) {
				t.Errorf("capabilities = %q, want %q in it", got, want)
			}
		}
	})

	t.Run("Absent runtime still reports its levels", func(t *testing.T) {
		doc := setupPreviewDoc(t, fakeSetupEnv("claude"), "--url", url, "--output", "json")
		row := rowByName(t, doc.Runtimes, "opencode")
		if row.Outcome != string(setup.OutcomeNotPresent) || !strings.Contains(row.Capabilities, "skills=supported") {
			t.Errorf("row = %+v, want not-present with its capabilities", row)
		}
	})

	t.Run("Generic row", func(t *testing.T) {
		doc := setupPreviewDoc(t, fakeSetupEnv(), "--url", url, "--runtime", "generic", "--output", "json")
		wantDeclaredLevels(t, rowByName(t, doc.Runtimes, "generic"))
	})

	t.Run("Text report names the page", func(t *testing.T) {
		for _, apply := range []bool{false, true} {
			resetClientFlags(t)
			resetCommandFlagState(t, setupCmd)
			withFakeSetupEnv(t, fakeSetupEnv())
			args := []string{"setup", "--url", url, "--runtime", "generic", "--output", "text"}
			if apply {
				args = append(args, "--apply")
			}
			out, stderr, err := runClient(t, args...)
			if err != nil {
				t.Fatalf("apply=%v: %v (stderr=%q)", apply, err, stderr)
			}
			if !strings.Contains(out, "rule-judge=none") {
				t.Errorf("apply=%v: the row shows no levels:\n%s", apply, out)
			}
			lines := strings.Split(strings.TrimSpace(out), "\n")
			if last := lines[len(lines)-1]; !strings.Contains(last, "reference/clients") {
				t.Errorf("apply=%v: last line = %q, want it to name reference/clients", apply, last)
			}
		}
	})

	t.Run("A gap is not a failure", func(t *testing.T) {
		resetClientFlags(t)
		resetCommandFlagState(t, setupCmd)
		withFakeSetupVersion(t, "0.34.0")
		withFakeSetupEnv(t, fakeSetupEnvWithRun(func(_ context.Context, _ string, args []string) (setup.RunResult, error) {
			if slices.Contains(args, "get") {
				return setup.RunResult{Stdout: codexGetEngramBearerJSON}, nil
			}
			return setup.RunResult{}, nil
		}, "codex"))
		out, stderr, err := runClient(t, "setup", "--url", "https://engram.example.com/mcp", "--auth", "bearer",
			"--runtime", "codex", "--apply", "--output", "json")
		if err != nil {
			t.Fatalf("exit code %d, want 0: %v (stderr=%q)", exitCodeFromError(err), err, stderr)
		}
		var doc setupReportDoc
		if err := json.Unmarshal([]byte(out), &doc); err != nil {
			t.Fatal(err)
		}
		row := doc.Runtimes[0]
		if !strings.Contains(row.Capabilities, "session-primer=unknown") {
			t.Errorf("capabilities = %q, want session-primer=unknown in it", row.Capabilities)
		}
		if row.Outcome != string(setup.OutcomeAlreadyCorrect) && row.Outcome != string(setup.OutcomeWrote) {
			t.Errorf("outcome = %q, want already-correct or wrote", row.Outcome)
		}
	})
}
