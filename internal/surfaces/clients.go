// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package surfaces

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Client is one way an agent reaches engram. ID is engram's own stable
// name, not the name an MCP client sends about itself. For an engram setup
// target it equals the --runtime name; a hosted client has no target. A
// released ID is never renamed or removed.
type Client struct {
	ID   string
	Name string
}

// The declared client IDs.
const (
	ClientClaudeCode = "claude-code"
	ClientCodex      = "codex"
	ClientOpenCode   = "opencode"
	ClientGeneric    = "generic"
	ClientClaudeAI   = "claude-ai"
	ClientChatGPT    = "chatgpt"
)

var clients = []Client{
	{ID: ClientClaudeCode, Name: "Claude Code"},
	{ID: ClientCodex, Name: "Codex"},
	{ID: ClientOpenCode, Name: "opencode"},
	{ID: ClientGeneric, Name: "Any other client"},
	{ID: ClientClaudeAI, Name: "claude.ai"},
	{ID: ClientChatGPT, Name: "ChatGPT"},
}

// What each capability means is on docs-site reference/clients.
const (
	CapMCPTools        = "mcp-tools"
	CapSessionPrimer   = "session-primer"
	CapCaptureNudge    = "capture-nudge"
	CapSkills          = "skills"
	CapFormElicitation = "form-elicitation"
	CapHostHooks       = "host-hooks"
	CapRuleJudge       = "rule-judge"
	CapReviewSurface   = "review-surface"
	CapEventsConsumer  = "events-consumer"
	CapObservation     = "observation"
)

var capabilities = []string{
	CapMCPTools, CapSessionPrimer, CapCaptureNudge, CapSkills, CapFormElicitation,
	CapHostHooks, CapRuleJudge, CapReviewSurface, CapEventsConsumer, CapObservation,
}

// Level is how far one client has one capability.
type Level string

// The levels of a declaration.
const (
	// LevelSupported: engram ships an adapter, and the repository holds the
	// evidence.
	LevelSupported Level = "supported"
	// LevelPartial: engram ships an adapter, but the client gets only part
	// of the capability or needs a manual step. Adding the hosted connector
	// is not such a step.
	LevelPartial Level = "partial"
	// LevelNone: engram ships nothing that the client can load.
	LevelNone Level = "none"
	// LevelUnknown: nothing in the repository shows whether the client
	// uses what engram ships.
	LevelUnknown Level = "unknown"
	// LevelPlanned: an open issue plans the adapter, and engram ships none
	// yet.
	LevelPlanned Level = "planned"
)

var levels = []Level{LevelSupported, LevelPartial, LevelNone, LevelUnknown, LevelPlanned}

// Declaration is the level of one capability in one client.
type Declaration struct {
	Client     string
	Capability string
	Level      Level
	// Adapter is what engram ships for this cell, empty for none and
	// planned.
	Adapter string
	// Evidence is a repository path that shows the adapter.
	Evidence string
	// Verify holds the steps that settle an unknown cell.
	Verify string
	// Issue is the GitHub issue that tracks a gap or planned work.
	Issue int
}

const (
	issueCodexHooks  = 1228
	issueElicitation = 1229
	issueHostedHooks = 1230
)

const (
	evidenceHooks       = "skill/engram/hooks/hooks.json"
	evidenceDeployGuide = "docs-site/src/content/docs/guides/deploy.md"

	verifyCodexPrimer = "Run engram setup --apply with Codex on PATH, start a Codex session in a git repository, " +
		"and look for the heading 'engram session primer' in the session context."
	verifyCodexNudge = "Run engram setup --apply with Codex on PATH, let Codex edit a file in a git repository, " +
		"and look for the engram capture nudge in the session context."
	verifyCodexHooks = "Run the session-primer and capture-nudge steps. This cell is supported when both hooks run."

	verifyElicitation = "Store a test record, call archive_memory on it from the client, and decline the form. " +
		"The form must appear, and the record must stay unarchived."
)

