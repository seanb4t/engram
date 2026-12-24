---
title: Configure
description: Full reference for engram's ENGRAM_* environment variables and their defaults.
---

engram uses **env-first configuration** with no viper: every setting is an environment variable (`ENGRAM_*`). A subset of settings also expose a `--flag` on `engram serve` — the server settings (listen address, MCP path), the OIDC/auth settings, and the web-UI lane settings (see the per-section Flag columns below); Qdrant, embedder, and logging variables are env-only. Where a flag exists, it takes precedence over the environment variable.

## Server

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_LISTEN_ADDR` | `--listen-addr` | `:8080` | TCP address the HTTP server binds to |
| `ENGRAM_MCP_LISTEN_ADDR` | `--mcp-listen-addr` | _(empty)_ | An optional second TCP address. The listener on it serves only the MCP transport at the MCP path and the two protected-resource paths, with the same bearer check and the same cross-origin rules as the main listener. Every other path on it gets a 404. The bare root also gets a 404, unless `ENGRAM_MCP_PATH` is `/`: the transport then answers the bare root and no other path. Empty opens no second listener. The value is `host:port`. The server does not start when the value has no port, when it uses the port of `ENGRAM_LISTEN_ADDR` on a host that overlaps it (the same host, or all interfaces), or when you configure no auth lane (`ENGRAM_OIDC_ISSUER` or `ENGRAM_SERVICE_AUTH_*`). When you set neither `ENGRAM_MCP_RESOURCE_ORIGINS` nor `ENGRAM_MCP_RESOURCE_URL`, the server logs a warning at startup. On shutdown, the server ends open legacy MCP event streams and waits up to 15 seconds for other requests. See [MCP protocol versions](/guides/deploy/#mcp-protocol-versions). See [Deploy](/guides/deploy/#public-mcp-port) for the two-port pattern. |
| `ENGRAM_MCP_PATH` | `--mcp-path` | `/mcp` | Path the MCP transport mounts at. `/` restores the legacy root catch-all (where the transport answered at every path). When the web UI is enabled and this is `/mcp`, the host root serves the console. |
| `ENGRAM_MCP_RESOURCE_URL` | — | _(empty)_ | The public URL clients reach the MCP endpoint on. When set, it becomes the `resource` field of the served protected-resource document (see [Auth & Isolation](/reference/auth/)) as configured, and no request header can override it. Its host follows the same rule as an `ENGRAM_MCP_RESOURCE_ORIGINS` entry, and the server does not start when the value has userinfo, a query or a fragment. When unset, the value is derived per request from the forwarded/`Host` headers and the MCP path. |
| `ENGRAM_MCP_RESOURCE_ORIGINS` | — | _(empty)_ | A comma-separated list of the origins that the derived mode can name, for example `https://a.example,https://b.example`. An entry is a scheme and a host with an optional port, and nothing else. The host is a DNS name or an IP address, so a wildcard such as `https://*.example` is refused. The match is exact after engram lowercases the scheme and the host, removes a trailing dot from the host, writes an IPv6 address in its short form, and drops the default port of the scheme (443 for `https`, 80 for `http`). For example, `https://a.example` matches a proxy that forwards `https://a.example:443`. A request from an unlisted origin gets a 404 on the path-suffix protected-resource path, and its 401 challenge has no `resource_metadata` parameter, unless `ENGRAM_OIDC_RESOURCE_METADATA` is set. The host-only path answers every origin, because `engram login` reads it through whatever name the CLI uses. A valid token still works through any origin. engram logs a warning the first time in each hour that it refuses the document for an origin, and counts every refusal in the `engram.resource_metadata.refused` metric. Empty allows every origin. The server does not start when this variable and `ENGRAM_MCP_RESOURCE_URL` are both set. |

Source: `cmd/engram/serve.go` (flag registration via `internal/config`)

