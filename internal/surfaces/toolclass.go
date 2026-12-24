// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package surfaces

import "fmt"

// Class is one operation's blast-radius classification: the four MCP
// ToolAnnotations hints, expressed as plain bools. go-sdk v1.7.0's
// mcp.ToolAnnotations models DestructiveHint/OpenWorldHint as *bool
// (nil defaults to the spec's true) and ReadOnlyHint/IdempotentHint as
// bare bool — that pointer-vs-value wire shape is a translation concern
// for internal/server's annotationsFor, not a taxonomy concern for this
// stdlib-only leaf package, so every field here is a plain bool.
type Class struct {
	// ReadOnly is true when the operation never modifies environment
	// state.
	ReadOnly bool
	// Destructive is true only if the operation may remove or overwrite
	// existing data under some valid invocation, rather than purely
	// adding to it — D-09's conservative stance: false only when EVERY
	// valid invocation is purely additive. Meaningful only when ReadOnly
	// is false.
	Destructive bool
	// Idempotent is true only if calling the operation repeatedly with
	// the same arguments has no additional effect on the environment
	// under EVERY valid invocation (D-09).
	Idempotent bool
	// OpenWorld is false on every row except fetch_source: engram is a closed
	// memory domain, never an "open world of external entities" (D-10).
	// go-sdk's OpenWorldHint defaults to true when unset (nil), so this
	// field exists to be explicitly written, never omitted.
	OpenWorld bool
}

// Operation ties one blast-radius Class to its name on each of the two
// lanes that read this table: the MCP tool name and the CLI command name.
// Both key columns coexist because D-11 requires one taxonomy across two
// lanes whose names do not coincide (MCP registers search_memory, the CLI
// registers search) and because several operations exist on only one
// lane: delete_all has no CLI verb, deliberately and permanently (change
// cli-parity: no command deletes every record); the operator commands
// (reindex, migrate-remap-owner, prune-expired, summarize-missing,
// backfill-short-ids) and the bare self-describe invocation have no MCP
// tool at all. Every other MCP tool names its client-tier CLI verb in the
// same row, so the two lanes share one classification by construction. An empty string in either column means "this operation has
// no counterpart on that lane" — never "unclassified": every declared row
// carries a real, deliberately-chosen Class.
type Operation struct {
	MCPTool string
	// CLICommand is the command's qualified path relative to the binary
	// (D-01): a top-level command's bare name ("reindex"), or a nested
	// leaf's space-joined path ("spine-review scan") — never a bare cobra
	// Use name for a nested command, which would collide with any other
	// leaf sharing that name under a different group.
	CLICommand string
	Class      Class
}