// declarations is the declared table, grouped by capability.
var declarations = []Declaration{
	{Client: ClientClaudeCode, Capability: CapMCPTools, Level: LevelSupported, Adapter: "claude mcp add, run by engram setup", Evidence: "internal/setup/claudecode.go"},
	{Client: ClientCodex, Capability: CapMCPTools, Level: LevelSupported, Adapter: "codex mcp add, run by engram setup", Evidence: "internal/setup/codex.go"},
	{Client: ClientOpenCode, Capability: CapMCPTools, Level: LevelPartial, Adapter: "opencode mcp add, run by engram setup, probably for the current project only", Evidence: "internal/setup/opencode.go", Issue: 884},
	{Client: ClientGeneric, Capability: CapMCPTools, Level: LevelPartial, Adapter: "an MCP configuration that engram setup prints and the user installs", Evidence: "internal/setup/generic.go", Issue: 656},
	{Client: ClientClaudeAI, Capability: CapMCPTools, Level: LevelSupported, Adapter: "the remote MCP endpoint with OAuth, added as a custom connector", Evidence: evidenceDeployGuide},
	{Client: ClientChatGPT, Capability: CapMCPTools, Level: LevelSupported, Adapter: "the remote MCP endpoint with OAuth, added as a custom connector", Evidence: evidenceDeployGuide},

	{Client: ClientClaudeCode, Capability: CapSessionPrimer, Level: LevelSupported, Adapter: "the SessionStart hook of the plugin", Evidence: evidenceHooks},
	{Client: ClientCodex, Capability: CapSessionPrimer, Level: LevelUnknown, Adapter: "the SessionStart hook of the plugin, installed into Codex", Evidence: evidenceHooks, Verify: verifyCodexPrimer, Issue: issueCodexHooks},
	{Client: ClientOpenCode, Capability: CapSessionPrimer, Level: LevelNone, Issue: 732},
	{Client: ClientGeneric, Capability: CapSessionPrimer, Level: LevelNone, Issue: 656},
	{Client: ClientClaudeAI, Capability: CapSessionPrimer, Level: LevelNone, Issue: issueHostedHooks},
	{Client: ClientChatGPT, Capability: CapSessionPrimer, Level: LevelNone, Issue: issueHostedHooks},

	{Client: ClientClaudeCode, Capability: CapCaptureNudge, Level: LevelSupported, Adapter: "the PostToolUse hook of the plugin", Evidence: evidenceHooks},
	{Client: ClientCodex, Capability: CapCaptureNudge, Level: LevelUnknown, Adapter: "the PostToolUse hook of the plugin, installed into Codex", Evidence: evidenceHooks, Verify: verifyCodexNudge, Issue: issueCodexHooks},
	{Client: ClientOpenCode, Capability: CapCaptureNudge, Level: LevelNone, Issue: 732},
	{Client: ClientGeneric, Capability: CapCaptureNudge, Level: LevelNone, Issue: 656},
	{Client: ClientClaudeAI, Capability: CapCaptureNudge, Level: LevelNone, Issue: issueHostedHooks},
	{Client: ClientChatGPT, Capability: CapCaptureNudge, Level: LevelNone, Issue: issueHostedHooks},

	{Client: ClientClaudeCode, Capability: CapSkills, Level: LevelSupported, Adapter: "the engram plugin, installed by engram setup", Evidence: "internal/setup/plugin.go"},
	{Client: ClientCodex, Capability: CapSkills, Level: LevelSupported, Adapter: "the engram plugin, installed by engram setup", Evidence: "internal/setup/plugin.go"},
	{Client: ClientOpenCode, Capability: CapSkills, Level: LevelSupported, Adapter: "a native copy of the skills, written by engram setup", Evidence: "internal/setup/opencode.go"},
	{Client: ClientGeneric, Capability: CapSkills, Level: LevelPartial, Adapter: "the skill text in the JSON report of engram setup, which the user installs", Evidence: "cmd/engram/setup.go", Issue: 656},
	{Client: ClientClaudeAI, Capability: CapSkills, Level: LevelPartial, Adapter: "the plugin marketplace of this repository, which the user adds by hand", Evidence: evidenceDeployGuide, Issue: 1059},
	{Client: ClientChatGPT, Capability: CapSkills, Level: LevelNone, Issue: 1059},

	{Client: ClientClaudeCode, Capability: CapFormElicitation, Level: LevelUnknown, Adapter: "the consent gate of the server", Evidence: "internal/server/consent.go", Verify: verifyElicitation, Issue: issueElicitation},
	{Client: ClientCodex, Capability: CapFormElicitation, Level: LevelUnknown, Adapter: "the consent gate of the server", Evidence: "internal/server/consent.go", Verify: verifyElicitation, Issue: issueElicitation},
	{Client: ClientOpenCode, Capability: CapFormElicitation, Level: LevelUnknown, Adapter: "the consent gate of the server", Evidence: "internal/server/consent.go", Verify: verifyElicitation, Issue: issueElicitation},
	{Client: ClientGeneric, Capability: CapFormElicitation, Level: LevelUnknown, Adapter: "the consent gate of the server", Evidence: "internal/server/consent.go", Verify: verifyElicitation, Issue: issueElicitation},
	{Client: ClientClaudeAI, Capability: CapFormElicitation, Level: LevelUnknown, Adapter: "the consent gate of the server", Evidence: "internal/server/consent.go", Verify: verifyElicitation, Issue: issueElicitation},
	{Client: ClientChatGPT, Capability: CapFormElicitation, Level: LevelUnknown, Adapter: "the consent gate of the server", Evidence: "internal/server/consent.go", Verify: verifyElicitation, Issue: issueElicitation},

	{Client: ClientClaudeCode, Capability: CapHostHooks, Level: LevelSupported, Adapter: "the hook tree of the plugin", Evidence: evidenceHooks},
	{Client: ClientCodex, Capability: CapHostHooks, Level: LevelUnknown, Adapter: "the hook tree of the plugin, installed into Codex", Evidence: evidenceHooks, Verify: verifyCodexHooks, Issue: issueCodexHooks},
	{Client: ClientOpenCode, Capability: CapHostHooks, Level: LevelNone, Issue: 732},
	{Client: ClientGeneric, Capability: CapHostHooks, Level: LevelNone, Issue: 656},
	{Client: ClientClaudeAI, Capability: CapHostHooks, Level: LevelNone, Issue: issueHostedHooks},
	{Client: ClientChatGPT, Capability: CapHostHooks, Level: LevelNone, Issue: issueHostedHooks},

	{Client: ClientClaudeCode, Capability: CapRuleJudge, Level: LevelPlanned, Issue: 1085},
	{Client: ClientCodex, Capability: CapRuleJudge, Level: LevelNone, Issue: issueCodexHooks},
	{Client: ClientOpenCode, Capability: CapRuleJudge, Level: LevelNone, Issue: 732},
	{Client: ClientGeneric, Capability: CapRuleJudge, Level: LevelNone, Issue: 656},
	{Client: ClientClaudeAI, Capability: CapRuleJudge, Level: LevelNone, Issue: issueHostedHooks},
	{Client: ClientChatGPT, Capability: CapRuleJudge, Level: LevelNone, Issue: issueHostedHooks},

	{Client: ClientClaudeCode, Capability: CapReviewSurface, Level: LevelPlanned, Issue: 1090},
	{Client: ClientCodex, Capability: CapReviewSurface, Level: LevelPlanned, Issue: 1083},
	{Client: ClientOpenCode, Capability: CapReviewSurface, Level: LevelPlanned, Issue: 1083},
	{Client: ClientGeneric, Capability: CapReviewSurface, Level: LevelPlanned, Issue: 1083},
	{Client: ClientClaudeAI, Capability: CapReviewSurface, Level: LevelPlanned, Issue: 1083},
	{Client: ClientChatGPT, Capability: CapReviewSurface, Level: LevelPlanned, Issue: 1083},

	{Client: ClientClaudeCode, Capability: CapEventsConsumer, Level: LevelPlanned, Issue: 1061},
	{Client: ClientCodex, Capability: CapEventsConsumer, Level: LevelPlanned, Issue: 1061},
	{Client: ClientOpenCode, Capability: CapEventsConsumer, Level: LevelPlanned, Issue: 1061},
	{Client: ClientGeneric, Capability: CapEventsConsumer, Level: LevelPlanned, Issue: 1061},
	{Client: ClientClaudeAI, Capability: CapEventsConsumer, Level: LevelPlanned, Issue: 1061},
	{Client: ClientChatGPT, Capability: CapEventsConsumer, Level: LevelPlanned, Issue: 1061},

	{Client: ClientClaudeCode, Capability: CapObservation, Level: LevelPlanned, Issue: 1084},
	{Client: ClientCodex, Capability: CapObservation, Level: LevelNone, Issue: issueCodexHooks},
	{Client: ClientOpenCode, Capability: CapObservation, Level: LevelNone, Issue: 732},
	{Client: ClientGeneric, Capability: CapObservation, Level: LevelNone, Issue: 656},
	{Client: ClientClaudeAI, Capability: CapObservation, Level: LevelNone, Issue: issueHostedHooks},
	{Client: ClientChatGPT, Capability: CapObservation, Level: LevelNone, Issue: issueHostedHooks},
}

