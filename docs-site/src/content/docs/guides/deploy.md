---
title: Deploy
description: Deploy engram via Helm (recommended) or Docker.
---

## Helm (recommended)

The `charts/engram` chart deploys the engram server and a Qdrant instance together.

### Install

```sh
helm install engram oci://ghcr.io/seanb4t/charts/engram \
  --namespace agent-memory \
  --create-namespace \
  --set memory.openai.baseURL=http://litellm.litellm.svc.cluster.local:4000 \
  --set memory.oidc.issuer=https://auth.example.com
```

### Key values

The chart sets `ENGRAM_*` environment variables from these Helm values. Supply the cluster-specific ones via `--set` or a `valuesObject`:

| Helm value | `ENGRAM_*` variable set | Description |
|-----------|---------------------|-------------|
| `memory.listenAddr` | `ENGRAM_LISTEN_ADDR` | Listen address (default `:8080`) |
| `memory.mcpListenAddr` | `ENGRAM_MCP_LISTEN_ADDR` | Second listen address that serves only MCP and discovery, for example `:8081` (empty → one port). See [Public MCP port](#public-mcp-port) |
| `memory.mcpPath` | `ENGRAM_MCP_PATH` | MCP transport path (empty → `/mcp`; `/` restores the legacy root catch-all) |
| `memory.mcpResourceUrl` | `ENGRAM_MCP_RESOURCE_URL` | Public URL clients reach the MCP endpoint on (empty → derived per request) |
| `memory.mcpResourceOrigins` | `ENGRAM_MCP_RESOURCE_ORIGINS` | Comma-separated origins that the derived mode can name (empty → every origin). Leave `memory.mcpResourceUrl` empty when you set this |
| `memory.openai.baseURL` | `ENGRAM_OPENAI_BASE_URL` | Embeddings endpoint URL (cluster must supply) |
| `memory.embed.model` | `ENGRAM_EMBED_MODEL` | Embed model name (default `ollama/bge-m3`) |
| `memory.embed.dim` | `ENGRAM_EMBED_DIM` | Vector dimension (default `1024`) |
| `memory.summarize.model` | `ENGRAM_SUMMARY_MODEL` | Auto-summary chat model, served by `memory.openai.baseURL` (empty disables auto-summary) |
| `memory.summarize.maxChars` | `ENGRAM_SUMMARY_MAX_CHARS` | Max generated-summary length (default `280`) |
| `memory.qdrant.collection` | `ENGRAM_QDRANT_COLLECTION` | Qdrant collection name (default `memory`) |
| `memory.qdrant.quantization` | `ENGRAM_QDRANT_QUANTIZATION` | Vector quantization of the collection: `int8` (default), `off`, or `unmanaged` |
| `memory.qdrant.schemaTimeoutSeconds` | `ENGRAM_QDRANT_SCHEMA_TIMEOUT` | Startup schema-provisioning budget in whole seconds (default `120`) |
| `memory.qdrant.startupTimeoutSeconds` | `ENGRAM_QDRANT_STARTUP_TIMEOUT` | How long `engram serve` retries connecting to Qdrant and creating its collection at startup, in whole seconds (default `60`) |
| `memory.oidc.issuer` | `ENGRAM_OIDC_ISSUER` | OIDC issuer URL; setting it enables bearer-token enforcement |
| `memory.oidc.audience` | `ENGRAM_OIDC_AUDIENCE` | Expected OIDC audience (optional) |
| `memory.oidc.resourceMetadata` | `ENGRAM_OIDC_RESOURCE_METADATA` | WWW-Authenticate resource metadata URL (optional) |
| `memory.decisions.provider` | `ENGRAM_DECISIONS_PROVIDER` | Typed-decision provider; empty (default) disables it, `jev` enables it |
| `memory.decisions.baseURL` | `ENGRAM_DECISIONS_BASE_URL` | Decisions API base URL; required when `provider` is set, never falls back to `memory.openai.baseURL` |
| `memory.decisions.path` | `ENGRAM_DECISIONS_PATH` | Path appended to the base URL (empty → binary default `/alpha/decisions`; `/v1/systemone` for LiteLLM's native route) |
| `memory.decisions.model` | `ENGRAM_DECISIONS_MODEL` | Decision model (default `typesafe/jev-1.13`, pinned) |
| `memory.decisions.timeout` | `ENGRAM_DECISIONS_TIMEOUT` | Per-request decision call timeout (empty → binary default `10s`) |
| `memory.decisions.concurrency` | `ENGRAM_DECISIONS_CONCURRENCY` | Cap on concurrent decision calls per batch (empty → binary default `4`) |
| `memory.fetch.provider` | `ENGRAM_FETCH_PROVIDER` | Fetch provider of `fetch_source`; empty (default) keeps the fetch off, `builtin` turns it on. See [Fetch through engram](/guides/configure/#fetch-through-engram) |
| `memory.fetch.maxAnswerChars` | `ENGRAM_FETCH_MAX_ANSWER_CHARS` | Bound of a fetch answer in characters (empty → binary default `2000`) |
| `memory.fetch.reduceInputChars` | `ENGRAM_FETCH_REDUCE_INPUT_CHARS` | Bound of the page text sent to the model in characters (empty → binary default `60000`) |
| `memory.fetch.reduceTimeout` | `ENGRAM_FETCH_REDUCE_TIMEOUT` | Timeout of one answer reduction (empty → binary default `60s`) |
| `memory.egress.allowedHosts` | `ENGRAM_EGRESS_ALLOWED_HOSTS` | List of exact lower-case host names that the server can fetch from; empty (default) allows no host |
| `memory.egress.timeout` | `ENGRAM_EGRESS_TIMEOUT` | Timeout of one outbound request (empty → binary default `10s`) |
| `memory.egress.maxBytes` | `ENGRAM_EGRESS_MAX_BYTES` | Bound of one outbound response body in bytes (empty → binary default `2097152`) |
| `memory.search.ranker` | `ENGRAM_SEARCH_RANKER` | Search ranker; `lexical` (default; renders no variable) or `jev` (opt-in reranking of `search_memory` and `search_discovery` by the decision provider, adding a per-hit `relevance`; requires `memory.decisions.provider`) |
| `memory.search.rerankTimeout` | `ENGRAM_SEARCH_RERANK_TIMEOUT` | Per-search rerank call timeout, one attempt and no retry (empty → binary default `2s`) |
| `memory.search.rerankAudit` | `ENGRAM_SEARCH_RERANK_AUDIT` | `"true"` logs every reranked search's query text and candidate ids (never content) for offline grading; empty renders no variable (off). Only rendered with `ranker: jev` |
| `memory.search.understanding` | `ENGRAM_SEARCH_UNDERSTANDING` | Console query-understanding switch; empty (default) follows `memory.decisions.provider` (on once a provider is set), `"off"` opts out explicitly, `"jev"` turns it on explicitly |
| `memory.search.understandingTimeout` | `ENGRAM_SEARCH_UNDERSTANDING_TIMEOUT` | Per-query understanding call timeout, one attempt and no retry (empty → binary default `2s`) |
| `memory.search.understandingAudit` | `ENGRAM_SEARCH_UNDERSTANDING_AUDIT` | `"true"` logs each understood console query's text and suggestion labels (never record content) for offline grading; empty renders no variable (off) |
| `memory.flags` | `ENGRAM_FLAGS` | Map of flag key to `default` and `rules`, rendered as JSON. An empty map (the default) renders no variable, so every flag resolves to its declared default |
| `memory.flagsProvider` | `ENGRAM_FLAGS_PROVIDER` | `config` (the binary default when empty) reads `memory.flags`. `ofrep` asks an OFREP flag service |
| `memory.flagsOfrep.url` | `ENGRAM_FLAGS_OFREP_URL` | Base URL of the OFREP service. Required with `flagsProvider: ofrep` |
| `memory.flagsOfrep.tokenSecret` | `ENGRAM_FLAGS_OFREP_TOKEN` | `name` and `key` of the Secret that holds the bearer token for the OFREP service. Secret-backed only |

`ENGRAM_QDRANT_ADDR` is set automatically by the chart to the in-cluster Qdrant service address and does not need a Helm value.

The `ENGRAM_OPENAI_API_KEY` value comes from a Kubernetes Secret (`memory.openai.apiKeySecret`).

`ENGRAM_DECISIONS_API_KEY` comes from `memory.decisions.apiKeySecret`; left
empty, the server inherits the `ENGRAM_OPENAI_API_KEY` secret. Every
`memory.decisions.*` variable renders only when `memory.decisions.provider`
is set.

Both `memory.search.rerankTimeout` and `memory.search.rerankAudit` render
only when `memory.search.ranker` is set to a value other than `lexical`, so
a default install is unchanged. `jev` needs `memory.decisions.provider`
with its base URL and key, and without it the server refuses to start and
names both variables. While `jev` is on, every search sends the query and
candidate record text to the decisions provider, and a failed or slow call
falls back to lexical order without failing the search — read
[Search reranking (Jev)](/guides/configure/#search-reranking-jev) before
enabling it.

The three `memory.search.understanding*` values render only when set,
independent of `memory.search.ranker`. With `memory.decisions.provider` set
and `memory.search.understanding` left empty, console query understanding
is **ON**: `/search` sends console query text to that provider for
advisory filter suggestions. Set `memory.search.understanding: off` to
disable it while keeping the provider for other features — read
[Query understanding (Jev)](/guides/configure/#query-understanding-jev)
before deploying with a decisions provider configured.

You write `memory.flags` as YAML, and the chart renders it as the JSON value of `ENGRAM_FLAGS`. An invalid value stops the start with exit code 2. You cannot set `memory.flags` together with `flagsProvider: ofrep`. Under `ofrep`, each evaluation sends the owner, the client and the scope of the caller to the service. Read [Feature flags](/guides/configure/#feature-flags) before you target a flag.

```yaml
memory:
  flags:
    example.behavior:
      default: "off"
      rules:
        - owners: ["a@example.com"]
          variant: "on"
```

For the full environment variable reference, see [Configure](/guides/configure/).

### Public MCP port

Set `memory.mcpListenAddr` to an address such as `:8081` to open a second
port that serves only MCP. The chart then adds a container port and a
Service port, both named `mcp`, on the port number of that address. The two
ports serve different routes:

- The `http` port (8080) serves every route: the MCP transport, the
  protected-resource paths, the console, the login routes and the Connect
  API.
- The `mcp` port serves only the MCP transport at the MCP path and the two
  protected-resource paths. Every other path gets a 404.

The server does not start with `memory.mcpListenAddr` set unless you
configure an auth lane (`memory.oidc.issuer` or `memory.serviceAuth.*`). The
chart refuses an address with no port, and an address on a loopback host
such as `127.0.0.1:8081`, which the Service port cannot reach.

Point a public ingress, for example a Cloudflare tunnel, at the `mcp`
Service port. Do not use an `expose.*` route for the public name, because
those routes target the `http` port. The console and the Connect API are
then not reachable through the public name, and the proxy needs no path
filter. The client verbs of the `engram` CLI use the Connect API, so run
them against a name that reaches the `http` port.

Set `memory.mcpResourceOrigins` to the public origins, so that engram
points clients at no other origin in its `401` challenge and its path-suffix
protected-resource document. If two names reach the same server, list both:
each name then gets its own document. `engram login` works through any name,
listed or not, because the host-only document answers every origin.

On shutdown, engram ends the open legacy MCP event streams on both ports, so
the shutdown does not wait for them. Clients open a new stream to the next
pod. A 2026-07-28 client holds no request open, so the shutdown does not wait
for it either. See [MCP protocol versions](#mcp-protocol-versions).

Hosted connectors, such as a claude.ai or ChatGPT custom connector, reach
engram at the public name plus the MCP path, for example
`https://engram.example.com/mcp`. Each connector signs in through the
authorization server that the protected-resource document names.

A connector gives the client the MCP tools only. On claude.ai you can also add
`seanb4t/engram` as a plugin marketplace by hand. The engram skills then load
in chat, as observed on 2026-10-20. The plugin hooks do not load in chat.
[Client capabilities](/reference/clients/) lists what each client gets.

### Summary sweep

`memory.summarize.cronjob.enabled: true` adds the CronJob `memory-mcp-summarize`. It runs
`engram summarize-missing --all-scopes` with the image and the environment of the Deployment, so
it needs `memory.summarize.model`. The container runs as the nonroot user of the image, with a
read-only root filesystem.

| Helm value | Default | Description |
|-----------|---------|-------------|
| `memory.summarize.cronjob.schedule` | `0 3 * * *` | Cron schedule of the sweep |
| `memory.summarize.cronjob.timeout` | `25m` | `--timeout` of the sweep, its wall-clock cap |
| `memory.summarize.cronjob.activeDeadlineSeconds` | `1800` | Hard cap of one scheduled run in seconds, retries included. Keep it above `timeout` |
| `memory.summarize.cronjob.backoffLimit` | `2` | Retries of a failed sweep within one scheduled run. A sweep that reaches `timeout` leaves no time for a retry |
| `memory.summarize.cronjob.resources` | requests `25m`/`64Mi`, limits `200m`/`128Mi` | Resources of the sweep container |

### The worker

`engram worker` runs background jobs in a process apart from the server. The only job is `due`.
It finds the records that became due and stamps each one with the due kind and the time that it
noticed it. A due record is a scheduled record whose reveal time passed, or whose expiry is near
or passed. `engram serve` runs no job.

A job writes only its own two keys, `due_noticed_kind` and `due_noticed_at`. It never changes
the content, summary, tags or window of a record. It never creates, supersedes, archives,
restores or deletes a record. This limit is code, so no setting and no flag can change it.

`memory.worker.enabled: true` adds the Deployment `memory-mcp-worker`. It has one replica and the
`Recreate` strategy, so a rollout never runs two workers at once. It runs `/engram worker` with
the image, the environment and the CA bundle of the server. Its liveness probe calls `/livez`
and its readiness probe calls `/readyz`, on port 8081. `/readyz` answers HTTP 200 while the last
Qdrant health check passed. Every other route answers HTTP 404.

| Helm value | Default | Description |
|-----------|---------|-------------|
| `memory.worker.enabled` | `false` | Renders the worker Deployment |
| `memory.worker.jobs` | `[due]` | `ENGRAM_WORKER_JOBS`, the jobs that this worker runs |
| `memory.worker.dueInterval` | empty (`1m`) | `ENGRAM_DUE_INTERVAL`, how often the due job runs, from `10s` to `1h` |
| `memory.worker.resources` | requests `10m`/`32Mi`, limits `200m`/`128Mi` | Resources of the worker container |
| `memory.dueExpiryLead` | empty (`24h`) | `ENGRAM_DUE_EXPIRY_LEAD`, how long before its expiry a record is due as expiring. Serve and the worker both read it |

To turn the due job on, do two steps:

1. Set `memory.worker.enabled: true`. The worker then names the job `due` in
   `ENGRAM_WORKER_JOBS`.
2. Turn the flag `worker.due` on. The flag is off by default. With the
   default `config` provider, set it in `memory.flags`, for example
   `{"worker.due":{"default":"on"}}`. With the `ofrep` provider, turn it on
   in the flag service.

The worker reads the flag at the start of each run. While the flag is off, a run makes no store
call and counts in `engram.worker.job.runs` with the outcome `disabled`. The worker keeps running
and answers its probes. To stop the job at once, turn the flag off. This is the kill switch. With
the `config` provider, a changed `memory.flags` takes effect when the pod restarts. With the
`ofrep` provider, a change on the flag service takes effect at the next run, with no restart.

If you do not run Kubernetes, or you prefer a schedule of your own, use `engram worker --once`.
It runs each enabled job one time, serves no route, and exits. It exits 0 when every run
succeeds and 5 when it cannot reach the store. If the flag of a job is off, it logs one Info
line that names the job and the flag, and runs nothing for that job. For example, a systemd timer
or a crontab line can run it every minute:

```sh
ENGRAM_WORKER_JOBS=due ENGRAM_FLAGS='{"worker.due":{"default":"on"}}' engram worker --once
```

When the worker receives SIGTERM, it starts no new run and stops the run in progress at its next
page. It waits up to 15 seconds for that run, then exits 0. If its health listener stops, the worker stops
its jobs the same way and exits with an error, so that the supervisor starts it again.

### Startup and health probes

The server opens its HTTP port before it contacts Qdrant. It then provisions
its Qdrant collection in two steps:

1. It connects to Qdrant and creates the collection if it is absent. Each
   attempt has 15 seconds. While Qdrant is unavailable, the server retries
   with backoff for up to `memory.qdrant.startupTimeoutSeconds` and logs each
   failed attempt at warn level. When that time runs out, the server exits
   with code 5. Any other error stops the server at once.
2. It applies the quantization setting and builds any missing payload index,
   within `memory.qdrant.schemaTimeoutSeconds`.

Until both steps complete, the server answers every request with HTTP 503
and a `Retry-After` header, except two health routes. The two routes need no
credentials and are on the primary listener only:

| Route | Answer |
| --- | --- |
| `GET /livez` | HTTP 200 while the process runs |
| `GET /readyz` | HTTP 200 after provisioning completes and while the last background Qdrant health check passed, else HTTP 503 |

The server runs the Qdrant health check every 5 seconds, with a 2 second
timeout. A `/readyz` request never sends a request to Qdrant.

The `memory-mcp` container's `startupProbe` and `livenessProbe` are HTTP GET
probes on `/livez`, and its `readinessProbe` is an HTTP GET probe on
`/readyz`. The startup probe covers process start only, because `/livez`
answers during provisioning. If a load balancer or an external monitor checks
engram, point it at `/readyz`, not at the TCP port. The port accepts
connections during provisioning, so a TCP check reports the server ready too
early.

The serve client keeps a 5 second cap on its gRPC reconnect backoff after
startup too, so after a Qdrant outage it reconnects within about 5 seconds.
A timeout value that is not a positive whole number of seconds fails the
render.

### Upgrade

```sh
helm upgrade engram oci://ghcr.io/seanb4t/charts/engram \
  --namespace agent-memory \
  --reuse-values
```

## Docker

For local or non-Kubernetes deployments, use the image from GHCR:

```sh
docker run -d \
  --name engram \
  -p 8080:8080 \
  -e ENGRAM_QDRANT_ADDR=host.docker.internal:6334 \
  -e ENGRAM_OPENAI_BASE_URL=http://host.docker.internal:4000 \
  -e ENGRAM_EMBED_MODEL=ollama/bge-m3 \
  -e ENGRAM_OIDC_ISSUER=https://auth.example.com \
  ghcr.io/seanb4t/engram:latest
```

**No volumes needed** — all state lives in Qdrant. Run a separate Qdrant container (see [Quickstart](/guides/quickstart/)) and point `ENGRAM_QDRANT_ADDR` at it.

The MCP endpoint is served at `http://host:8080/mcp` by default. Set `ENGRAM_MCP_PATH=/` to restore the pre-0.7 behavior where the transport answered at the bare root.

## MCP protocol versions

The MCP path serves two protocol generations from the same tools:

| Generation | Protocol versions | Sessions | GET and DELETE |
|---|---|---|---|
| 2026-07-28 | 2026-07-28 | None. Each request stands alone. | `405`, with `Allow: POST` |
| Legacy | 2025-11-25, 2025-06-18, 2025-03-26, 2024-11-05 | `initialize` returns an `Mcp-Session-Id` | GET opens the event stream, DELETE ends the session |

The server picks the generation of each request from its
`Mcp-Protocol-Version` header. A header of 2026-07-28 or later selects the
2026-07-28 generation. A request with no header, or with an earlier version,
gets the legacy generation. One request with no header is different: a POST
with no `Mcp-Session-Id` whose JSON-RPC `_meta` names a protocol version. That
request goes to the 2026-07-28 generation, which answers that the header is
required. You do not configure this. Both generations use the same bearer
check, the same `401` challenge and the same tool results.

A `server/discover` call returns the versions that the running server serves,
which are the versions in the table above. A client that tries 2026-07-28
first, such as Claude Code or claude.ai, then stays on the 2026-07-28
generation. A client that speaks only 2026-07-28, such as the ChatGPT
connector, can list and call the tools.

The server advertises the `tools` capability without `listChanged`, because
its tool set never changes while it runs. A 2026-07-28 `subscriptions/listen`
call therefore returns at once. The server advertises no `logging`
capability, because it sends no log messages to clients. A legacy
`logging/setLevel` call still succeeds.

Each access-log line for the MCP path carries `mcp_protocol_version` when the
request names a version, and the server span carries `mcp.protocol.version`.
The server cuts a long value in both. The server logs a warning when a client
names a version that the server does not serve. The warning names the version
and the user agent. The server also logs a warning when a request names a
protocol version in its `_meta` but sends no `Mcp-Protocol-Version` header.
It logs each of these warnings once per value in each hour.

Warnings and errors of the MCP library also go to the server log, for example
a call to a method that protocol 2026-07-28 removed. Its info messages do not.

If a connector signs in but shows no tools, read the access log for its
requests. If its user agent sends only one request with
`mcp_protocol_version`, compare that version with the table above. If the
server logs the missing-header warning for the connector, make sure that the
proxy in front of engram passes the `Mcp-Protocol-Version` header.