// operations is the declared registry — the single source both
// internal/server's mcp.ToolAnnotations wiring and (a later plan's)
// engram catalog blast-radius column compose from. Every row applies
// D-09's conservative stance: a hint is true only if it holds under every
// valid invocation. The three worked examples CONTEXT.md names by hand —
// store_memory/schedule_memory not idempotent, update_memory destructive,
// supersede_memory not destructive — are spot-checked in toolclass_test.go.
var operations = []Operation{
	{
		MCPTool: "store_memory", CLICommand: "store",
		// idempotency_key is OPTIONAL: an unkeyed repeat creates a second,
		// distinct record, so Idempotent cannot be true under every valid
		// invocation.
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: false, OpenWorld: false},
	},
	{
		MCPTool: "schedule_memory", CLICommand: "schedule",
		// Same idempotency_key-is-optional reasoning as store_memory.
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: false, OpenWorld: false},
	},
	{
		MCPTool: "search_memory", CLICommand: "search",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "list_memory", CLICommand: "list",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "list_scheduled", CLICommand: "scheduled",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "get_memory", CLICommand: "get",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "update_memory", CLICommand: "update",
		// Destructive: replaces content in place (CONTEXT.md's worked
		// example). Idempotent: repeating the SAME replace call twice
		// leaves the record in the same end state both times.
		Class: Class{ReadOnly: false, Destructive: true, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "delete_memory", CLICommand: "delete",
		// Destructive: a genuine, permanent removal — unlike
		// supersede_memory, no history is preserved. Idempotent: repeating
		// a delete against an already-removed id has no ADDITIONAL effect
		// on the environment (REST DELETE's idempotency contract), even
		// though the repeat itself is rejected as not-found.
		Class: Class{ReadOnly: false, Destructive: true, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "delete_all", CLICommand: "",
		// Same REST-DELETE-style idempotency reasoning as delete_memory,
		// applied to a whole scope: once cleared, repeating removes
		// nothing further.
		Class: Class{ReadOnly: false, Destructive: true, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "store_discovery", CLICommand: "store-discovery",
		// No idempotency_key exists on this tool at all: the omit-id path
		// always creates a new record, even called twice identically, so
		// Idempotent cannot be true under every valid invocation.
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: false, OpenWorld: false},
	},
	{
		MCPTool: "search_discovery", CLICommand: "search-discovery",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// list_due (server-worker-due-detection): a plain read of the
		// caller's own due records, same stance as list_scheduled.
		MCPTool: "list_due", CLICommand: "due",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// mark_due: acknowledge, snooze or done. It writes only server-owned
		// due keys and, for snooze, not_before. It never writes or
		// erases content, tags or the vector, so it is not destructive.
		// Idempotent: a repeat of acknowledge or done reports already_* and
		// writes nothing, and a repeat of the same snooze ends in the same
		// state. The CLI splits it into three verbs; the "due snooze" and
		// "due done" rows below are its CLI-only siblings.
		MCPTool: "mark_due", CLICommand: "due ack",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "fetch_source", CLICommand: "fetch",
		// The one open-world row: the call reads a page outside engram. It
		// writes nothing, so it is read-only, and a repeat changes nothing.
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: true},
	},
	{
		MCPTool: "set_visibility", CLICommand: "set-visibility",
		// Destructive: false — unlike update_memory, this only flips a
		// boolean visibility flag; content, tags, and the vector are
		// untouched, and the change is always reversible by calling again.
		// Idempotent: repeating with the same `shared` value leaves state
		// unchanged.
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "supersede_memory", CLICommand: "supersede",
		// Destructive: false (CONTEXT.md's worked example) — additive
		// under all inputs, history preserved, target soft-hidden never
		// deleted. Idempotent: true — structurally: the "single live
		// head" invariant rejects a second call targeting an
		// already-superseded record, so an identical repeat creates no
		// second record. (This verb has supported an optional
		// idempotency_key since milestone 2026-08-12.01 03.1 — a
		// same-key replay short-circuits before that structural check
		// ever runs — but the structural invariant above is what makes
		// Idempotent true even for a caller who never passes one.)
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "store_rule", CLICommand: "store-rule",
		// Same no-idempotency_key reasoning as store_discovery: the
		// omit-id path always creates a new rule record.
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: false, OpenWorld: false},
	},
	{
		MCPTool: "list_rules", CLICommand: "rules",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// archive_memory (milestone 2026-09-25.01 Phase 3, D-06/D-16): the
		// MCP-tool row for the SAME reasoning the "spine-review archive"
		// CLI-only row below already carries — neither reads, writes, nor
		// erases content, tags, or the vector, and it is exactly reversible
		// by restore_memory. Destructive: false rests on the same
		// set_visibility precedent that row cites. Idempotent: true —
		// archiving an already-archived id reports the already_archived
		// outcome and issues no write.
		MCPTool: "archive_memory", CLICommand: "archive",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// restore_memory is archive_memory's exact inverse — see the row
		// immediately above. Idempotent: true — restoring a never-archived
		// id reports the not_archived outcome and mutates nothing.
		MCPTool: "restore_memory", CLICommand: "restore",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// related_memories (milestone 2026-09-25.01 Phase 3, D-23): a plain
		// read over the id-neighbourhood core — no write RPC, same stance
		// as search_discovery/list_rules above.
		MCPTool: "related_memories", CLICommand: "related",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// list_tags (milestone 2026-09-25.01 Phase 3 plan 03-06, D-23): a
		// plain read over the scope tag-count core — no write RPC, same
		// stance as related_memories/list_rules above.
		MCPTool: "list_tags", CLICommand: "tags",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},

	// CLI-only operations: no MCP tool exists for any of these, so
	// MCPTool is deliberately empty. Classified by the same conservative
	// stance as the MCP rows above.
	{
		// The CLI-only siblings of mark_due (its row above carries "due
		// ack"). due snooze is not idempotent: --for takes its time from the
		// clock, so a repeat of the same command moves not_before again.
		MCPTool: "", CLICommand: "due snooze",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: false, OpenWorld: false},
	},
	{
		MCPTool: "", CLICommand: "due done",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "", CLICommand: "reindex",
		// Additive: re-embeds into a NEW (new-dimension) collection,
		// leaving the source collection untouched. Idempotent: the
		// command itself documents skipping "points already present in
		// the target with identical content (cheap restart of an
		// interrupted reindex)".
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "", CLICommand: "migrate-remap-owner",
		// Destructive: overwrites the owner field on existing records in
		// place (the old owner value is not retained). Idempotent:
		// re-running finds no records still matching the stale --from
		// value once they have been remapped to --to.
		Class: Class{ReadOnly: false, Destructive: true, Idempotent: true, OpenWorld: false},
	},
	{
		// scope is a command group: a bare `engram scope` shows its help
		// and runs nothing, as the bare spine-review group does.
		MCPTool: "", CLICommand: "scope",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "", CLICommand: "scope move",
		// Destructive: overwrites the scope of existing records in place.
		// Idempotent: a second run finds no record in the old scopes.
		Class: Class{ReadOnly: false, Destructive: true, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "", CLICommand: "prune-expired",
		// Destructive: permanent deletion of lapsed records. Idempotent:
		// already-pruned records are not found again; a repeat removes
		// nothing further.
		Class: Class{ReadOnly: false, Destructive: true, Idempotent: true, OpenWorld: false},
	},
	{
		// setup detects installed agent runtimes and registers engram as
		// an MCP server on each (02-CONTEXT.md D-13). The three runtime
		// CLIs do NOT behave uniformly on an existing "engram" entry —
		// live-probed 2026-09-08 (03-RESEARCH.md Pitfall 1) after this
		// row previously (incorrectly) asserted all three overwrite:
		// `codex mcp add` and `opencode mcp add` overwrite an existing
		// entry silently (confirmed by config-file diff after a changed
		// --url); `claude mcp add` REFUSES with exit 1 ("already exists")
		// at every scope and has no --force/--overwrite/--replace flag.
		// Because there is no non-destructive way to make claude-code's
		// registration idempotent (no force flag, and reading a
		// runtime's config file is forbidden by this phase's central
		// constraint), engram clears claude-code's slot with a tolerant
		// `claude mcp remove` before the fatal `claude mcp add`
		// (internal/setup/claudecode.go). Destructive: true — a
		// remove-then-add sequence is STRICTLY MORE destructive than a
		// silent overwrite (it has a window with no registration at all),
		// so the table's own conservative rule ("false only when EVERY
		// valid invocation is purely additive") still forces true, now
		// for a stronger reason than the original (false) uniform-
		// overwrite claim. Idempotent: true — this is now REACHABLE
		// rather than merely asserted: a re-run against an already-
		// correct entry reports already-correct and writes nothing
		// further, proven for claude-code by
		// TestApplyConvergesClaudeCode (internal/setup/apply_test.go).
		MCPTool: "", CLICommand: "setup",
		Class: Class{ReadOnly: false, Destructive: true, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "", CLICommand: "summarize-missing",
		// Additive: only fills an EMPTY summary field; the command
		// documents that "records that already have a summary ... are
		// skipped", so an existing summary is never overwritten.
		// Idempotent for the same reason.
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "", CLICommand: "backfill-short-ids",
		// Additive: "Assign a short_id to every memory that LACKS one" —
		// an already-backfilled record's short_id is never touched.
		// Idempotent for the same reason.
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// Reads the fetch allowlist of the server. Unlike fetch, it starts
		// no outbound request.
		MCPTool: "", CLICommand: "fetch-hosts",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		MCPTool: "", CLICommand: "version",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// Describes the binary itself; it never dials a server.
		MCPTool: "", CLICommand: "catalog",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// The terminal console sends only read RPCs.
		MCPTool: "", CLICommand: "tui",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// The session primer sends only read RPCs (ListRules, ListMemories),
		// like list.
		MCPTool: "", CLICommand: "prime",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// Writes the caller's own login cache entry and may register a
		// client at the issuer, so not read-only; it only adds or replaces
		// its own entry, so not destructive. Each run issues new tokens,
		// so not idempotent. OpenWorld stays false (D-10), as for setup,
		// which also drives an external system.
		MCPTool: "", CLICommand: "login",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: false, OpenWorld: false},
	},
	{
		// Removes the caller's own cache entry and the client login itself
		// registered; nothing it removes is memory, and engram login
		// restores it. Not destructive, so it runs at once instead of
		// previewing under the --apply gate. A second run finds nothing to
		// remove: idempotent. OpenWorld stays false (D-10).
		MCPTool: "", CLICommand: "logout",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// Found missing during plan 02-05: buildCatalog emits a "serve" entry
		// (rootCmd.AddCommand(serveCmd, versionCmd), root.go) that this table
		// never classified, which the both-directions catalog gate
		// (TestCatalogBlastRadiusMatchesToolClasses) turns into a hard
		// failure rather than a silently-omitted classification.
		// ReadOnly: false — serving ensures the configured Qdrant collection
		// exists (server.StoreFromEnv/ensureStoreFromConfig may CREATE it),
		// and every mutating MCP/Connect call an agent makes for the
		// server's whole lifetime runs through this command; it is not a
		// pure read. Destructive: false — starting the listener does not
		// itself remove or overwrite existing data (each request it serves
		// carries its own, separately classified, blast radius). Idempotent:
		// false under D-09's "every valid invocation" test — running it a
		// second time with the same --listen-addr does not leave the
		// environment unchanged; it fails to bind the already-held port, a
		// genuine additional effect, not a no-op repeat.
		MCPTool: "", CLICommand: "serve",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: false, OpenWorld: false},
	},
	{
		// engram worker. ReadOnly: false, because the due job stamps
		// the due_noticed keys. Destructive: false, because its job store
		// (internal/worker/jobstore.go) has no create, supersede, archive,
		// restore or delete method, and its allowlist holds only those two
		// server-owned keys. Idempotent: false for the reason of serve
		// above: a second worker on the same ENGRAM_WORKER_LISTEN_ADDR fails
		// to bind.
		MCPTool: "", CLICommand: "worker",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: false, OpenWorld: false},
	},
	{
		// Same missing-row discovery as "serve" above: migrateSetOwnerCmd
		// (migrate.go) is a live, non-Hidden rootCmd.AddCommand registration
		// — cobra's Deprecated field only prints a warning, it does not hide
		// the command from root.Commands() or from buildCatalog's traversal.
		// migrate-set-owner is the deprecated alias for
		// `migrate-remap-owner --from-missing --to <owner>`: unlike
		// migrate-remap-owner's general --from/--from-anon forms (which CAN
		// overwrite an existing non-empty owner and are Destructive: true),
		// this alias's own doc comment states it is scoped to "memory
		// records written before per-actor isolation (which carry no owner
		// key)" and is "One-time, idempotent" — it only ever fills an EMPTY
		// owner field, the same additive reasoning as summarize-missing and
		// backfill-short-ids above.
		MCPTool: "", CLICommand: "migrate-set-owner",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// migrate is Phase 4's forward v0->v1 sweep (04-03-PLAN.md D-16):
		// additive-only — migrate.CheckAdditive refuses the whole call if
		// a registered step's declared key set does not match what it
		// actually adds — yet it still previews by default and mutates
		// only under --apply via registerDestructive, the same
		// preview/apply contract a destructive command gets. Destructive:
		// false is the point of the generalization: registerDestructive's
		// admission gate is `!ReadOnly`, not `Destructive`, so an
		// additive command can still earn the preview/apply choke point.
		// Idempotent: a record already at CurrentVersion is untouched by
		// a re-run.
		MCPTool: "", CLICommand: "migrate",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// migrate status reports Store.MigrateStatus's server-side
		// version-distribution histogram — never a mutating Qdrant RPC.
		// Idempotent: repeating the same status call against unchanged
		// data reports the same distribution.
		MCPTool: "", CLICommand: "migrate status",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// migration-status is the CLIENT-tier sibling of "migrate status"
		// (07-06): the same whole-collection histogram, reached over the
		// Connect MigrateStatus RPC instead of a direct Qdrant dial. A
		// distinct row on a distinct command key — never a modification of
		// the operator-tier row above, which stays unchanged.
		MCPTool: "", CLICommand: "migration-status",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// migrate revert is the anti-additive counterpart to migrate: an
		// inverse MAY remove a payload key the forward step added, which
		// is exactly the destructive direction migrate itself never
		// takes. Guarded by a whole-range, zero-write PreviewRevert
		// preflight before any write (D-13) -- an irreversible or
		// unsupported-version range refuses the ENTIRE operation, never
		// a partial revert. Idempotent: a re-run against an already-
		// reverted (empty above-target) range touches zero records.
		MCPTool: "", CLICommand: "migrate revert",
		Class: Class{ReadOnly: false, Destructive: true, Idempotent: true, OpenWorld: false},
	},
	{
		// The bare `engram` self-describe invocation (no subcommand):
		// prints the catalog JSON and exits. CLICommand is the root
		// command's own Use ("engram") rather than empty, since
		// ValidateOperations rejects a row with both key columns empty.
		MCPTool: "", CLICommand: "engram",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// spine-review is the operator tier's first nested cobra group
		// (D-01) — a bare `engram spine-review` invocation runs nothing but
		// its own help (no RunE), the same read-only, non-destructive,
		// idempotent, closed-world shape as the bare root invocation above.
		MCPTool: "", CLICommand: "spine-review",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// spine-review scan reports an inventory of the memory spine —
		// counts, scopes and categories only, never a mutating Qdrant RPC
		// (T-03-07/T-03-24's mitigation). Idempotent: repeating the same
		// scan against unchanged data reports the same counts.
		MCPTool: "", CLICommand: "spine-review scan",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// spine-review verify classifies every stored citation into one of
		// four tiers — reads citations and the local filesystem, never a
		// mutating Qdrant RPC. Idempotent: repeating the same verify run
		// against unchanged data and an unchanged working tree reports the
		// same tier counts.
		MCPTool: "", CLICommand: "spine-review verify",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// spine-review consolidate reports ranked near-duplicate candidate
		// pairs using each record's already-stored vector — never a
		// mutating Qdrant RPC, never a merge, never a mutation on any path
		// (T-03-16's mitigation). Idempotent: repeating the same sweep
		// against unchanged data reports the same ranked pairs. Plan 03-05:
		// when ENGRAM_DECISIONS_PROVIDER is configured (default off, and
		// suppressible per-run via --no-verdicts), the optional advisory
		// verdict pass reads each candidate's stored summary and content
		// head and sends them to that configured decisions provider — the
		// row's ONLY outbound network effect — and writes nothing back to
		// Qdrant or anywhere else. A verdict's probabilities may vary run to
		// run (the provider's own non-determinism) without any change to
		// this classification's inputs, so ReadOnly/Destructive:false/
		// Idempotent/OpenWorld:false all still hold exactly as before.
		MCPTool: "", CLICommand: "spine-review consolidate",
		Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// spine-review archive sets ONE server-owned state key (archived_at)
		// via a targeted SetPayload. This is a RECORDED DECISION, not the
		// comfortable-but-false claim that this verb "removes nothing":
		// restore (the sibling row below) issues a real Qdrant DeletePayload
		// RPC for that same key (internal/store/store.go's
		// defaultDeletePayloadKeys). Destructive: false rests on the SAME
		// precedent set_visibility already occupies above in this table —
		// that row is Destructive: false while OVERWRITING a payload field,
		// on the recorded grounds that "content, tags, and the vector are
		// untouched, and the change is always reversible by calling again".
		// archive/restore satisfy that identical test: neither reads, writes
		// or erases content, tags or the vector, and each is EXACTLY
		// reversible by the other verb. This table's operative meaning is
		// therefore "removes or overwrites the record's CONTENT", not
		// "touches any payload byte". Idempotent: true — archiving an
		// already-archived record reports the "already" outcome and issues
		// no write (idempotent by value, not by re-stamping).
		MCPTool: "", CLICommand: "spine-review archive",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// spine-review restore is archive's exact inverse — see the archive
		// row immediately above for the full set_visibility precedent this
		// classification rests on. Idempotent: true — restoring a
		// never-archived record reports the "already" outcome and mutates
		// nothing.
		MCPTool: "", CLICommand: "spine-review restore",
		Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},
	},
	{
		// spine-review purge is the phase's sharpest edge: a genuine,
		// permanent removal of one or more records (never reversible, unlike
		// archive), gated on rule 7smp8vy9hr's extract-before-delete
		// precondition and D-11's preview/apply intersection. Destructive:
		// true routes it through registerDestructive (D-03's derivation),
		// which is the entire payoff of Phase 2's D-11 blast-radius table --
		// this command is BORN classified rather than retrofitted.
		// Idempotent: true -- re-running --apply with the same manifest
		// after a successful apply deletes nothing further (the already-
		// deleted ids are simply absent from the fresh re-derivation), the
		// same REST-DELETE-style idempotency reasoning delete_memory/
		// delete_all already carry in this table.
		MCPTool: "", CLICommand: "spine-review purge",
		Class: Class{ReadOnly: false, Destructive: true, Idempotent: true, OpenWorld: false},
	},
}