// Clients returns the declared clients in display order.
func Clients() []Client { return slices.Clone(clients) }

// Capabilities returns the declared capability IDs in display order.
func Capabilities() []string { return slices.Clone(capabilities) }

// Declarations returns the declared table.
func Declarations() []Declaration { return slices.Clone(declarations) }

// ClientByID looks up a declared client by its ID.
func ClientByID(id string) (Client, bool) {
	i := slices.IndexFunc(clients, func(c Client) bool { return c.ID == id })
	if i < 0 {
		return Client{}, false
	}
	return clients[i], true
}

// DeclarationFor returns the declaration of one capability in one client.
func DeclarationFor(client, capability string) (Declaration, bool) {
	return findDeclaration(declarations, client, capability)
}

func findDeclaration(set []Declaration, client, capability string) (Declaration, bool) {
	i := slices.IndexFunc(set, func(d Declaration) bool { return d.Client == client && d.Capability == capability })
	if i < 0 {
		return Declaration{}, false
	}
	return set[i], true
}

var kebabCase = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ValidateClients rejects a client registry that is incomplete or that
// claims more than it shows. internal/surfacesgen calls it before it
// writes anything.
func ValidateClients() error {
	return validateClientSet(clients, declarations)
}

// validateClientSet implements ValidateClients over any clients and table,
// so a test can change a copy.
func validateClientSet(clients []Client, set []Declaration) error {
	ids := make(map[string]bool, len(clients))
	for _, c := range clients {
		if !kebabCase.MatchString(c.ID) {
			return fmt.Errorf("surfaces: client ID %q is not lowercase kebab-case", c.ID)
		}
		if ids[c.ID] {
			return fmt.Errorf("surfaces: duplicate client ID %q", c.ID)
		}
		ids[c.ID] = true
		if c.Name == "" || !tableText(c.Name) {
			return fmt.Errorf("surfaces: client %q: name %q must be one line of ASCII text without a table separator", c.ID, c.Name)
		}
	}
	seen := make(map[[2]string]bool, len(set))
	for _, d := range set {
		if err := validateDeclaration(d); err != nil {
			return fmt.Errorf("surfaces: client %q, capability %q: %w", d.Client, d.Capability, err)
		}
		pair := [2]string{d.Client, d.Capability}
		if !ids[d.Client] || !slices.Contains(capabilities, d.Capability) {
			return fmt.Errorf("surfaces: client %q, capability %q: not a declared pair", d.Client, d.Capability)
		}
		if seen[pair] {
			return fmt.Errorf("surfaces: client %q, capability %q: declared twice", d.Client, d.Capability)
		}
		seen[pair] = true
	}
	for _, c := range clients {
		for _, capability := range capabilities {
			if !seen[[2]string{c.ID, capability}] {
				return fmt.Errorf("surfaces: client %q, capability %q: no declaration", c.ID, capability)
			}
		}
	}
	return nil
}

