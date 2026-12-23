// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package surfaces

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// shippedClientIDs are the released client IDs. An entry is never renamed
// or removed, because users set these IDs in --client and ENGRAM_CLIENT.
var shippedClientIDs = []string{"claude-code", "codex", "opencode", "generic", "claude-ai", "chatgpt"}

// withDeclaration returns a copy of the real table with one cell changed.
func withDeclaration(t *testing.T, client, capability string, change func(*Declaration)) []Declaration {
	t.Helper()
	set := Declarations()
	i := slices.IndexFunc(set, func(d Declaration) bool { return d.Client == client && d.Capability == capability })
	if i < 0 {
		t.Fatalf("no declaration for %s and %s", client, capability)
	}
	change(&set[i])
	return set
}

func wantInvalid(t *testing.T, err error, names ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("validation passed, want an error")
	}
	for _, n := range names {
		if !strings.Contains(err.Error(), n) {
			t.Errorf("error %q does not name %q", err, n)
		}
	}
}

func TestValidateClients(t *testing.T) {
	t.Run("Complete table", func(t *testing.T) {
		if err := ValidateClients(); err != nil {
			t.Fatal(err)
		}
		if n := len(Declarations()); n != 60 {
			t.Errorf("%d declarations, want 60", n)
		}
	})
	t.Run("Missing pair", func(t *testing.T) {
		set := slices.DeleteFunc(Declarations(), func(d Declaration) bool {
			return d.Client == ClientOpenCode && d.Capability == CapSkills
		})
		wantInvalid(t, validateClientSet(Clients(), set), "opencode", "skills", "no declaration")
	})
	t.Run("Duplicate pair", func(t *testing.T) {
		d, _ := DeclarationFor(ClientCodex, CapSessionPrimer)
		wantInvalid(t, validateClientSet(Clients(), append(Declarations(), d)), "codex", "session-primer", "twice")
	})
	t.Run("Client id with a capital letter", func(t *testing.T) {
		set := Clients()
		set[5].ID = "ChatGPT"
		wantInvalid(t, validateClientSet(set, Declarations()), "ChatGPT", "kebab-case")
	})
	t.Run("Duplicate client id", func(t *testing.T) {
		wantInvalid(t, validateClientSet(append(Clients(), Client{ID: "codex"}), Declarations()), "codex", "duplicate")
	})
	t.Run("Client name that breaks the table", func(t *testing.T) {
		for _, name := range []string{"", "a | b", "a\nb"} {
			set := Clients()
			set[1].Name = name
			wantInvalid(t, validateClientSet(set, Declarations()), "codex", "name")
		}
	})
	t.Run("Shipped client id renamed", func(t *testing.T) {
		for _, id := range shippedClientIDs {
			if _, ok := ClientByID(id); !ok {
				t.Errorf("shipped client id %q is gone", id)
			}
		}
		for _, c := range Clients() {
			if !slices.Contains(shippedClientIDs, c.ID) {
				t.Errorf("add the new client id %q to shippedClientIDs", c.ID)
			}
		}
	})
	t.Run("Supported cell carries no issue", func(t *testing.T) {
		d, _ := DeclarationFor(ClientClaudeCode, CapMCPTools)
		if d.Level != LevelSupported || d.Issue != 0 {
			t.Fatalf("declaration = %+v, want supported without an issue", d)
		}
		if err := validateDeclaration(d); err != nil {
			t.Error(err)
		}
	})
	t.Run("Rule judge today", func(t *testing.T) {
		for _, c := range Clients() {
			d, _ := DeclarationFor(c.ID, CapRuleJudge)
			if d.Level == LevelSupported || d.Level == LevelPartial {
				t.Errorf("%s declares rule-judge as %s", c.ID, d.Level)
			}
		}
	})

	supportedAs := func(level Level, change func(*Declaration)) func(*Declaration) {
		return func(d *Declaration) {
			d.Level, d.Adapter, d.Evidence, d.Issue = level, "an adapter", "go.mod", 1
			change(d)
		}
	}
	unchanged := func(*Declaration) {}
	noEvidence := func(d *Declaration) { d.Evidence = "" }
	noAdapter := func(d *Declaration) { d.Adapter = "" }
	for _, c := range []struct {
		name, client, capability string
		change                   func(*Declaration)
		want                     string
	}{
		{"Level outside the set", ClientCodex, CapSkills, func(d *Declaration) { d.Level = "beta" }, `"beta"`},
		{"Supported without evidence", ClientCodex, CapSkills, supportedAs(LevelSupported, noEvidence), "no evidence"},
		{"Supported without evidence/partial", ClientCodex, CapSkills, supportedAs(LevelPartial, noEvidence), "no evidence"},
		{"Supported without an adapter", ClientCodex, CapSkills, supportedAs(LevelSupported, noAdapter), "no adapter"},
		{"Supported without an adapter/partial", ClientCodex, CapSkills, supportedAs(LevelPartial, noAdapter), "no adapter"},
		{"None with an adapter", ClientChatGPT, CapSkills, func(d *Declaration) { d.Adapter = "an adapter" }, "names the adapter"},
		{"Planned without an issue", ClientClaudeCode, CapRuleJudge, func(d *Declaration) { d.Issue = 0 }, "no issue"},
		{"Gap without an issue", ClientChatGPT, CapSkills, func(d *Declaration) { d.Issue = 0 }, "no issue"},
		{"Unknown without an adapter", ClientCodex, CapSessionPrimer, noAdapter, "no adapter"},
		{"Unknown without steps", ClientCodex, CapSessionPrimer, func(d *Declaration) { d.Verify = "" }, "no verification steps"},
		{"Rule judge declared too early", ClientClaudeCode, CapRuleJudge, supportedAs(LevelSupported, unchanged), "no rule judge"},
		{"Rule judge declared too early/partial", ClientClaudeCode, CapRuleJudge, supportedAs(LevelPartial, unchanged), "no rule judge"},
		{"Text that breaks the table", ClientCodex, CapSkills, func(d *Declaration) { d.Adapter = "a | b" }, "ASCII"},
	} {
		t.Run(c.name, func(t *testing.T) {
			set := withDeclaration(t, c.client, c.capability, c.change)
			wantInvalid(t, validateClientSet(Clients(), set), c.client, c.capability, c.want)
		})
	}
}

