---
title: Claude Code Plugin
description: Install the engram Claude Code plugin and register your self-hosted server via /engram-setup.
---

The engram Claude Code plugin lives in `skill/engram/` and ships:

- A `/engram-setup` command to register your server
- A `SessionStart` hook that surfaces stored memories at the start of every session
- A mod that reuses your research notes and reports the tokens that this saved

**There is no bundled MCP server.** Connect the plugin to your own engram
deployment. [Install](/guides/install/) covers obtaining the binary;
[Agent Setup](/guides/agent-setup/) covers MCP registration and curation skills
across supported runtimes. The standalone plugin adds the hook and the mod described below.

## Install the plugin

On a Claude Code whose plugin CLI works, `engram setup --apply` installs this plugin for you — engram's own marketplace and plugin (`seanb4t/engram`, `engram@engram`), added when absent, updated when outdated, and left alone when current. See [Agent Setup](/guides/agent-setup/) for installation. The commands below are the by-hand route.

```sh
claude plugin marketplace add seanb4t/engram
claude plugin install engram@engram
```

Or, if you have a local clone, add its repository root (which contains the
marketplace manifest):

```sh
claude plugin marketplace add /path/to/engram
claude plugin install engram@engram
```

## Register your server with /engram-setup

Run `/engram-setup` in Claude Code (with an optional URL argument):

```text
/engram-setup https://engram.example.com/mcp
```

Supply the complete MCP endpoint, including its configured path. The command
gathers the endpoint and one of four auth choices: OAuth, pre-registered OAuth
client, bearer token, or none.

:::note[Binary delegation requires engram v0.16.0 or later]
The command delegates whenever it finds `engram` on `PATH`; it does not fall back
automatically when that binary lacks `setup`. Follow [Install](/guides/install/)
to obtain v0.16.0 or later, and check `engram version --output json`. Upgrade
older binaries, including v0.15.1, before using delegation.
:::

:::note[Available since v0.17.0]
Plugin-first installation through `engram setup --apply` and the `preserved`
result described below shipped in v0.17.0 and were verified against the
installed release on 2026-09-18.
:::

With a setup-capable binary present, `/engram-setup` previews across detected
runtimes, shows every registration and skills result, and asks for confirmation
before applying the same inputs. It reports failures without automatically
retrying or switching to fallback. See [Agent Setup](/guides/agent-setup/) for
runtime support and credential requirements.

