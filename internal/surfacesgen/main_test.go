// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/engram/internal/setup"
	"github.com/seanb4t/engram/internal/setupgen"
	"github.com/seanb4t/engram/internal/surfaces"
)

func checkFixture(t *testing.T, drift bool) (string, string, string) {
	t.Helper()
	root := t.TempDir()
	// Mirror setupgen.Check/Write's own plugin-argv source exactly (the
	// exported PluginRuntime interface, never a re-typed literal) so the
	// "exact" fixture below matches what dispatch(--check-setup) expects.
	pr, ok := setup.ClaudeCode.(setup.PluginRuntime)
	if !ok {
		t.Fatal("setup.ClaudeCode does not implement setup.PluginRuntime")
	}
	body, err := setupgen.Render(setup.ClaudeCode.Plan, pr.PluginActions)
	if err != nil {
		t.Fatal(err)
	}
	if drift {
		body = "stale\n"
	}
	content := "Authored prefix.\n<!-- engram:rule:start setup-commands -->\n" + body + "\n<!-- engram:rule:end setup-commands -->\nAuthored suffix.\n"
	path := filepath.Join(root, setupgen.Path)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	// This is the first regular writer target. If check dispatch falls through
	// to run(), it overwrites this region before failing on other absent files.
	sentinel := filepath.Join(root, toolBlastRadiusPath)
	if err := os.MkdirAll(filepath.Dir(sentinel), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sentinel, []byte(sentinelContent), 0o600); err != nil {
		t.Fatal(err)
	}
	return root, path, content
}

const sentinelContent = "Before.\n<!-- engram:rule:start scope-required-unless-cross-spine -->\nSENTINEL\n<!-- engram:rule:end scope-required-unless-cross-spine -->\nAfter.\n"

func assertFixtureUnchanged(t *testing.T, root, path, before string) {
	t.Helper()
	for name, want := range map[string]string{path: before, filepath.Join(root, toolBlastRadiusPath): sentinelContent} {
		got, err := os.ReadFile(name)
		if err != nil || string(got) != want {
			t.Fatalf("check changed %s: %v", name, err)
		}
	}
}

func TestCheckDispatch(t *testing.T) {
	for _, drift := range []bool{false, true} {
		name := "exact"
		if drift {
			name = "drift"
		}
		t.Run(name, func(t *testing.T) {
			root, path, before := checkFixture(t, drift)
			t.Chdir(root)
			err := dispatch([]string{"--check-setup"})
			if (err != nil) != drift {
				t.Fatalf("dispatch error = %v, drift = %v", err, drift)
			}
			assertFixtureUnchanged(t, root, path, before)
		})
	}
}

// Execute the actual main in a subprocess so os.Exit and stderr are tested.
func TestCheckMainHelper(_ *testing.T) {
	if os.Getenv("ENGRAM_SURFACESGEN_TEST_MAIN") != "1" {
		return
	}
	os.Args = []string{"surfacesgen", "--check-setup"}
	main()
	os.Exit(0)
}

func TestCheckSubprocessExit(t *testing.T) {
	for _, drift := range []bool{false, true} {
		name := "exact"
		if drift {
			name = "drift"
		}
		t.Run(name, func(t *testing.T) {
			root, path, before := checkFixture(t, drift)
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(executable, "-test.run=^TestCheckMainHelper$")
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "ENGRAM_SURFACESGEN_TEST_MAIN=1")
			out, err := cmd.CombinedOutput()
			if drift {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
					t.Fatalf("exit = %v, output = %s", err, out)
				}
				if !strings.Contains(string(out), setupgen.Path) || !strings.Contains(string(out), "task surfaces:gen") {
					t.Fatalf("missing diagnostic: %s", out)
				}
			} else if err != nil {
				t.Fatalf("exact check: %v, %s", err, out)
			}
			assertFixtureUnchanged(t, root, path, before)
		})
	}
}

