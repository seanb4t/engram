---
title: Client Capabilities
description: What each engram client supports, what is missing or not verified, and the issue that tracks each gap.
---

Not every client gets every engram feature. This page shows what engram
proves for each client today.

## Capabilities

- `mcp-tools`: the client can call the engram MCP tools.
- `session-primer`: the memory scope, the rules index and recent memories are in context when a session starts.
- `capture-nudge`: after an edit, the agent gets a reminder to store durable facts.
- `skills`: the client loads the engram skills.
- `form-elicitation`: the client shows the consent form that the server sends before an archive, a restore or a delete.
- `host-hooks`: the client runs the hooks that engram ships.
- `rule-judge`: something compares each tool call with the rules and can stop the call.
- `review-surface`: the client shows the memories that wait for a review.
- `events-consumer`: the client receives an event when a memory becomes due.
- `observation`: the client reports when the user corrects the agent.

## Levels

| Level | Meaning |
|---|---|
| `supported` | engram ships an adapter for the client, and the repository holds the evidence. |
| `partial` | engram ships an adapter, but the client gets only part of the feature or needs a manual step. Adding the hosted connector is not such a step. |
| `none` | engram ships nothing that the client can load. |
| `unknown` | Nothing in the repository shows whether the client uses what engram ships. The gap list names the steps that find out. |
| `planned` | An open issue plans the adapter. engram ships none yet. |

## Levels by client

The names in parentheses are the client ids. `engram setup --runtime` and
`engram prime --client` use the same ids. A client id is not the name that a
[feature flag](/contributing/feature-flags/) rule matches. That name comes from
the MCP client.

<!-- engram:rule:start client-capabilities -->
| Capability | Claude Code (`claude-code`) | Codex (`codex`) | opencode (`opencode`) | Any other client (`generic`) | claude.ai (`claude-ai`) | ChatGPT (`chatgpt`) |
|---|---|---|---|---|---|---|
| `mcp-tools` | supported | supported | partial | partial | supported | supported |
| `session-primer` | supported | unknown | none | none | none | none |
| `capture-nudge` | supported | unknown | none | none | none | none |
| `skills` | supported | supported | supported | partial | partial | none |
| `form-elicitation` | unknown | unknown | unknown | unknown | unknown | unknown |
| `host-hooks` | supported | unknown | none | none | none | none |
| `rule-judge` | planned | none | none | none | none | none |
| `review-surface` | planned | planned | planned | planned | planned | planned |
| `events-consumer` | planned | planned | planned | planned | planned | planned |
| `observation` | planned | none | none | none | none | none |

### Gaps