// The line is empty only for a client that enforces rules, and it says
// whether engram knows that a client does not. The sentence names exactly the
// clients that enforce rules.
func TestPropertyRuleEnforcementLine(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ids := rapid.SliceOfNDistinct(rapid.StringMatching(`c[0-9]{3}`), 1, 6, rapid.ID[string]).Draw(t, "ids")
		set := make([]Declaration, 0, 2*len(ids))
		enforces, says := map[string]bool{}, map[string]string{}
		for _, id := range ids {
			level := rapid.SampledFrom(levels).Draw(t, "level")
			set = append(set, Declaration{Client: id, Capability: CapRuleJudge, Level: level},
				Declaration{Client: id, Capability: CapSkills, Level: LevelSupported})
			enforces[id] = level == LevelSupported
			if level == LevelNone || level == LevelPlanned {
				says[id] = id + " does not enforce"
			}
		}
		sentence := ruleEnforcementSentence(set)
		for _, id := range append(ids, "", "undeclared") {
			line := ruleEnforcementLine(set, id)
			if (line == "") != enforces[id] {
				t.Fatalf("client %q enforces=%v, line = %q", id, enforces[id], line)
			}
			if want := cmp.Or(says[id], " is not known to enforce"); line != "" && !strings.Contains(line, want) {
				t.Fatalf("client %q: line = %q, want %q in it", id, line, want)
			}
			if id != "" && strings.Contains(sentence, id) != enforces[id] {
				t.Fatalf("client %q enforces=%v, sentence = %q", id, enforces[id], sentence)
			}
		}
	})
}
