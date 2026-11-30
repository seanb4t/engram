---
verdict: approve
phase: plan
reviewed_at: 2026-11-30T18:21:26+00:00
head: c40a158a47f11c3b8df492964fed4a2fae45edcb
round: 2
next_id: 19
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| open the issues for skills over MCP ... then let's start proposing a change for each one (skills over MCP part) | goal | The server declares the skills extension; skills/list returns every embedded skill; skills/get returns one skill by URI; Skill files are readable as resources; The skills surface follows the bearer gate; ENGRAM_MCP_SKILLS turns the skills surface off; The plugin ships no skills; The resources capability grants no notifications |
| The MCP server serves the embedded engram skills through the Skills over MCP extension. It answers `skills/list` and `skills/get`, and serves each skill file as a `skill://<name>/<path>` resource through `resources/read`. | what-changes | The server declares the skills extension; skills/list returns every embedded skill; skills/get returns one skill by URI; Skill files are readable as resources; The skills surface follows the bearer gate |
| The server advertises the `resources` capability with `listChanged` false and the `io.modelcontextprotocol/skills` extension, on both protocol generations. | what-changes | The server declares the skills extension; The resources capability grants no notifications |
| A new configuration key, `ENGRAM_MCP_SKILLS` (default `true`), turns the skills surface on or off. When it is `false`, the server advertises and serves exactly what it does today. | what-changes | ENGRAM_MCP_SKILLS turns the skills surface off |
| BREAKING for Claude Code plugin users: the plugin stops shipping `skills/`. It keeps the `SessionStart` and `PostToolUse` hooks and the `/engram-setup` command. Claude Code then loads the skills from the server. | what-changes | The plugin ships no skills |
| The skill files stay in `skill/engram/skills/` as the single source. The existing vendored embed (`internal/skills/data`) feeds both `engram setup` and the server. | what-changes | skills/list returns every embedded skill; Skill files are readable as resources |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