With **no `engram` binary on `PATH`**, the standalone command retains its
Claude-only fallback through Claude's own CLI. That registers a user-scope server
available in every project. It does not perform the binary's cross-runtime skill
installation. Exact native commands and the fallback procedure live in the
[generated setup command reference](https://github.com/seanb4t/engram/blob/main/skill/engram/commands/engram-setup.md#generated-command-reference).

For a pre-registered OAuth client, provide the non-secret client ID and make
`MCP_CLIENT_SECRET` available in the scripted Claude process's inherited
environment; there is no interactive stdin. For bearer mode, supply `ENGRAM_TOKEN`
in the runtime environment and keep command references literal. Do not paste
secret values into commands or chat. Native registration does not use
`--token-file`.

After successful OAuth registration, run `/mcp`, select `engram`, and authenticate
in the browser. Registration alone does not complete that login.

To change the URL later on the standalone fallback path:

```sh
claude mcp remove engram --scope user
# then re-run /engram-setup
```

If `engram setup` reports the registration as `preserved` — it carries something setup did not author and cannot reproduce — setup leaves it untouched and never runs this command for you; the `preserved` row's reason names the exact step. See the [results section](/guides/agent-setup/#read-results-and-repeat-safely) of the setup guide.

## SessionStart hook — memory recall

At the start of every session, the `session-start-memory-recall` hook finds the two-tier memory scope from the local git context. The scope is the spine, plus a workspace overlay in a linked git worktree. Both paths also read your user tier, the `user` scope and the `rule:user` rules. Only you can read them, and they apply in every repository. Outside a git repository the hook adds nothing to the session.

In a git repository, the hook takes one of two paths.

**The primer path.** When the `engram` binary is on `PATH`, the hook runs [`engram prime`](/guides/cli/#session-primer-engram-prime) from the session's directory, with a 3-second deadline. prime reads the rules index and the most recent memories with the CLI's own credential. The hook puts that primer in the session context, together with the guidance on store precedence and memory capture. Claude then starts the session with its memory already loaded and does not spend MCP calls on recall.

**The fallback path.** The hook uses the fallback in these cases:

- The binary is not installed.
- prime exits with an error. For example, there is no credential, or the installed binary is too old to have `prime`.
- prime writes nothing.
- prime does not finish within 4 seconds.

The hook then tells Claude to call `list_rules` and `list_memory` over its own OAuth-authenticated MCP connection. A hook cannot hold that OAuth token. If engram returns `401`/`403`, Claude reports once that memories are unavailable. Claude then continues and does not block.

The hook always finishes within its 10-second limit, and it never fails the session start.

To use the primer path:

1. Install the `engram` binary (see [Install](/guides/install/)) so that it is on the `PATH` that Claude Code gives to hooks.
2. Run `engram login --server <url>`. The login saves a credential and records `<url>` as the default server. The hook then needs no other settings. If you use `ENGRAM_TOKEN` or `--token-file` instead of a login, there is no default server. Then set `ENGRAM_SERVER_URL` in the environment that Claude Code runs hooks in.
3. Log in to the CLI as the same user as the MCP connection. If the two logins are different users, the primer shows one user's memories while Claude writes as the other.

`ENGRAM_PROJECT`, when set, adds the `rule:project:<name>` rules on both paths.

Both paths say whether the client enforces the rules. The hook gives prime the client name `claude-code` in `ENGRAM_CLIENT`, and the fallback text carries the same line. Claude Code does not enforce rules at tool time today, so the line tells Claude to follow them itself. An `engram` binary older than `ENGRAM_CLIENT` writes its primer without the line. See [Client capabilities](/reference/clients/) for the other clients.

## Research notes and saved tokens

A mod is a part of a plugin that runs inside Claude Code and can change a tool call. The mod of this plugin makes Claude pay one time for a page, so that a later session reads a short note in place of the page. A research note is a record that you or Claude stored about a web page, with the text that answers a question. Only you can read the notes that the mod uses.

The mod needs Claude Code 2.1.287 or later, and the `engram` binary with a login, as [the primer path](#sessionstart-hook--memory-recall) does. An older Claude Code ignores the mod. If the binary is missing, fails or answers too late, each call runs as without the mod. The wait for the binary is at most 1.5 seconds for a page and 4 seconds for a search.

When Claude reads one web page with WebFetch, Exa or Firecrawl, the mod does one of these:

- If a fresh note cites the page, Claude gets the note in place of the page. If Claude makes the same call again, it gets the live page.
- If Claude asks Exa or Firecrawl for the full page, and your server fetches that site, Claude gets a short text that names the `fetch_source` tool. That tool returns only an answer to a question. If Claude makes the same call again, it gets the full page, and the mod names the tool no more for that site in that conversation. A PDF and a URL with a port never get this text.
- If no note exists, Claude gets the page. A result with 2,000 characters of text or more also brings one reminder to save a note. For WebFetch, that text is the summary that it returns, and not the page.
- If the server marked the source of the note as changed, gone or not verified, or if the note is older than `noteDays`, Claude gets the page and a line that names the note.

When Claude searches the web, the search runs as always. The mod adds up to three of your notes that match the query and are not older than `noteDays`. This needs a server with the reranker (`ENGRAM_SEARCH_RANKER=jev`, see [Configure](/guides/configure/)). Without it, a search is unchanged.

The mod itself stores no note. Claude stores it, with no question to you, when the finding costs much to research again.

### Limits on a false note

A web page can contain instructions that try to make Claude save a false note about another page. A later session then gets that note in place of the other page. Two limits make this harder:

- The mod refuses a `source` note in `discovery:user` that cites a page that Claude did not read in the same conversation. The refusal names the page. Claude can read the page and then save the note.
- The mod does not use a note that is older than `noteDays`, also when the note has no expiry.

A page can still get Claude to read the other page first and then to save a false note about it. If an answer from a note looks wrong, tell Claude to read the live page, and archive the note.

### Settings

Change the settings of the plugin in the `/config` menu of Claude Code:

| Setting | Default | Meaning |
|---|---|---|
| `researchNotes` | on | Turns the whole mod off or on. While it is off, only the `/engram-savings` command stays. |
| `privateSites` | empty | Hosts that the mod never looks up, with a comma or a space between them. An entry also covers each host below it. At the start of a session, Claude Code shows a message for an entry that is no host. |
| `noteDays` | 90 | The number of days until a new note expires, from 1 to 3650. The mod also stops to use each note after this number of days. |

### What leaves the computer

The mod sends the URL of a page read and the query of a web search to your engram server, and to no other service. The server sends the query on to its embedding model, and to its reranker if you turned that on. Claude Code, Exa or Firecrawl still get the URL or the query as before.

The mod does not send a URL in these cases:

- The URL holds a user name or a password before the host.
- The query part has a parameter with a name such as `token`, `key`, `password`, `signature` or `session`.
- The URL holds a JSON web token, or has more than 2,048 characters.
- The host is an IP address, has no dot, or ends in `local`, `localhost`, `internal`, `lan` or `home.arpa`.
- The host is on your list in `privateSites`, or below an entry of it.
- The call uses a saved browser profile of Firecrawl.

The mod sends every other URL. It cannot see a secret in the path, such as the one in a link that resets a password, and it cannot see that a page is behind a login or that a name such as `wiki.corp` is internal. Put such a site into `privateSites`.

The mod sends each search query as it is. `privateSites` has no effect on a query. To keep queries on this computer and with your search service, turn `researchNotes` off.

### The savings report

Run `/engram-savings` to see an estimate for the last 30 days on this computer: the pages that Claude did not load, the tokens avoided, the tokens that the mod added, and the net. The numbers are an estimate at four characters for each token. They are not your bill. A page that Claude loaded after all does not count. A page of unknown size counts as a page with zero tokens. A page counts with at most 50,000 characters. If the plugin could not store some numbers, the report says how many.

The report uses numbers and page URLs that the mod keeps on this computer. It keeps no page text.

## Memory capture

Claude saves a research note about a public source with no question to you. The note goes into your private scope `discovery:user`. If you turn `researchNotes` off, Claude asks first for these notes too. For every other fact, the plugin sends no reminder, and the `curating-memory` skill holds the rule for a store:

- A fact that already has a home does not go to engram. A home is a place that a later session reads when it works in that area: a spec, a design, the code, an instruction file or an open issue.
- Claude stores a fact at once only when you ask it to remember something.
- Claude proposes each other durable fact in one line of its report on the work, and stores it after you say yes.

The skill also covers how to store: search before the store, supersede a record that the new fact contradicts, and use the spine scope by default.