// tableText reports whether text fits in one cell of a Markdown table.
func tableText(text string) bool {
	return !strings.ContainsFunc(text, func(r rune) bool { return r < ' ' || r > '~' || r == '|' })
}

func validateDeclaration(d Declaration) error {
	if !slices.Contains(levels, d.Level) {
		return fmt.Errorf("unknown level %q", d.Level)
	}
	for _, text := range []string{d.Adapter, d.Evidence, d.Verify} {
		if !tableText(text) {
			return fmt.Errorf("%q must be one line of ASCII text without a table separator", text)
		}
	}
	switch d.Level {
	case LevelSupported, LevelPartial:
		// No rule judge is released. The change that ships one (#1085)
		// removes this check, and then ruleEnforcementLine needs a text for
		// partial.
		if d.Capability == CapRuleJudge {
			return fmt.Errorf("level %q, but no rule judge is released", d.Level)
		}
		if d.Adapter == "" {
			return fmt.Errorf("level %q names no adapter", d.Level)
		}
		if d.Evidence == "" {
			return fmt.Errorf("level %q names no evidence", d.Level)
		}
	case LevelNone, LevelPlanned:
		if d.Adapter != "" {
			return fmt.Errorf("level %q names the adapter %q", d.Level, d.Adapter)
		}
	case LevelUnknown:
		if d.Adapter == "" {
			return fmt.Errorf("level %q names no adapter", d.Level)
		}
		if d.Verify == "" {
			return fmt.Errorf("level %q names no verification steps", d.Level)
		}
	}
	if d.Level != LevelSupported && d.Issue <= 0 {
		return fmt.Errorf("level %q names no issue", d.Level)
	}
	return nil
}

