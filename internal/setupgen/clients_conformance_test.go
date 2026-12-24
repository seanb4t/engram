// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package setupgen

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/engram/internal/setup"
	"github.com/seanb4t/engram/internal/surfaces"
)

// shippedAdapters is what engram ships, read from its own files and setup
// plans. It says nothing about what a client does with it.
type shippedAdapters struct {
	hookEvents []string
	modules    []string
	runtimes   []shippedRuntime
}

// researchMod is the module of the research notes, as hooks.json names it.
const researchMod = "./research/register.ts"

type shippedRuntime struct {
	name      string
	plugin    bool
	registers bool
	skills    setup.SkillFormat
}

func readShippedAdapters(t *testing.T, root string) shippedAdapters {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "skill", "engram", "hooks", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Modules []string `json:"modules"`
		Hooks   map[string][]struct {
			Hooks []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	a := shippedAdapters{modules: doc.Modules}
	for event, matchers := range doc.Hooks {
		// An event that runs no command is not a shipped hook.
		for _, m := range matchers {
			if len(m.Hooks) > 0 && m.Hooks[0].Command != "" {
				a.hookEvents = append(a.hookEvents, event)
				break
			}
		}
	}
	env := setup.Environment{
		HomeDir: func() (string, error) { return "/synthetic/home", nil },
		Getenv:  func(string) string { return "" },
	}
	for _, rt := range setup.Runtimes {
		plan, err := rt.Plan(env, setup.Options{URL: "https://engram.example.com/mcp", Auth: "none"})
		if err != nil {
			t.Fatalf("%s: %v", rt.Name(), err)
		}
		_, plugin := rt.(setup.PluginRuntime)
		a.runtimes = append(a.runtimes, shippedRuntime{
			name: rt.Name(), plugin: plugin, registers: len(plan.Actions) > 0, skills: plan.Skills.Format,
		})
	}
	return a
}

// checkClientCapabilities compares a declaration table with the adapters
// engram ships, and each evidence path with the repository at root.
func checkClientCapabilities(root string, table []surfaces.Declaration, a shippedAdapters) []string {
	var problems []string
	fail := func(d surfaces.Declaration, format string, args ...any) {
		problems = append(problems, fmt.Sprintf("%s, %s is %s: ", d.Client, d.Capability, d.Level)+fmt.Sprintf(format, args...))
	}
	for _, rt := range a.runtimes {
		declared := slices.DeleteFunc(slices.Clone(table), func(d surfaces.Declaration) bool { return d.Client != rt.name })
		if len(declared) == 0 {
			problems = append(problems, fmt.Sprintf("setup runtime %q has no client declaration", rt.name))
		}
		hook := func(event string) bool { return rt.plugin && slices.Contains(a.hookEvents, event) }
		shipsSkills := rt.plugin || rt.skills != setup.SkillFormatNone
		for _, d := range declared {
			claims := d.Level == surfaces.LevelSupported || d.Level == surfaces.LevelPartial
			switch d.Capability {
			case surfaces.CapMCPTools:
				if !claims || (d.Level == surfaces.LevelSupported && !rt.registers) {
					fail(d, "setup registers the server itself: %v", rt.registers)
				}
			case surfaces.CapSkills:
				if !claims || (d.Level == surfaces.LevelSupported && !shipsSkills) {
					fail(d, "setup delivers the skills itself: %v", shipsSkills)
				}
			case surfaces.CapResearchNotes:
				// Codex installs the same plugin and cannot run the module, so
				// only Claude Code has the mod.
				ships := rt.name == surfaces.ClientClaudeCode && slices.Contains(a.modules, researchMod)
				if claims != ships {
					fail(d, "the plugin names the mod: %v", ships)
				}
			case surfaces.CapSessionPrimer, surfaces.CapHostHooks:
				ships := map[string]bool{
					surfaces.CapSessionPrimer: hook("SessionStart"),
					surfaces.CapHostHooks:     rt.plugin && len(a.hookEvents) > 0,
				}[d.Capability]
				if (claims && !ships) || (d.Level == surfaces.LevelNone && ships) {
					fail(d, "setup installs the hook: %v", ships)
				}
			}
		}
	}
	for _, d := range table {
		if d.Evidence == "" {
			continue
		}
		if !filepath.IsLocal(d.Evidence) {
			fail(d, "evidence %q is outside the repository", d.Evidence)
		} else if _, err := os.Stat(filepath.Join(root, d.Evidence)); err != nil {
			fail(d, "evidence %q does not exist", d.Evidence)
		}
	}
	return problems
}

// TestClientCapabilityConformance compares the client capability registry
// with the adapters in this repository. It starts no client and asserts
// nothing about one.
func TestClientCapabilityConformance(t *testing.T) {
	root := repoRoot(t)
	shipped := readShippedAdapters(t, root)

	t.Run("Declared table", func(t *testing.T) {
		for _, p := range checkClientCapabilities(root, surfaces.Declarations(), shipped) {
			t.Error(p)
		}
	})

	level := func(client, capability string, l surfaces.Level) func([]surfaces.Declaration, *shippedAdapters) {
		return func(table []surfaces.Declaration, _ *shippedAdapters) {
			for i := range table {
				if table[i].Client == client && table[i].Capability == capability {
					table[i].Level = l
				}
			}
		}
	}
	evidence := func(path string) func([]surfaces.Declaration, *shippedAdapters) {
		return func(table []surfaces.Declaration, _ *shippedAdapters) {
			for i := range table {
				if table[i].Client == surfaces.ClientClaudeAI && table[i].Capability == surfaces.CapMCPTools {
					table[i].Evidence = path
				}
			}
		}
	}
	for _, c := range []struct {
		name   string
		change func([]surfaces.Declaration, *shippedAdapters)
		want   []string
	}{
		// The plugin still ships a hook, so host-hooks stays true and the
		// one problem is the missing SessionStart hook.
		{"Declared hook without the hook", func(_ []surfaces.Declaration, a *shippedAdapters) {
			a.hookEvents = []string{"Stop"}
		}, []string{"claude-code", "session-primer"}},
		{"Supported hook cell without a plugin", level("opencode", "session-primer", surfaces.LevelSupported), []string{"opencode", "session-primer"}},
		{"Shipped adapter declared as none", level("codex", "session-primer", surfaces.LevelNone), []string{"codex", "session-primer"}},
		{"Declared research notes without the mod", func(_ []surfaces.Declaration, a *shippedAdapters) {
			a.modules = nil
		}, []string{"claude-code", "research-notes"}},
		{"The mod declared as none", level("claude-code", "research-notes", surfaces.LevelNone), []string{"claude-code", "research-notes"}},
		{"Skills delivery agrees with setup", func(_ []surfaces.Declaration, a *shippedAdapters) {
			for i := range a.runtimes {
				if a.runtimes[i].name == "opencode" {
					a.runtimes[i].skills = setup.SkillFormatNone
				}
			}
		}, []string{"opencode", "skills"}},
		{"Printed configuration is not a registration", level("generic", "mcp-tools", surfaces.LevelSupported), []string{"generic", "mcp-tools"}},
		{"Evidence path does not exist", evidence("docs-site/no-such-page.md"), []string{"claude-ai", "mcp-tools", "docs-site/no-such-page.md"}},
		{"Evidence path does not exist/outside the repository", evidence("../" + filepath.Base(root) + "/go.mod"), []string{"claude-ai", "mcp-tools", "outside the repository"}},
		{"Setup runtime without a client", func(_ []surfaces.Declaration, a *shippedAdapters) {
			a.runtimes = append(a.runtimes, shippedRuntime{name: "new-runtime"})
		}, []string{"new-runtime"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			table := surfaces.Declarations()
			a := shippedAdapters{
				hookEvents: slices.Clone(shipped.hookEvents),
				modules:    slices.Clone(shipped.modules),
				runtimes:   slices.Clone(shipped.runtimes),
			}
			c.change(table, &a)
			problems := checkClientCapabilities(root, table, a)
			if len(problems) != 1 {
				t.Fatalf("problems = %q, want exactly one", problems)
			}
			for _, w := range c.want {
				if !strings.Contains(problems[0], w) {
					t.Errorf("problem %q does not name %q", problems[0], w)
				}
			}
		})
	}

	t.Run("Hook fallback carries the line", func(t *testing.T) {
		hook, err := os.ReadFile(filepath.Join(root, "skill", "engram", "hooks", "session-start-memory-recall"))
		if err != nil {
			t.Fatal(err)
		}
		line := surfaces.RuleEnforcementLine(surfaces.ClientClaudeCode)
		if line == "" || !strings.Contains(string(hook), `"`+line+`"`) {
			t.Errorf("the hook does not hold the line %q", line)
		}
	})
}