// classByTool/classByCommand are built once from operations, backing
// ClassForTool/ClassForCommand — the same declared-slice/
// built-once-derived-map/exported-lookup-function shape
// internal/config/registry.go's flagToDefault/FlagDefault uses.
var classByTool = func() map[string]Class {
	m := make(map[string]Class, len(operations))
	for _, op := range operations {
		if op.MCPTool != "" {
			m[op.MCPTool] = op.Class
		}
	}
	return m
}()

var classByCommand = func() map[string]Class {
	m := make(map[string]Class, len(operations))
	for _, op := range operations {
		if op.CLICommand != "" {
			m[op.CLICommand] = op.Class
		}
	}
	return m
}()

// Operations returns a defensive copy of the declared operation registry,
// in declaration order.
func Operations() []Operation {
	out := make([]Operation, len(operations))
	copy(out, operations)
	return out
}

// ClassForTool looks up an MCP tool's blast-radius Class by its registered
// name.
func ClassForTool(name string) (Class, bool) {
	c, ok := classByTool[name]
	return c, ok
}

// ClassForCommand looks up a CLI command's blast-radius Class by its
// qualified command path (D-01: a top-level command's bare cobra Use name,
// e.g. "reindex"; a nested leaf's space-joined path, e.g.
// "spine-review scan"; or, for the bare self-describe invocation, "engram").
func ClassForCommand(name string) (Class, bool) {
	c, ok := classByCommand[name]
	return c, ok
}