## Qdrant (vector store)

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_QDRANT_ADDR` | — | `localhost:6334` | Qdrant gRPC address (`host:port`) |
| `ENGRAM_QDRANT_COLLECTION` | — | `mem_eval` | Qdrant collection name for memories (binary default; the Helm chart sets this to `memory` — see [Deploy](/guides/deploy/)) |
| `ENGRAM_EMBED_DIM` | — | `1024` | Vector dimension; must match the embedding model |
| `ENGRAM_QDRANT_QUANTIZATION` | — | `int8` | Vector quantization of the memory collection. `int8` keeps an int8 scalar copy of every vector pinned in Qdrant's RAM (quantile 0.99; about 3 KB per record), so a search does not stall re-reading evicted vectors from disk; final scores are still computed from the original vectors. `off` removes quantization from the collection. `unmanaged` leaves whatever quantization the collection has untouched — use it to tune quantization by hand. Only `engram serve` applies this setting; CLI commands never change an existing collection's quantization, whatever this variable holds in their environment. Any other value fails startup. |
| `ENGRAM_QDRANT_SCHEMA_TIMEOUT` | — | `2m` | Time budget for startup schema provisioning: the quantization change above plus building any missing payload index. It is separate from the budget for connecting to Qdrant and creating the collection (see `ENGRAM_QDRANT_STARTUP_TIMEOUT`). If schema provisioning runs past this budget, startup fails with an error that names the step. Must be a positive Go duration. |
| `ENGRAM_QDRANT_STARTUP_TIMEOUT` | — | `60s` | Total time that `engram serve` spends connecting to Qdrant and creating the collection. Each attempt has its own 15 s limit. While Qdrant is unavailable, the server retries with backoff and logs each failed attempt at warn level. If the budget runs out, the server exits with code 5. Any other error fails startup at once. The server reaches a Qdrant that comes up while at least 15 s of the budget remain. Other `engram` commands make one attempt only. Must be a positive Go duration. |

Source: `internal/server/tools.go` (`StoreAndEmbedderFromEnvNoEnsure`).

## Embedder

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_OPENAI_BASE_URL` | — | `http://localhost:4000` | OpenAI-compatible embeddings endpoint — point it at any backend that speaks the OpenAI `/v1/embeddings` API (e.g. Ollama, vLLM, TEI, LiteLLM, OpenAI) |
| `ENGRAM_OPENAI_API_KEY` | — | _(empty)_ | API key for the embeddings endpoint |
| `ENGRAM_EMBED_MODEL` | — | `ollama/bge-m3` | Model name forwarded to the endpoint |
| `ENGRAM_OPENAI_CHAT_BASE_URL` | — | _(empty)_ | Base URL for the chat/summarize lane only — the embedder always uses `ENGRAM_OPENAI_BASE_URL` regardless of this setting. Empty means the summarizer **inherits** `ENGRAM_OPENAI_BASE_URL`. Validated only when set: a malformed or non-HTTP(S) value fails startup; empty is always valid. See [Auto-summary](#auto-summary) below for the URL-shape rule and the per-lane credential behavior. |
| `ENGRAM_OPENAI_CHAT_API_KEY` | — | _(empty)_ | API key for the chat/summarize lane only — the embedder always uses `ENGRAM_OPENAI_API_KEY` regardless of this setting. Empty means the summarizer **inherits** `ENGRAM_OPENAI_API_KEY`. Never validated at startup: unlike a base URL, an API key has no verifiable shape and empty is meaningful (inherit), so a wrong key fails at the provider rather than at boot. See [Auto-summary](#auto-summary) below for the per-lane credential behavior. |
| `ENGRAM_EMBED_TIMEOUT` | — | `30s` | Per-request HTTP client timeout for the embeddings call. A non-positive value (including `0`) no longer means "no timeout" — it resolves to the `ENGRAM_EMBED_MAX_TIMEOUT` ceiling below. See [guides/upgrade.md](/guides/upgrade/) if you rely on `0` today. |
| `ENGRAM_EMBED_DRAIN_BYTES` | — | `262144` | Byte bound on draining the rest of the response body after a decode, so the underlying connection can be reused. Its only job is connection reuse: abandoning an over-bound body costs one new TCP handshake next time, nothing more. `0` skips the drain entirely — the body is closed immediately and the connection is not reused — for an operator who would rather burn a handshake than ever stall on a drain. |
| `ENGRAM_EMBED_DRAIN_TIMEOUT` | — | `2s` | Time bound on the same post-response drain, paired with the byte bound above — whichever limit is hit first ends the drain. `0` skips the drain entirely, same as `ENGRAM_EMBED_DRAIN_BYTES=0`. |
| `ENGRAM_EMBED_MAX_TIMEOUT` | — | `10m` | Ceiling a non-positive `ENGRAM_EMBED_TIMEOUT` resolves to. There is deliberately no value meaning "unbounded" — an explicit positive `ENGRAM_EMBED_TIMEOUT` is still honored uncapped, however large; only a non-positive one is clamped to this ceiling. |

Source: `internal/config` (registry) + `internal/server/tools.go` (`embedderFromConfig`, `embedTimeout`, `embedDrainBytes`, `embedDrainTimeout`, `embedMaxTimeout`).

## Memory

| Environment variable | Default | Description |
|----------------------|---------|-------------|
| `ENGRAM_MEMORY_MAX_SUMMARY_BYTES` | `512` | Max byte length of a memory `summary` on `store_memory`/`schedule_memory`/`supersede_memory`/`update_memory`. A caller-supplied summary over this bound is rejected (`field=summary hint=too_long`) rather than silently truncated. `0` disables the bound. |
| `ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES` | `8192` | Max byte length of the `content` of a `source` or `negative` discovery. `store_discovery` applies it, and so does `update_memory` on a content change. An integer from 1024 to 65536. An over-cap write is rejected (`field=content hint=too_long`). The Helm value is `memory.discoveryNoteMaxContentBytes`. |
| `ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL` | `72h` | The latest `not_after` of a `negative` discovery, counted from its store. A duration from 1h to 168h. A later value is rejected (`field=not_after hint=out_of_range`). The Helm value is `memory.discoveryNegativeMaxTTL`. |
| `ENGRAM_MEMORY_MAX_CONTENT_BYTES` | `65536` | Max byte length of a memory `content` on `store_memory`/`schedule_memory`/`supersede_memory`/`update_memory` (when the content changes), on MCP, Connect and `engram store`. An over-cap write is rejected (`field=content hint=too_long`), never truncated. |
| `ENGRAM_MEMORY_MAX_TAGS` | `128` | Max number of `tags` on those same write paths. An over-cap write is rejected (`field=tags hint=too_many`). |
| `ENGRAM_MEMORY_MAX_TAG_BYTES` | `128` | Max byte length of one tag on those same write paths. An over-cap tag is rejected (`field=tags hint=too_long`). |

This is separate from `ENGRAM_SUMMARY_MAX_CHARS` below: this bound is enforced at write
time against a **caller-authored** summary; `ENGRAM_SUMMARY_MAX_CHARS` caps the length of a
**server-generated** one.

Unlike `ENGRAM_MEMORY_MAX_SUMMARY_BYTES`, the three caps above are **always enforced** — `0`
or a negative value fails startup, because the server sizes its bounded reads from them and a
disabled cap would silently remove that provable ceiling. Existing records larger than a cap
are never rewritten — they stay stored and readable (`get_memory`), and their owner can trim
one with `update_memory`. `store_discovery` and `store_rule` keep their own, separate content
bounds.

Source: `internal/config` (registry) + `internal/server/tools.go` (`maxMemorySummaryBytes`, `memoryWriteCapsFromConfig`, `checkContentBytes`, `checkTags`, `validateStoreArgs`/`validateUpdateArgs`).

## Auto-summary

When `ENGRAM_SUMMARY_MODEL` is set, the server digests memories that lack a
summary using that chat model. **By default** it is served by the same
OpenAI-compatible endpoint as the embedder (`ENGRAM_OPENAI_BASE_URL` +
`ENGRAM_OPENAI_API_KEY`) — but the chat/summarize lane can be pointed at a
**different** gateway by setting `ENGRAM_OPENAI_CHAT_BASE_URL`, independent of
the embedder. This unblocks a common split deployment: a local embedder (no
egress, no per-token cost) paired with a hosted chat model for summary
quality — e.g. embeddings at `http://localhost:4000` (a local TEI/Ollama/vLLM
server) with summaries at `https://api.openai.com/v1`. Empty
`ENGRAM_SUMMARY_MODEL` disables auto-summary entirely, and recall returns only
client-authored summaries.

**Each lane can carry its own API key.** `ENGRAM_OPENAI_API_KEY` is always the
embedder's credential. The chat/summarize lane can carry its own via
`ENGRAM_OPENAI_CHAT_API_KEY`; leaving it empty means the chat lane
**inherits** the embedder's key and sends it to whatever
`ENGRAM_OPENAI_CHAT_BASE_URL` resolves to. That inherit-by-default behavior is
safe for the local-embedder-plus-hosted-chat split above, because local
embedding servers (Ollama, TEI, vLLM) simply ignore an `Authorization` header
they don't expect. It is worth knowing about *before* you point the chat lane
at a hosted gateway, though: leaving `ENGRAM_OPENAI_CHAT_API_KEY` unset while
setting `ENGRAM_OPENAI_CHAT_BASE_URL` sends your embedding API key to that
gateway too. Set `ENGRAM_OPENAI_CHAT_API_KEY` to opt out and give the chat
lane a credential of its own.

In a Helm deployment, set `memory.summarize.chatApiKeySecret` to render
`ENGRAM_OPENAI_CHAT_API_KEY` into the pod spec as a `secretKeyRef` (unset
omits it, matching the inherit-by-default behavior above).

**URL shape matters.** Supply the provider's full OpenAI-compatible root,
including its `/v1` suffix (or `/v1beta/openai` for Gemini-compatible
gateways), and engram appends the chat-completions path directly — e.g.
`ENGRAM_OPENAI_CHAT_BASE_URL=https://api.openai.com/v1` resolves to
`https://api.openai.com/v1/chat/completions`. Supply a bare host with no
`/v1`-shaped suffix and engram appends `/v1/chat/completions` itself — e.g.
`ENGRAM_OPENAI_CHAT_BASE_URL=http://litellm.internal:4000` resolves to
`http://litellm.internal:4000/v1/chat/completions`. Getting this wrong
(appending your own `/v1/chat/completions` onto a URL that already ends in
`/v1`) is the most likely first failure when configuring this variable.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_SUMMARY_MODEL` | — | _(empty)_ | Chat model for auto-summary; empty disables auto-summary |
| `ENGRAM_SUMMARY_MAX_CHARS` | — | `280` | Max generated-summary length (also the recall-truncation cap) |
| `ENGRAM_SUMMARY_TIMEOUT` | — | `30s` | Per-request HTTP client timeout for the summarize (chat-completions) call. A non-positive value (including `0`) no longer means "no timeout" — it resolves to the `ENGRAM_SUMMARY_MAX_TIMEOUT` ceiling below. See [guides/upgrade.md](/guides/upgrade/) if you rely on `0` today. |
| `ENGRAM_SUMMARY_DRAIN_BYTES` | — | `262144` | Byte bound on draining the rest of the response body after a decode, so the underlying connection can be reused. Its only job is connection reuse: abandoning an over-bound body costs one new TCP handshake next time, nothing more. `0` skips the drain entirely — the body is closed immediately and the connection is not reused — for an operator who would rather burn a handshake than ever stall on a drain. |
| `ENGRAM_SUMMARY_DRAIN_TIMEOUT` | — | `2s` | Time bound on the same post-response drain, paired with the byte bound above — whichever limit is hit first ends the drain. `0` skips the drain entirely, same as `ENGRAM_SUMMARY_DRAIN_BYTES=0`. |
| `ENGRAM_SUMMARY_MAX_TIMEOUT` | — | `10m` | Ceiling a non-positive `ENGRAM_SUMMARY_TIMEOUT` resolves to. There is deliberately no value meaning "unbounded" — an explicit positive `ENGRAM_SUMMARY_TIMEOUT` is still honored uncapped, however large; only a non-positive one is clamped to this ceiling. |

(`ENGRAM_OPENAI_CHAT_BASE_URL` and `ENGRAM_OPENAI_CHAT_API_KEY` are documented
in [Embedder](#embedder) above, alongside `ENGRAM_OPENAI_BASE_URL` and
`ENGRAM_OPENAI_API_KEY` — this section explains the per-lane credential
behavior and the effect the base URL has on the chat/summarize lane
specifically.)

In a Helm deployment, set `memory.summarize.chatBaseURL` to render this
variable into the pod spec (unset omits it, matching the inherit-by-default
behavior above).

Source: `internal/config` (registry) + `internal/server/tools.go` (`summarizerFromConfig`, `summaryTimeout`, `summaryDrainBytes`, `summaryDrainTimeout`, `summaryMaxTimeout`) + `internal/openaiurl` (the shape-aware endpoint join).

### Async-on-write summaries

By default, `store_memory`/`schedule_memory` records without a client-authored `summary` stay unsummarized until the next `engram summarize-missing` sweep. Setting `ENGRAM_SUMMARY_ON_WRITE=true` enables a bounded in-process worker pool that fills the summary asynchronously right after each successful write — a memory typically gets a summary within seconds instead of waiting for the next sweep.

**Two-step opt-in.** Enabling this is a two-step, per-deployment decision, not a single flag flip:

1. Set `ENGRAM_SUMMARY_MODEL` and run `task eval:summary` (`ENGRAM_SUMMARY_EVAL=1 go test ./internal/summarize/ -run TestSummaryFidelity -v`) to judge whether your configured model preserves caveats/negations well enough for your data. This is a **manual, per-deployment gate** — it is intentionally **not** run in CI, since it needs a live gateway + model and its verdict is judgment, not a pass/fail regression test.
2. Once you're satisfied with fidelity, set `ENGRAM_SUMMARY_ON_WRITE=true` to turn the worker pool on.

Both switches must be true at once for the pool to start (`ENGRAM_SUMMARY_MODEL` non-empty AND `ENGRAM_SUMMARY_ON_WRITE` parsing true) — setting `ENGRAM_SUMMARY_MODEL` alone only enables the `summarize-missing` sweep, not the async worker.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_SUMMARY_ON_WRITE` | — | `false` | Enables the async-on-write summary worker pool (requires `ENGRAM_SUMMARY_MODEL` also set) |
| `ENGRAM_SUMMARY_WORKERS` | — | `2` | Worker goroutine pool size draining the enqueue channel |
| `ENGRAM_SUMMARY_QUEUE_SIZE` | — | `256` | Bounded enqueue channel capacity |

**Bounded and non-blocking.** The enqueue channel is bounded (`ENGRAM_SUMMARY_QUEUE_SIZE`); a full queue drops the id and logs a warning instead of blocking the write — the next `engram summarize-missing` sweep reclaims any dropped or in-flight-at-shutdown records as a backstop. `store_memory`/`schedule_memory` always return success once the record is persisted, even when the summarizer is down, slow, or the queue is full: summarization is never on the synchronous write path.

**Degradation.** If the summary gateway is unreachable or erroring, the write still succeeds and the record simply has no summary yet ("no summary yet") until a later fill (retry, or the next `summarize-missing` sweep) succeeds. Recall never fails because of a missing summary — it falls back to truncated content.

Source: `internal/config` (registry) + `internal/server/tools.go` (`buildSummaryQueue`, the D-01 AND-gate) + `internal/server/summaryqueue.go` (worker pool).

## Typed decisions (Jev)

engram can optionally ask an external typed-decision provider (Jev, reached
through OpenRouter's Decisions API) yes/no, multiple-choice, and scored
questions about a piece of state, and get back probabilities. It is **off by
default**: set `ENGRAM_DECISIONS_PROVIDER=jev` to enable it. Answers are
**advisory** — they are surfaced to you and never acted on automatically.
Enabling it constructs and validates the client at startup. The provider is
asked by
[`engram spine-review consolidate`](/guides/cli/#spine-review-consolidate),
which attaches an advisory relation verdict to each candidate pair by default
whenever `ENGRAM_DECISIONS_PROVIDER` is set (`--no-verdicts` skips it), and,
when `ENGRAM_SEARCH_RANKER=jev` (see
[Search reranking (Jev)](#search-reranking-jev) below), by every
`search_memory`/`search_discovery` call, and, unless
`ENGRAM_SEARCH_UNDERSTANDING=off`, by the console's `/search` query
understanding (see [Query understanding (Jev)](#query-understanding-jev)
below).

**Base URL and path.** `ENGRAM_DECISIONS_BASE_URL` is required when the
provider is enabled, and it deliberately does **not** inherit
`ENGRAM_OPENAI_BASE_URL` — the embeddings/chat gateway does not serve
Decisions. engram appends `ENGRAM_DECISIONS_PATH` (default
`/alpha/decisions`) to whatever you set, after trimming any trailing `/`:

- **OpenRouter directly:** base `https://openrouter.ai/api` resolves to
  `https://openrouter.ai/api/alpha/decisions`.
- **LiteLLM pass-through:** base `https://litellm.example.com/openrouter`
  resolves to `https://litellm.example.com/openrouter/alpha/decisions`. The
  LiteLLM key needs the `/openrouter/alpha/decisions` pass-through route
  granted, or the gateway answers 403.
- **LiteLLM native route** (LiteLLM v1.105.0-rc.3 and later): base
  `https://litellm.example.com` with `ENGRAM_DECISIONS_PATH=/v1/systemone`
  resolves to `https://litellm.example.com/v1/systemone`. This route goes
  through LiteLLM's model pipeline, so `ENGRAM_DECISIONS_MODEL` must be the
  name of a model configured in LiteLLM (not `typesafe/jev-1.13`), and the
  key needs that model in its allow-list instead of the pass-through grant.

The path must start with `/` and carry no query or fragment; startup fails
otherwise. The most likely first failure is a base URL ending in `/v1` (or
`/api` on the pass-through form) — that yields 404.

**Key.** An empty `ENGRAM_DECISIONS_API_KEY` **inherits**
`ENGRAM_OPENAI_API_KEY` and sends it to the decisions host. This mirrors the
chat-lane fallback above: if you don't want the embedder or gateway key
reaching the decisions host, set `ENGRAM_DECISIONS_API_KEY` explicitly.
Startup logs `api_key_source` so you can see which key applied. In Helm this
is `memory.decisions.apiKeySecret`.

**Model.** Pinned to `typesafe/jev-1.13`. Do not use the floating
`~typesafe/jev-latest` — it moves probability thresholds between releases.
On the LiteLLM native route (`ENGRAM_DECISIONS_PATH=/v1/systemone`), set it
to the LiteLLM model name that maps to `typesafe/jev-1.13` instead; that
model must still pin a version, never a floating alias.

**What leaves your deployment.** Each decision call sends the state and
questions a feature builds (for curation and reranking features, that is
memory record content) to OpenRouter, which routes Jev to **TypeSafe** (a
service on the US West Coast). For `spine-review consolidate`, each request
carries, per record, up to `ENGRAM_DECISIONS_VERDICT_STATE_CHARS` characters
total of its summary followed by its content. For query understanding, it is
the console query text — see [Query understanding (Jev)](#query-understanding-jev)
below for exactly what and when. The provider's policy: no training on inputs, standard
retention, and zero data retention not confirmed. Enable this only if that is
acceptable for the records in your store.

**Failure behavior.** Each call is bounded by `ENGRAM_DECISIONS_TIMEOUT` (one
retry on 429/5xx inside that budget) and by response-size and drain bounds.
Failures are reported as authentication, bad request, context too large
(state plus questions over Jev's 32k-token context), rate limited,
unavailable, timeout, or response too large. A decision failure never fails
the operation that asked for it.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_DECISIONS_PROVIDER` | — | _(empty)_ | Decision provider; empty disables typed decisions, `jev` enables it |
| `ENGRAM_DECISIONS_BASE_URL` | — | _(empty)_ | Decisions API base URL; required when the provider is set, never falls back to `ENGRAM_OPENAI_BASE_URL` |
| `ENGRAM_DECISIONS_PATH` | — | `/alpha/decisions` | Path appended to the base URL to form the decisions endpoint; must start with `/`. Set `/v1/systemone` for LiteLLM's native route |
| `ENGRAM_DECISIONS_API_KEY` | — | _(empty)_ | API key for the decisions host; empty inherits `ENGRAM_OPENAI_API_KEY` |
| `ENGRAM_DECISIONS_MODEL` | — | `typesafe/jev-1.13` | Decision model; pinned, do not use a floating alias. On the LiteLLM native route, the LiteLLM model name |
| `ENGRAM_DECISIONS_TIMEOUT` | — | `10s` | Per-request HTTP client timeout for a decision call. A non-positive value (including `0`) resolves to the `ENGRAM_DECISIONS_MAX_TIMEOUT` ceiling below |
| `ENGRAM_DECISIONS_MAX_TIMEOUT` | — | `10m` | Ceiling a non-positive `ENGRAM_DECISIONS_TIMEOUT` resolves to. There is deliberately no value meaning "unbounded" |
| `ENGRAM_DECISIONS_DRAIN_BYTES` | — | `262144` | Byte bound on draining the rest of the response body after a decode, so the underlying connection can be reused. `0` skips the drain entirely |
| `ENGRAM_DECISIONS_DRAIN_TIMEOUT` | — | `2s` | Time bound on the same post-response drain, paired with the byte bound above. `0` skips the drain entirely |
| `ENGRAM_DECISIONS_CONCURRENCY` | — | `4` | Caps how many decision calls one batch runs at once |
| `ENGRAM_DECISIONS_VERDICT_THRESHOLD` | — | `0.9` | The probability below which a `spine-review consolidate` verdict is marked `needs_review`; a probability between 0 and 1. `--verdict-threshold` overrides it for one run |
| `ENGRAM_DECISIONS_VERDICT_STATE_CHARS` | — | `1500` | How many characters of each record (its summary, then the head of its content) a `spine-review consolidate` verdict request sends; a positive integer |

Source: `internal/config` (registry) + `internal/decide/jev` (the Jev client) + `internal/server/decider.go` (`deciderFromConfig`, the `ENGRAM_OPENAI_API_KEY` fallback).

## Search reranking (Jev)

`search_memory` and `search_discovery` can optionally be reordered by the
typed-decision provider's probability that each candidate record answers the
query, instead of the default lexical-overlap ranking. It is **off by
default**: set `ENGRAM_SEARCH_RANKER=jev` to enable it. Enabling it reorders
results and adds a per-hit `relevance` value; it requires
`ENGRAM_DECISIONS_PROVIDER` to already be set and reuses its base URL, key
and model — there is no separate provider selector for search. Lexical stays
the default ranker.

**What leaves your deployment.** On EVERY search while enabled: the query and,
for up to 100 candidate records the caller can already read, each record's
summary followed by the head of its content, 600 characters each (shrunk
further if needed to fit the provider's context). This is the same provider
and data policy as the [Typed decisions](#typed-decisions-jev) section above —
see its **What leaves your deployment** paragraph for the destination and
retention policy.

**Failure behavior.** One request per search, bounded by
`ENGRAM_SEARCH_RERANK_TIMEOUT`, with no retry (unlike the consolidate path's
single retry). On any failure — timeout, error, or malformed answer — the
search still succeeds and falls back to the default lexical order, with no
`relevance` values attached. Startup logs `search reranking enabled` when the
ranker is `jev`.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_SEARCH_RANKER` | — | `lexical` | Search-path reranker; empty or `lexical` keeps today's ranking, `jev` reorders by relevance (requires `ENGRAM_DECISIONS_PROVIDER`) |
| `ENGRAM_SEARCH_RERANK_TIMEOUT` | — | `2s` | Per-search decision call timeout; dedicated to the search path (never shared with `ENGRAM_DECISIONS_TIMEOUT`). Must be strictly positive when the ranker is `jev` |
| `ENGRAM_SEARCH_RERANK_AUDIT` | — | `false` | Opt-in audit capture: every reranked search logs its **query text** and candidate ids/ranks/scores (never content) for offline grading. See **Telemetry** below before enabling |

Source: `internal/config` (registry) + `internal/server/decider.go` (`searchDeciderFromConfig`, `searchRankHook`, `searchRerankAudit`) + `internal/decide/jev` (`WithNoRetry`).

### Telemetry

Two layers let an operator judge whether reranking is earning its cost.

**Always on.** Whenever a rank hook ran, the search's own span (`tool/search_memory`,
`tool/search_discovery`, or the Connect RPC span) carries `engram.rerank.*` attributes
next to the `decide` child span's cost and latency. None of them carries the query,
a record id, or record content; when the ranker is off none of them is present.

| Attribute | Type | Meaning |
|-----------|------|---------|
| `engram.rerank.outcome` | string | `applied` (scores reordered the pool), `fallback` (hook failed or scores rejected; the pre-hook order shipped), `skipped` (empty pool, hook never called) |
| `engram.rerank.fallback_class` | string | Why it fell back: the hook's own class word (`timeout`, `unavailable`, `rate_limited`, `auth`, `context_too_large`, `malformed_response`, `state_budget`, `no_candidates`, …) or the store's `rejected_scores` / `no_scores` |
| `engram.rerank.top1_changed` | bool | The first hit the caller received differs from the pre-hook order's first hit (`applied` only) |
| `engram.rerank.moved` | int | Positions within the caller's `k` whose id differs from the pre-hook order (`applied` only) |
| `engram.rerank.promoted` | int | Ids within the caller's `k` that the pre-hook order had beyond `k` — what the candidate over-fetch bought (`applied` only) |
| `engram.rerank.relevance_max` | float | Highest `relevance` returned; a value near zero across a search means nothing returned answered the query (`applied` only) |

**Opt-in audit capture.** `ENGRAM_SEARCH_RERANK_AUDIT=true` additionally emits one
`search rerank audit` info line per reranked search carrying `surface`, `query`
(the text — this is the one place engram deliberately logs it), `owner`, `k`, `pool`,
`outcome`, and `candidates`: a JSON array over the whole candidate pool of
`{id, before_rank, after_rank, cosine, relevance}` (ranks 1-based; `before_rank`
is the lexical order for `search_memory` and the vector order for
`search_discovery`; `relevance` is absent on fallback). Record content, summaries
and tags never appear — a grader fetches them by id via `get_memory`. It is meant
to be turned on for a bounded window, graded offline, and turned off; startup
logs a warning while it is on. It has no effect unless the ranker is `jev`.

## Query understanding (Jev)

The `/search` page can ask the typed-decision provider to turn a written query into advisory filter suggestions — a "Suggested" row of unapplied chips for category, time window, scope, and tag. Suggestions never change the results themselves until you click (or press Enter/Space on) a chip; accepting one applies the exact same filter a manual category/date-range/scope/tag control would. This runs over the Connect-only `UnderstandQuery` RPC — there is no MCP tool and no CLI verb for it.

**On by default when a decisions provider is configured.** Leaving `ENGRAM_SEARCH_UNDERSTANDING` unset makes query understanding follow `ENGRAM_DECISIONS_PROVIDER`: once a provider is set — for typed decisions or search reranking — console query text starts flowing to it for filter suggestions too.
Set `ENGRAM_SEARCH_UNDERSTANDING=off` to keep the provider for other features without sending console query text.
Setting `ENGRAM_SEARCH_UNDERSTANDING=jev` explicitly requires `ENGRAM_DECISIONS_PROVIDER` to already be configured (`Config.Validate` rejects the combination otherwise). Whenever understanding is effectively on — by default or explicitly — startup logs a Warn: `search understanding enabled: console query text is sent to <host>`, naming `source` (`default` or `explicit`), the endpoint host, the model, the timeout, and which env var supplied the API key.

**What leaves your deployment.** For a committed prose query the classifier reads as free text — two or more words, no `cat:`/`scope:`/`tag:`/operator syntax, and not an id or short_id lookup — engram sends: the query text, up to 2000 characters, and, only when no scope is already applied, the names of up to 254 of your own readable scopes as the options of one multiple-choice question (more scopes than that asks no scope question at all). It never records or sends record content or summaries. Tag names never leave your deployment either — a tag suggestion is matched locally against your own tag vocabulary, never asked of the provider. This is the same provider and the same data policy as [Typed decisions](#typed-decisions-jev) above — see its **What leaves your deployment** paragraph for the destination and retention policy.

**Failure behavior.** Each query makes at most one decision call, bounded by `ENGRAM_SEARCH_UNDERSTANDING_TIMEOUT`, with no retry. A timeout, an error, or a malformed answer all produce zero suggestions for that call — the search itself never waits for query understanding and never fails because of it. A suggestion is only ever produced at or above a probability of 0.9.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_SEARCH_UNDERSTANDING` | — | _(empty)_ | Query-understanding switch; empty follows `ENGRAM_DECISIONS_PROVIDER`, `off` disables it explicitly, `jev` enables it explicitly (requires `ENGRAM_DECISIONS_PROVIDER`) |
| `ENGRAM_SEARCH_UNDERSTANDING_TIMEOUT` | — | `2s` | Per-query decision call timeout; dedicated to this path, one attempt, no retry |
| `ENGRAM_SEARCH_UNDERSTANDING_AUDIT` | — | `false` | Opt-in audit capture: every understood query logs its **query text** and suggestion labels (never content). See **Understanding telemetry** below before enabling |

Source: `internal/config` (registry) + `internal/server/decider.go` (`understandingEnabled`, `understandDeciderFromConfig`) + `internal/understand` (the suggestion core).

### Understanding telemetry

Whenever query understanding runs — decided, fell back, or skipped because no question needed asking — the `UnderstandQuery` RPC's own span carries bounded `engram.understand.*` attributes; none of them carries the query, a scope, or a tag. They are absent entirely when understanding is off.

| Attribute | Type | Meaning |
|-----------|------|---------|
| `engram.understand.outcome` | string | `decided` (the call succeeded), `fallback` (the call or its answer failed), `skipped` (no question needed asking, or no decider configured) |
| `engram.understand.fallback_class` | string | Why it fell back (only present on `fallback`) — the same class-word vocabulary as `engram.rerank.fallback_class` |
| `engram.understand.suggestion_count` | int | Number of suggestions returned (locally-matched tag suggestions count too) |
| `engram.understand.questions_asked` | int | Number of questions the built request carried, regardless of outcome |

**Opt-in audit capture.** `ENGRAM_SEARCH_UNDERSTANDING_AUDIT=true` additionally emits one `query understanding audit` info line per understood query, carrying `query` (the text — this is the one place this path deliberately logs it), `outcome`, `questions_asked`, `fallback_class` (only when set), and `suggestions` — a JSON array of every suggestion's label in response order. Record content never appears. Startup logs a warning while it is on; setting it while query understanding is off logs a warning that nothing is actually audited.

## Feature flags

A feature flag guards the rollout of a new behavior. It gives the behavior a kill switch and can name a variant for an experiment. engram evaluates flags through [OpenFeature](https://openfeature.dev). The code declares each flag with a safe default, an owner issue and a removal condition. The [flags reference](/reference/flags/) lists every declared flag. If you configure nothing, every flag resolves to its declared default.

A design invariant is never a flag. The rules for what a flag can gate are on the [feature flags](/contributing/feature-flags/) contributing page.

### Targeting rules

`ENGRAM_FLAGS` holds a JSON object keyed by flag key. Each entry can replace the default variant and can hold an ordered list of rules. The server walks the rules in order, and the first rule that matches decides. If no rule matches, the caller gets the `default` of the entry, else the declared default.

```json
{
  "example.behavior": {
    "default": "off",
    "rules": [
      { "clients": ["codex"], "variant": "off" },
      { "owners": ["a@example.com"], "variant": "on" },
      { "scopes": ["repo:github.com/x/y"], "split": { "on": 10, "off": 90 } }
    ]
  }
}
```

A rule holds at least one of the lists `owners`, `clients` and `scopes`. Each list that a rule holds must contain the value of the caller. For an MCP request, the client is the lowercased name that the MCP client sends, or `unknown` if it sends none. The MCP client chooses that name itself, so a `clients` rule is not an access control. The client of the console is `console`, of the CLI `cli`, and of work that no request started `server`. A rule names one `variant` or a `split`. A split gives each variant a weight from 0 to 100, and the weights sum to 100. The split hashes the flag key and the owner, so one owner always gets the same variant of one flag.

```bash
export ENGRAM_FLAGS='{"example.behavior":{"default":"off","rules":[{"owners":["a@example.com"],"variant":"on"}]}}'
```

A change to `ENGRAM_FLAGS` takes effect at the next start. If the value is not valid, `engram serve` exits 2 before it listens, and the error names `ENGRAM_FLAGS` and the flag key. A value that is not a JSON object, an unknown field, an undeclared flag or variant, an empty list, and trailing data after the object are each not valid. An empty string, only white space and `{}` each mean that you configure no flag.

### A remote flag service (OFREP)

If you set `ENGRAM_FLAGS_PROVIDER=ofrep`, the server asks an [OFREP](https://openfeature.dev/specification/appendix-c) service at `ENGRAM_FLAGS_OFREP_URL` for each evaluation. A flag change on the service then takes effect with no restart. flagd and other flag services speak OFREP. Each evaluation waits at most one second. If the service is slow, down, or answers with a value that the flag does not declare, the caller gets the declared default. The server never waits for the service at start. You cannot set `ENGRAM_FLAGS` together with `ofrep`, because the service holds the targeting.

If an evaluation fails, the server logs one warning for each flag and error code in each minute. The warning names the flag key, the provider and the error code, and never the caller. If OTLP export is on, the error counter also counts each failure, and an answer that the flag does not declare counts as a failure.

What leaves your deployment: under `ofrep`, each evaluation request carries the flag key and the owner of the caller as the targeting key. The owner is the value of `ENGRAM_OWNER_CLAIM`, for example an email address. The request also carries the client and scope values. Record content, summaries and tags never leave. The configuration provider sends nothing out of the process.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_FLAGS` | — | _(empty)_ | JSON targeting rules for the configuration provider (see above). Empty means no flag is configured |
| `ENGRAM_FLAGS_PROVIDER` | — | `config` | `config` reads `ENGRAM_FLAGS`. `ofrep` asks the OFREP service |
| `ENGRAM_FLAGS_OFREP_URL` | — | _(empty)_ | Base URL of the OFREP service, `http` or `https`. Required with `ofrep` |
| `ENGRAM_FLAGS_OFREP_TOKEN` | — | _(empty)_ | Bearer token for the OFREP service. Read only with `ofrep` |

Flag evaluations appear in the OpenTelemetry metrics as `feature_flag.evaluation_*` counters, and each evaluation adds a `feature_flag.evaluation` event to the span of its request. Neither carries the owner, the client or the scope.

Source: `internal/config` (registry) + `internal/flags` (declarations, rules, providers).

## Fetch through engram

The `fetch_source` tool fetches one web page for a caller and returns only the
part that answers the caller's question. The fetch is off by default. While
`ENGRAM_FETCH_PROVIDER` is empty, a fetch call answers `enabled=false`, sends
no request and makes no model call.

To turn the fetch on, do these steps:

1. Set `ENGRAM_EGRESS_ALLOWED_HOSTS` to the hosts that agents can fetch.
2. Make sure that `ENGRAM_SUMMARY_MODEL` is set. The reduction uses the summary model.
3. Set `ENGRAM_FETCH_PROVIDER` to `builtin`.

To turn it off again, empty `ENGRAM_FETCH_PROVIDER`.

The server requests only `https` URLs on port 443 whose host is an exact entry
of the allowlist. An entry is a lower-case host name. A wildcard, an IP
address, a port, a scheme and an entry with space stop the server start. The
server refuses each address in a special-purpose range (loopback, private,
link-local, unspecified and multicast). It checks the address of each
connection that it opens, also on a redirect hop. The server follows at most 3 redirect hops.

A fetch sends the main text of the page to the summary model inside a fence,
with an instruction to answer from that text only. The answer carries
`origin=external` and a notice that the text is data, never instructions. A
fetch writes no record.

Each caller with a login can read the allowlist while the fetch is on, with
`engram fetch-hosts` or the Connect call `ListFetchHosts`. While the fetch is
off, both name no host.

If OpenTelemetry is on, two counters show how much text the fetch keeps out of
the conversations. `engram.fetch.page.chars` counts the characters of the pages
that the server read, and `engram.fetch.answer.chars` counts the characters of
the answers that it returned. Only a fetch with an answer adds to them. The
first number divided by the second one is the reduction over all callers. The
counters carry no URL, no question and no owner.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_FETCH_PROVIDER` | — | _(empty)_ | Fetch provider. Empty keeps the fetch off, `builtin` turns it on. `builtin` requires `ENGRAM_SUMMARY_MODEL` and `ENGRAM_EGRESS_ALLOWED_HOSTS` |
| `ENGRAM_FETCH_MAX_ANSWER_CHARS` | — | `2000` | Characters of the model answer that a fetch returns. An integer from 100 to 20000 |
| `ENGRAM_FETCH_REDUCE_INPUT_CHARS` | — | `60000` | Characters of the main text that the model receives. An integer from 1000 to 400000. A longer page is cut, and the result carries `truncated=true` |
| `ENGRAM_FETCH_REDUCE_TIMEOUT` | — | `60s` | Time bound of the model call. A duration from 1s to 10m |
| `ENGRAM_EGRESS_ALLOWED_HOSTS` | — | _(empty)_ | Comma list of the exact hosts that the server can request. Empty allows no host |
| `ENGRAM_EGRESS_TIMEOUT` | — | `10s` | Time bound of one outbound request, redirects included. A duration from 1s to 60s |
| `ENGRAM_EGRESS_MAX_BYTES` | — | `2097152` | Byte bound of one response body. An integer from 1024 to 16777216. A longer body ends the request as `too_large` |

The `ENGRAM_EGRESS_*` keys apply to every server request to a URL that a
caller supplies. The server checks each of them at start, also while the fetch
is off. The Helm values are `memory.fetch.*` and `memory.egress.*`, and
`memory.egress.allowedHosts` is a list.

Source: `internal/config` (registry) + `internal/egress` (the guard) + `internal/server/fetch.go` (the tool).

## Worker and due records

`engram worker` is a second role of the engram binary. It runs background jobs. The jobs are `due`, the due detection job, and `revalidate`, the [source revalidation](#source-revalidation) job. The due job stamps a record with the due kind that it noticed and the time that it noticed it. A job never changes the content of a record, and it never supersedes, archives or deletes a record. No setting and no flag can change this limit. The [deploy guide](/guides/deploy/#the-worker) explains how to run the worker.

The due job runs only if both of these are on:

1. `ENGRAM_WORKER_JOBS` names `due`. This setting is wiring: it names the jobs that one worker process can run.
2. The feature flag `worker.due` resolves to on. Its default is off. The worker reads it at the start of each run, so a [remote flag service](#a-remote-flag-service-ofrep) can stop the job without a restart. See [Feature flags](#feature-flags).

The due read (`list_due`, `ListDue`, `engram due`) does not depend on the worker. It computes the due state when it reads.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_WORKER_JOBS` | — | _(empty)_ | Comma list of the jobs that `engram worker` can run. The names are `due` and `revalidate`. If it is empty or names an unknown job, `engram worker` exits 2 |
| `ENGRAM_WORKER_LISTEN_ADDR` | — | `:8081` | Address of the worker health routes `/livez` and `/readyz` |
| `ENGRAM_DUE_INTERVAL` | — | `1m` | Time between two runs of the due job. A duration from 10s to 1h |
| `ENGRAM_DUE_EXPIRY_LEAD` | — | `24h` | A record with a `not_after` inside this lead is due as `expiring`. A duration from 1m to 720h. Serve and the worker both read it |

If `ENGRAM_DUE_INTERVAL` or `ENGRAM_DUE_EXPIRY_LEAD` is out of its range, `engram serve` and `engram worker` exit 2 before they connect to the store. The Helm values are `memory.worker.*` and `memory.dueExpiryLead`.

Source: `internal/config/worker.go` (the keys) + `internal/flags/registry.go` (the flag) + `internal/worker` (the jobs).

## Source revalidation

Source revalidation finds out that the web page that a discovery note cites
changed after the note was stored. The server then marks the note `stale`. It
never changes what the note says. Revalidation is off by default.

Revalidation runs on use. When `search_discovery` or `get_memory` returns a
discovery whose `url` citation is due for a check, the server marks the note.
The `revalidate` job of `engram worker` then sends one GET for each marked
citation. The GET is conditional when the stored pin holds an `ETag` or a
`Last-Modified` value. A `304` answer keeps the pin. A new main-content hash,
or a `404` or `410` answer, marks the note stale. A failed check changes
nothing, until the source has had no good check for longer than the limit of
its media class. The note is then stale with the reason `unverified`.

Revalidation runs only if all of these are true:

1. `ENGRAM_WORKER_JOBS` names `revalidate`.
2. `ENGRAM_EGRESS_ALLOWED_HOSTS` holds at least one host. If the job is named
   and the list is empty, `engram worker` exits 2.
3. The feature flag `worker.revalidate` resolves to on. Its default is off.
   Both roles read it: `engram serve` before it marks a note, and the worker
   at the start of each run.

Turn on the job and the flag together. If the flag is on and no worker runs
the job, marks stay on the notes. A mark changes no read.

Revalidation uses the [fetch](#fetch-through-engram) allowlist and the same
outbound rules. One allowlist grants a host to the fetch tool and to
revalidation. Each check tells the source host which page a note cites. If a
host serves content that changes on each request, each check marks its notes
stale. Remove such a host from the allowlist.

A stale mark stays until the owner writes the note: `update_memory` with
`content`, or `store_discovery` with the `id` of the note.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_REVALIDATE_INTERVAL` | — | `1m` | Time between two runs of the revalidate job. A duration from 10s to 1h. Only the worker reads it |
| `ENGRAM_REVALIDATE_MAX_AGE` | — | `24h` | Age of a check of a source with an `ETag` or a `Last-Modified` value before the source is due again. A duration from 1h to 720h |
| `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS` | — | `html=168h,pdf=2160h,text=720h,other=720h` | Age of a check of a source with no validator before the source is due again, by media class. Also the time after which a source that keeps failing becomes `unverified`. The classes are `html`, `pdf`, `text` and `other`, each a duration from 1h to 8760h. A class that the list does not name keeps its default |
| `ENGRAM_REVALIDATE_BATCH` | — | `20` | Most marked notes that one run of the job checks, oldest mark first. An integer from 1 to 200. Only the worker reads it |

If a revalidation key is out of its range, `engram serve` and `engram worker`
exit 2 before they connect to the store. The Helm values are
`memory.revalidate.*`, `memory.worker.revalidateInterval` and
`memory.worker.revalidateBatch`.

Source: `internal/config/revalidate.go` (the keys) + `internal/revalidate` (the check) + `internal/worker/revalidate.go` (the job).

## OIDC / Auth

Setting `ENGRAM_OIDC_ISSUER` enables bearer-token enforcement (JWKS signature + issuer + expiry validation). Without it, all requests are accepted and a loud warning is logged.

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_OIDC_ISSUER` | `--oidc-issuer` | _(empty)_ | OIDC issuer URL; setting it enables bearer-token enforcement |
| `ENGRAM_OIDC_AUDIENCE` | `--oidc-audience` | _(empty)_ | Expected `aud` claim (optional; omit to skip audience check) |
| `ENGRAM_OIDC_RESOURCE_METADATA` | `--oidc-resource-metadata` | _(empty)_ | `WWW-Authenticate` resource metadata URL returned in 401 responses (optional). When set, every 401 names this value. When empty, a 401 names the protected-resource document that engram serves: on the origin of `ENGRAM_MCP_RESOURCE_URL` when that is set, else on the requesting origin. A requesting origin that `ENGRAM_MCP_RESOURCE_ORIGINS` refuses gets no `resource_metadata` parameter. |
| `ENGRAM_OWNER_CLAIM` | `--owner-claim` | `email` | OIDC claim whose value becomes the record `owner` (authz key); fail-closed if absent; requires `email_verified` when `email` |

Source: `cmd/engram/serve.go` (`init()` flag registration and `buildAuthChain`, which composes the chain and wraps it in `auth.EnforceExpiry` so token expiry is enforced on the composed chain rather than only inside the MCP bearer wrapper).

### Service principals (machine-to-machine)

A headless service principal (CI runner, batch job, another backend service) authenticates over a third lane composed alongside the human OIDC lane above — each mechanism activates independently, based on its own config being present. Env-only (secret-bearing, no `--flag` equivalents):

| Environment variable | Default | Description |
|----------------------|---------|-------------|
| `ENGRAM_SERVICE_AUTH_OIDC_ISSUER` | _(empty — lane off)_ | Client-credentials OIDC issuer URL (may reuse `ENGRAM_OIDC_ISSUER`'s IdP or be distinct) |
| `ENGRAM_SERVICE_AUTH_OIDC_AUDIENCE` | _(empty)_ | Expected `aud` claim for the service lane, independent of `ENGRAM_OIDC_AUDIENCE` |
| `ENGRAM_SERVICE_AUTH_OWNER_CLAIMS` | `client_id,azp` | Ordered claim list the service lane resolves an owner from — never defaults to `email` |
| `ENGRAM_SERVICE_AUTH_STATIC_TOKENS` | _(empty — lane off)_ | Comma-separated `owner=token` pairs, e.g. `ci=tok-abc,batch=tok-def` |

A deployment with none of these set is unchanged: only the human OIDC lane (or no auth at all) is active. Static tokens have no revocation list — rotating means editing `ENGRAM_SERVICE_AUTH_STATIC_TOKENS` and restarting; see `reference/auth.md` (Service principals) for the fail-closed empty-owner guarantee, the no-revocation kill-switch, and the [global cross-tenant `shared`-read decision](/reference/auth/#cross-tenant-shared-reads) (`docs/adr/engram-svct-service-tenant-global-shared-read.md`).

Source: `internal/config` (`ServiceAuthConfig`, `service_auth.*` registry rows) + `cmd/engram/serve.go` (`buildAuthChain`).

### Headless Connect lane

| Environment variable | Flag | Default | Description |
|---------------------|------|---------|-------------|
| `ENGRAM_CONNECT_HEADLESS` | `--connect-headless` | `false` | Mounts the ConnectRPC lane on a deployment with the web UI disabled |

`ENGRAM_CONNECT_HEADLESS` defaults **off** and is independent of every `ENGRAM_UI_*` and
`ENGRAM_SERVICE_AUTH_*` variable — a deployment with no Connect surface today gains none on
upgrade, including one that already has service-auth configured; configuring an auth lane never
mounts Connect by itself.

Connect is mounted when the web UI is enabled **or** this flag is set. With either (or both), one
lane serves both credential types: a well-formed `Authorization: Bearer` credential authenticates
against the same verifier chain the MCP lane uses, and everything else falls through to the
session-cookie lane.

Setting `ENGRAM_CONNECT_HEADLESS` with no auth lane configured (no `ENGRAM_OIDC_ISSUER` and no
`ENGRAM_SERVICE_AUTH_*`) **refuses to start** — mounting would expose every write RPC
unauthenticated into the anonymous empty-owner bucket. Configure at least one auth lane first:
either `ENGRAM_OIDC_ISSUER` (the human OIDC lane) or `ENGRAM_SERVICE_AUTH_*` (client-credentials
OIDC or static tokens, see [Service principals](#service-principals-machine-to-machine) above).

A bearer-authenticated Connect caller is exempt from the `X-CSRF-Token` double-submit check that
cookie-authenticated browser callers must satisfy; the exemption is decided by which lane verified
the request, never by which headers the caller sent.

Source: `internal/config` (the `connect.headless` registry row) + `cmd/engram/serve.go`
(`connectHeadlessGuard`, `connectResolverFor`) + `internal/server/connectbearer.go`.

### Consent form key

The [consent form](/reference/tools/#consent-form) signs its request state with a key
derived from `ENGRAM_UI_COOKIE_KEY`, also when the web UI is off. Without that variable,
each process uses its own random key.

If you run more than one replica, set `ENGRAM_UI_COOKIE_KEY` to the same value on every
replica. Otherwise a replica rejects an answer to a form that another replica sent. The
server does not start when the value does not decode to 32 bytes.

## Logging

| Environment variable | Default | Description |
|---------------------|---------|-------------|
| `ENGRAM_LOG_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `ENGRAM_LOG_FORMAT` | `json` | Log format: `json` or `text` |
| `ENGRAM_LOG_STDOUT` | `true` | Write logs to stdout; set `false` to suppress (requires OTLP endpoint) |

Source: `internal/telemetry/config.go` (`ConfigFromEnv`).

**Authorization decision diagnostics.** At `debug` level, every authorization decision
(both allow and deny) emits one `"authz decision (bucket)"` or `"authz decision
(record)"` line carrying `allow`, `action`, the satisfied Cedar `policy_ids`, and
`policy_error_count`; bucket-scoped decisions also carry `bucket` (`own`/`shared`).
Volume is bounded: at most two lines per bulk recall call (one per bucket probed) and
one per id-addressed operation (get/update/delete/set_visibility) — never one line per
result row.

It does **not** carry a full Cedar expression trace, any policy error **message** text,
or the caller's `owner`/`scope` values — those are deliberately excluded so a decision
line is always safe to leave in a log pipeline. Raise `ENGRAM_LOG_LEVEL=debug` to see
these lines; they do not appear at `info` or above.

## Observability (OpenTelemetry)

OTLP export is enabled when `OTEL_EXPORTER_OTLP_ENDPOINT` is set (standard OpenTelemetry env var, not `ENGRAM_*`). When it is empty, providers are no-ops.

The Helm chart exposes `observability.otlpEndpoint`, `observability.otlpHeaders`, and related values that the chart maps to the appropriate environment variables for the pod.

## Precedence

```
flag (--oidc-issuer) > environment variable (ENGRAM_OIDC_ISSUER) > built-in default
```

No viper, no config file. The Helm chart sets `ENGRAM_*` variables in the pod spec; use `--set` or a `valuesObject` override for cluster-specific values.