func TestDispatchRejectsUnknownArgs(t *testing.T) {
	root, path, before := checkFixture(t, false)
	t.Chdir(root)
	for _, args := range [][]string{{"--unknown"}, {"--check-setup", "extra"}} {
		if err := dispatch(args); err == nil {
			t.Fatalf("accepted %q", args)
		}
		assertFixtureUnchanged(t, root, path, before)
	}
}

func TestCheckDispatchWriterControl(t *testing.T) {
	root, path, before := checkFixture(t, false)
	t.Chdir(root)
	// Prove the sentinel is on the real write path: ordinary generation
	// rewrites it before encountering the deliberately absent next target.
	if err := dispatch(nil); err == nil {
		t.Fatal("ordinary generation unexpectedly accepted incomplete fixture")
	}
	sentinel, err := os.ReadFile(filepath.Join(root, toolBlastRadiusPath))
	if err != nil || string(sentinel) == sentinelContent {
		t.Fatalf("writer control did not alter sentinel: %v", err)
	}
	target, err := os.ReadFile(path)
	if err != nil || string(target) != before {
		t.Fatalf("ordinary generation reached setup despite missing earlier targets: %v", err)
	}
}

func TestRenderClientCapabilities(t *testing.T) {
	table, gaps, ok := strings.Cut(renderClientCapabilities(), "\n### Gaps\n")
	if !ok {
		t.Fatal("the region has no gap list")
	}
	t.Run("Complete table on the page", func(t *testing.T) {
		rows := strings.Split(strings.TrimSpace(table), "\n")
		if len(rows) != 2+10 {
			t.Fatalf("%d table lines, want a header, a separator and 10 capabilities", len(rows))
		}
		header := "| Capability |"
		for _, c := range surfaces.Clients() {
			header += fmt.Sprintf(" %s (`%s`) |", c.Name, c.ID)
		}
		if rows[0] != header {
			t.Errorf("header = %q, want %q", rows[0], header)
		}
		for i, capability := range surfaces.Capabilities() {
			want := fmt.Sprintf("| `%s` |", capability)
			for _, c := range surfaces.Clients() {
				d, _ := surfaces.DeclarationFor(c.ID, capability)
				want += fmt.Sprintf(" %s |", d.Level)
			}
			if got := rows[2+i]; got != want {
				t.Errorf("row = %q, want %q", got, want)
			}
		}
	})
	t.Run("Each gap on the page", func(t *testing.T) {
		rows := strings.Split(strings.TrimSpace(gaps), "\n")[2:]
		var want []string
		for _, capability := range surfaces.Capabilities() {
			for _, c := range surfaces.Clients() {
				d, _ := surfaces.DeclarationFor(c.ID, capability)
				if d.Level == surfaces.LevelSupported {
					continue
				}
				want = append(want, fmt.Sprintf("| `%s` | `%s` | %s | %s | %s | [#%d](https://github.com/seanb4t/engram/issues/%d) |",
					capability, c.ID, d.Level, cmp.Or(d.Adapter, "Nothing"), cmp.Or(d.Verify, "Not applicable"), d.Issue, d.Issue))
			}
		}
		if !slices.Equal(rows, want) {
			t.Errorf("gap rows = %q, want %q", rows, want)
		}
	})
	t.Run("Unknown cell on the page", func(t *testing.T) {
		unknown := 0
		for _, d := range surfaces.Declarations() {
			if d.Level != surfaces.LevelUnknown {
				continue
			}
			unknown++
			found := 0
			for row := range strings.SplitSeq(gaps, "\n") {
				if strings.HasPrefix(row, fmt.Sprintf("| `%s` | `%s` | unknown |", d.Capability, d.Client)) &&
					strings.Contains(row, d.Verify) && strings.Contains(row, fmt.Sprintf("/issues/%d)", d.Issue)) {
					found++
				}
			}
			if found != 1 {
				t.Errorf("%s in %s: %d gap rows with its steps and issue, want 1", d.Capability, d.Client, found)
			}
		}
		if unknown == 0 {
			t.Fatal("the table holds no unknown cell, so this test proves nothing")
		}
	})
}