| Capability | Client | Level | What engram ships | How to verify | Issue |
|---|---|---|---|---|---|
| `mcp-tools` | `opencode` | partial | opencode mcp add, run by engram setup, probably for the current project only | Not applicable | [#884](https://github.com/seanb4t/engram/issues/884) |
| `mcp-tools` | `generic` | partial | an MCP configuration that engram setup prints and the user installs | Not applicable | [#656](https://github.com/seanb4t/engram/issues/656) |
| `session-primer` | `codex` | unknown | the SessionStart hook of the plugin, installed into Codex | Run engram setup --apply with Codex on PATH, start a Codex session in a git repository, and look for the heading 'engram session primer' in the session context. | [#1228](https://github.com/seanb4t/engram/issues/1228) |
| `session-primer` | `opencode` | none | Nothing | Not applicable | [#732](https://github.com/seanb4t/engram/issues/732) |
| `session-primer` | `generic` | none | Nothing | Not applicable | [#656](https://github.com/seanb4t/engram/issues/656) |
| `session-primer` | `claude-ai` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
| `session-primer` | `chatgpt` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
| `capture-nudge` | `codex` | unknown | the PostToolUse hook of the plugin, installed into Codex | Run engram setup --apply with Codex on PATH, let Codex edit a file in a git repository, and look for the engram capture nudge in the session context. | [#1228](https://github.com/seanb4t/engram/issues/1228) |
| `capture-nudge` | `opencode` | none | Nothing | Not applicable | [#732](https://github.com/seanb4t/engram/issues/732) |
| `capture-nudge` | `generic` | none | Nothing | Not applicable | [#656](https://github.com/seanb4t/engram/issues/656) |
| `capture-nudge` | `claude-ai` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
| `capture-nudge` | `chatgpt` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
| `skills` | `generic` | partial | the skill text in the JSON report of engram setup, which the user installs | Not applicable | [#656](https://github.com/seanb4t/engram/issues/656) |
| `skills` | `claude-ai` | partial | the plugin marketplace of this repository, which the user adds by hand | Not applicable | [#1059](https://github.com/seanb4t/engram/issues/1059) |
| `skills` | `chatgpt` | none | Nothing | Not applicable | [#1059](https://github.com/seanb4t/engram/issues/1059) |
| `form-elicitation` | `claude-code` | unknown | the consent gate of the server | Store a test record, call archive_memory on it from the client, and decline the form. The form must appear, and the record must stay unarchived. | [#1229](https://github.com/seanb4t/engram/issues/1229) |
| `form-elicitation` | `codex` | unknown | the consent gate of the server | Store a test record, call archive_memory on it from the client, and decline the form. The form must appear, and the record must stay unarchived. | [#1229](https://github.com/seanb4t/engram/issues/1229) |
| `form-elicitation` | `opencode` | unknown | the consent gate of the server | Store a test record, call archive_memory on it from the client, and decline the form. The form must appear, and the record must stay unarchived. | [#1229](https://github.com/seanb4t/engram/issues/1229) |
| `form-elicitation` | `generic` | unknown | the consent gate of the server | Store a test record, call archive_memory on it from the client, and decline the form. The form must appear, and the record must stay unarchived. | [#1229](https://github.com/seanb4t/engram/issues/1229) |
| `form-elicitation` | `claude-ai` | unknown | the consent gate of the server | Store a test record, call archive_memory on it from the client, and decline the form. The form must appear, and the record must stay unarchived. | [#1229](https://github.com/seanb4t/engram/issues/1229) |
| `form-elicitation` | `chatgpt` | unknown | the consent gate of the server | Store a test record, call archive_memory on it from the client, and decline the form. The form must appear, and the record must stay unarchived. | [#1229](https://github.com/seanb4t/engram/issues/1229) |
| `host-hooks` | `codex` | unknown | the hook tree of the plugin, installed into Codex | Run the session-primer and capture-nudge steps. This cell is supported when both hooks run. | [#1228](https://github.com/seanb4t/engram/issues/1228) |
| `host-hooks` | `opencode` | none | Nothing | Not applicable | [#732](https://github.com/seanb4t/engram/issues/732) |
| `host-hooks` | `generic` | none | Nothing | Not applicable | [#656](https://github.com/seanb4t/engram/issues/656) |
| `host-hooks` | `claude-ai` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
| `host-hooks` | `chatgpt` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
| `rule-judge` | `claude-code` | planned | Nothing | Not applicable | [#1085](https://github.com/seanb4t/engram/issues/1085) |
| `rule-judge` | `codex` | none | Nothing | Not applicable | [#1228](https://github.com/seanb4t/engram/issues/1228) |
| `rule-judge` | `opencode` | none | Nothing | Not applicable | [#732](https://github.com/seanb4t/engram/issues/732) |
| `rule-judge` | `generic` | none | Nothing | Not applicable | [#656](https://github.com/seanb4t/engram/issues/656) |
| `rule-judge` | `claude-ai` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
| `rule-judge` | `chatgpt` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
| `review-surface` | `claude-code` | planned | Nothing | Not applicable | [#1090](https://github.com/seanb4t/engram/issues/1090) |
| `review-surface` | `codex` | planned | Nothing | Not applicable | [#1083](https://github.com/seanb4t/engram/issues/1083) |
| `review-surface` | `opencode` | planned | Nothing | Not applicable | [#1083](https://github.com/seanb4t/engram/issues/1083) |
| `review-surface` | `generic` | planned | Nothing | Not applicable | [#1083](https://github.com/seanb4t/engram/issues/1083) |
| `review-surface` | `claude-ai` | planned | Nothing | Not applicable | [#1083](https://github.com/seanb4t/engram/issues/1083) |
| `review-surface` | `chatgpt` | planned | Nothing | Not applicable | [#1083](https://github.com/seanb4t/engram/issues/1083) |
| `events-consumer` | `claude-code` | planned | Nothing | Not applicable | [#1061](https://github.com/seanb4t/engram/issues/1061) |
| `events-consumer` | `codex` | planned | Nothing | Not applicable | [#1061](https://github.com/seanb4t/engram/issues/1061) |
| `events-consumer` | `opencode` | planned | Nothing | Not applicable | [#1061](https://github.com/seanb4t/engram/issues/1061) |
| `events-consumer` | `generic` | planned | Nothing | Not applicable | [#1061](https://github.com/seanb4t/engram/issues/1061) |
| `events-consumer` | `claude-ai` | planned | Nothing | Not applicable | [#1061](https://github.com/seanb4t/engram/issues/1061) |
| `events-consumer` | `chatgpt` | planned | Nothing | Not applicable | [#1061](https://github.com/seanb4t/engram/issues/1061) |
| `observation` | `claude-code` | planned | Nothing | Not applicable | [#1084](https://github.com/seanb4t/engram/issues/1084) |
| `observation` | `codex` | none | Nothing | Not applicable | [#1228](https://github.com/seanb4t/engram/issues/1228) |
| `observation` | `opencode` | none | Nothing | Not applicable | [#732](https://github.com/seanb4t/engram/issues/732) |
| `observation` | `generic` | none | Nothing | Not applicable | [#656](https://github.com/seanb4t/engram/issues/656) |
| `observation` | `claude-ai` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
| `observation` | `chatgpt` | none | Nothing | Not applicable | [#1230](https://github.com/seanb4t/engram/issues/1230) |
<!-- engram:rule:end client-capabilities -->

This page does not yet show how often the user corrects the agent in each
client. That count arrives with
[correction recording](https://github.com/seanb4t/engram/issues/1084).