| id | severity | disposition | reason | ticket |
|---|---|---|---|---|
| R-3 | should-fix | deferred | Decide logs these rows: none of them changes the behaviour or meets a requirement of the change | https://github.com/seanb4t/engram/issues/1062 |
| R-14 | suggestion | deferred | Decide logs these rows: none of them changes the behaviour or meets a requirement of the change | https://github.com/seanb4t/engram/issues/1062 |
| R-15 | suggestion | deferred | Decide logs these rows: none of them changes the behaviour or meets a requirement of the change | https://github.com/seanb4t/engram/issues/1062 |
| R-16 | suggestion | deferred | Decide logs these rows: none of them changes the behaviour or meets a requirement of the change | https://github.com/seanb4t/engram/issues/1062 |

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | b1013d063fab50b05a7ff7cef9bb498d35839a25 | bbca31be3b6ef4a8030bbacaa88ec6b01f6db22098cbee8de4dff6f1ce83ecce | 4e86d5d9d63a | changes-requested | 18 | 0 | 0 | 0 |  |
| 2 | plan | check | c40a158a47f11c3b8df492964fed4a2fae45edcb | 735ede890fc1474349748ad8e787acef277613f8610fab6b44c5f2f284d814d5 | d4c21a1f0a1f | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-skills/spec.md","Requirement: ENGRAM_MCP_SKILLS turns the skills surface off"],"Calls to `skills/list`, `skills/get` and `resources/read` SHALL then get the method-not-found error."] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  |  | No decision produces the method-not-found error that the skills-off requirement states. go-sdk answers resources/read with resource-not-found when no resource is registered, and answers an unknown legacy method with HTTP 400. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-skills/spec.md","Requirement: skills/list returns every embedded skill"],"Each entry SHALL carry the frontmatter `name` and `description`."] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  |  | D1 builds each entry from internal/skills.Skill, which has the directory name, files and engram-summary but no frontmatter description or name. The package deliberately never parses description, because curating-spine's description does not parse as YAML. |
| R-3 | 1 | 1 | should-fix | in-change | next-change | ["artifact",["design.md","Reuse"],"The skill move updates `Taskfile.yaml` (`skills:vendor`), `.licenserc.yaml` and"] | deferred | ticket: https://github.com/seanb4t/engram/issues/1062; reason: Decide logs these rows: none of them changes the behaviour or meets a requirement of the change |  |  |  | D6 and Reuse list Taskfile, .licenserc.yaml and the drift test as all that follows the move. The surfaces generator and three tests also read skill/engram/skills paths, so task surfaces:gen and those tests break once the move lands. |
| R-4 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["proposal.md","What Changes"],"Any change to what `engram setup` installs for Codex, opencode and the other runtimes."] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  | scope? beyond-scope 0.85 | skill/engram/ is also the Codex plugin that engram setup installs for its skills. D6 strips skills from that plugin too, which changes what setup installs for Codex. The proposal puts that out of scope and marks the break for Claude Code users only. |
| R-5 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-skills/spec.md","Requirement: ENGRAM_MCP_SKILLS turns the skills surface off"],"`skills/get` and `resources/read` SHALL then get the method-not-found error."] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  |  | With ENGRAM_MCP_SKILLS false, go-sdk v1.8.0 still routes resources/read and answers it with the -32602 resource-not-found error, not method-not-found; no task adds a guard or tests the off path for the three methods. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-skills/spec.md","Requirement: skills/list returns every embedded skill"],"Each entry SHALL carry the frontmatter `name` and"] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  |  | The spec requires each skills/list entry to carry the frontmatter description, but internal/skills deliberately never parses description because the curating-spine description is not valid YAML; no task creates the extraction or asserts the value. |
| R-7 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-skills/spec.md","Requirement: skills/list returns every embedded skill"],"Each entry's `uri` SHALL be `skill://<name>/SKILL.md`, where `<name>` is"] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  |  | The listed URI must use the frontmatter name, but Inventory's Skill.Name is the directory name and walkSkills discards the parsed frontmatter name; no task enforces or tests that the two agree. |
| R-8 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: `ENGRAM_MCP_SKILLS`, default `true`"],"`charts/engram/values.yaml` with the env rendering beside the other `ENGRAM_MCP_*` keys, and a row"] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  | severity? blocker 0.71 | The chart pattern D5 copies renders an ENGRAM_MCP_* key with a with-block, which drops a boolean false; memory.mcpSkills=false then renders no env var and the server default true wins, so the documented rollback does nothing. Task 2.2 checks no false render. |
| R-9 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/mcp-transport/spec.md","Requirement: The resources capability grants no notifications"],"resource-list changes SHALL complete at once, grant no subscription and hold no connection open."] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  | severity? blocker 0.62 | Task 3.4 proves that a listen holds no connection open and that shutdown finishes with skills on by TestServeAllShutdownDeadline, which serves a plain /hold mux and never builds newMCPServer, so it passes with a resource listen that hangs. |
| R-10 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-skills/spec.md","Scenario: Read SKILL.md"],"the content equals the embedded `curating-memory/SKILL.md` byte for byte, with `mimeType` `text/markdown`"] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  |  | The Read SKILL.md scenario requires mimeType text/markdown, and task 3.3 plans only byte equality and the missing file, so a resource registered with no MIMEType passes. |
| R-11 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-skills/spec.md","Scenario: Plugin contents"],"it contains `hooks/` and `commands/` and contains no `skills/` directory"] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  |  | The Plugin contents scenario requires hooks/ and commands/ to be present, and TestPluginShipsNoSkills asserts only that skills/ is absent, so a move that also deletes commands/ passes. |
| R-12 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"rendering in `charts/engram/templates/memory-mcp.yaml`."] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  |  | Reuse cites ENGRAM_SUMMARY_ON_WRITE's chart value and its env rendering in memory-mcp.yaml. The chart has no value for that key, and env vars are rendered in _helpers.tpl under memory.mcp* keys, not a nested mcp.skills. |
| R-13 | 1 | 1 | suggestion | in-change |  | ["artifact",["proposal.md","What Changes"],"The skill files stay in `skill/engram/skills/` as the single source."] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  | severity? should-fix 0.75 | The proposal and the design Goals name skill/engram/skills/ as the source that stays, but D6 moves the canonical files to skills/engram/. |
| R-14 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Open Questions"],"Does Claude Code then show the engram skills? Test it by hand after the server ships."] | deferred | ticket: https://github.com/seanb4t/engram/issues/1062; reason: Decide logs these rows: none of them changes the behaviour or meets a requirement of the change |  |  |  | The open question asks whether Claude Code shows the skills when the server is registered while the plugin is installed. Task 5.2 already assumes one answer: each skill appears once, from the server. |
| R-15 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"Every digest in a `skills/list` entry equals the SHA-256 of the bytes that `resources/read`"] | deferred | ticket: https://github.com/seanb4t/engram/issues/1062; reason: Decide logs these rows: none of them changes the behaviour or meets a requirement of the change |  |  | severity? blocker 0.61 | I1 and I2 are tested only over the five fixed embedded files, while Inventory discovers any file at any depth; a future path the catalog builder cannot turn into a URI (for example one with a bare %) makes AddResource panic at startup. |
| R-16 | 1 | 1 | suggestion | in-change |  | ["artifact",["specs/mcp-transport/spec.md","Requirement: The resources capability grants no notifications"],"That capability SHALL carry `listChanged` false and no `subscribe`, because the embedded"] | deferred | ticket: https://github.com/seanb4t/engram/issues/1062; reason: Decide logs these rows: none of them changes the behaviour or meets a requirement of the change |  |  | severity? should-fix 0.64 | The new listen scenario asks only for resource-list changes; a listen that names per-URI resourceSubscriptions is neither tested nor listed under Not covered, and its no-grant result rests on Subscribe staying false. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D5: `ENGRAM_MCP_SKILLS`, default `true`"],"{Key: \\"mcp.skills\\", Env: \\"ENGRAM_MCP_SKILLS\\", Default: \\"true\\"}"] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  | severity? should-fix 0.77 | D5 names the key mcp.skills, but every existing ENGRAM_MCP_* key lives under the server.mcp_* namespace in the registry. The design gives no reason for the new namespace. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"its env rendering in `charts/engram/templates/memory-mcp.yaml`"] | fixed | 218152a1f9d2405e729b59274bf4142fcb366569 | 1 |  | severity? should-fix 0.78 | The Reuse row says the chart value and env rendering follow ENGRAM_SUMMARY_ON_WRITE in memory-mcp.yaml. The chart has no ENGRAM_SUMMARY_ON_WRITE value. Env entries render in _helpers.tpl (engram.containerEnv), and memory-mcp.yaml only includes it. The named pattern is not the real one. |