// RuleEnforcementLine is the line that goes with the rules shown in one
// client. It is empty for a client that enforces rules at tool time. An
// empty or undeclared clientID gives the line for a client that is not
// known.
func RuleEnforcementLine(clientID string) string {
	return ruleEnforcementLine(declarations, clientID)
}

func ruleEnforcementLine(set []Declaration, clientID string) string {
	const follow = " You must follow them yourself."
	d, ok := findDeclaration(set, clientID, CapRuleJudge)
	switch {
	case !ok:
		return "Rule enforcement: this client is not known to enforce these rules at tool time." + follow
	case d.Level == LevelSupported:
		return ""
	case d.Level == LevelNone || d.Level == LevelPlanned:
		return "Rule enforcement: " + clientID + " does not enforce these rules at tool time." + follow
	default:
		return "Rule enforcement: " + clientID + " is not known to enforce these rules at tool time." + follow
	}
}

// RuleEnforcementSentence says which clients enforce rules at tool time.
func RuleEnforcementSentence() string {
	return ruleEnforcementSentence(declarations)
}

func ruleEnforcementSentence(set []Declaration) string {
	var enforcing []string
	for _, d := range set {
		if d.Capability == CapRuleJudge && d.Level == LevelSupported {
			enforcing = append(enforcing, d.Client)
		}
	}
	if len(enforcing) == 0 {
		return "No client enforces rules at tool time, so the agent must follow them itself."
	}
	return "These clients enforce rules at tool time: " + strings.Join(enforcing, ", ") +
		". In every other client the agent must follow them itself."
}