// ValidateOperations rejects the declared registry if it has a duplicate
// non-empty MCPTool, a duplicate non-empty CLICommand, or a row with both
// key columns empty (which would carry a Class attributable to no named
// operation on either lane).
func ValidateOperations() error {
	return validateOperationSet(operations)
}

// validateOperationSet implements ValidateOperations' checks over an
// arbitrary operation slice, so toolclass_test.go can exercise every
// failure mode against a throwaway set without mutating the package-level
// registry.
func validateOperationSet(set []Operation) error {
	seenTools := make(map[string]bool, len(set))
	seenCommands := make(map[string]bool, len(set))
	for _, op := range set {
		if op.MCPTool == "" && op.CLICommand == "" {
			return fmt.Errorf("surfaces: operation has both MCPTool and CLICommand empty")
		}
		if op.MCPTool != "" {
			if seenTools[op.MCPTool] {
				return fmt.Errorf("surfaces: duplicate MCPTool %q", op.MCPTool)
			}
			seenTools[op.MCPTool] = true
		}
		if op.CLICommand != "" {
			if seenCommands[op.CLICommand] {
				return fmt.Errorf("surfaces: duplicate CLICommand %q", op.CLICommand)
			}
			seenCommands[op.CLICommand] = true
		}
	}
	return nil
}
