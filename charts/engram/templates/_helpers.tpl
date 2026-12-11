{{- define "engram.containerEnv" -}}
- { name: ENGRAM_LISTEN_ADDR, value: "{{ .Values.memory.listenAddr }}" }
{{- with .Values.memory.mcpListenAddr }}
- { name: ENGRAM_MCP_LISTEN_ADDR, value: "{{ . }}" }
{{- end }}
- { name: ENGRAM_QDRANT_ADDR, value: "qdrant.{{ .Release.Namespace }}.svc.cluster.local:6334" }
- { name: ENGRAM_QDRANT_COLLECTION, value: "{{ .Values.memory.qdrant.collection }}" }
- { name: ENGRAM_QDRANT_QUANTIZATION, value: "{{ .Values.memory.qdrant.quantization }}" }
- { name: ENGRAM_QDRANT_SCHEMA_TIMEOUT, value: "{{ include "engram.positiveSeconds" (list "memory.qdrant.schemaTimeoutSeconds" .Values.memory.qdrant.schemaTimeoutSeconds) }}s" }
- { name: ENGRAM_QDRANT_STARTUP_TIMEOUT, value: "{{ include "engram.positiveSeconds" (list "memory.qdrant.startupTimeoutSeconds" .Values.memory.qdrant.startupTimeoutSeconds) }}s" }
- { name: ENGRAM_OPENAI_BASE_URL, value: "{{ .Values.memory.openai.baseURL }}" }
- { name: ENGRAM_EMBED_MODEL, value: "{{ .Values.memory.embed.model }}" }
- { name: ENGRAM_EMBED_DIM, value: "{{ .Values.memory.embed.dim }}" }
{{- with .Values.memory.embed.queryInstruction }}
- { name: ENGRAM_EMBED_QUERY_INSTRUCTION, value: {{ . | quote }} }
{{- end }}
{{- with .Values.memory.embed.queryParams }}
- { name: ENGRAM_EMBED_QUERY_PARAMS, value: {{ . | quote }} }
{{- end }}
{{- with .Values.memory.embed.documentParams }}
- { name: ENGRAM_EMBED_DOCUMENT_PARAMS, value: {{ . | quote }} }
{{- end }}
{{- with .Values.memory.embed.documentInstruction }}
- { name: ENGRAM_EMBED_DOCUMENT_INSTRUCTION, value: {{ . | quote }} }
{{- end }}
{{- if .Values.memory.openai.apiKeySecret.name }}
- name: ENGRAM_OPENAI_API_KEY
  valueFrom:
    secretKeyRef:
      name: "{{ .Values.memory.openai.apiKeySecret.name }}"
      key: "{{ .Values.memory.openai.apiKeySecret.key }}"
{{- end }}
{{- /* Auto-summary: both the chat base URL and the chat key fall back to the
       embedder's when their values are empty. Empty model omits the var →
       server disables auto-summary. */}}
{{- with .Values.memory.summarize.model }}
- { name: ENGRAM_SUMMARY_MODEL, value: "{{ . }}" }
{{- end }}
{{- /* Chat lane's own base URL override (D-12). Empty omits the var → the
       summarizer inherits memory.openai.baseURL. */}}
{{- with .Values.memory.summarize.chatBaseURL }}
- { name: ENGRAM_OPENAI_CHAT_BASE_URL, value: "{{ . }}" }
{{- end }}
{{- /* Chat lane's own API key override. Empty name omits the var → the
       summarizer inherits memory.openai.apiKeySecret's key. */}}
{{- if .Values.memory.summarize.chatApiKeySecret.name }}
- name: ENGRAM_OPENAI_CHAT_API_KEY
  valueFrom:
    secretKeyRef:
      name: "{{ .Values.memory.summarize.chatApiKeySecret.name }}"
      key: "{{ .Values.memory.summarize.chatApiKeySecret.key }}"
{{- end }}
{{- with .Values.memory.summarize.maxChars }}
- { name: ENGRAM_SUMMARY_MAX_CHARS, value: "{{ . }}" }
{{- end }}
{{- /* Generation ceiling + per-request timeout. Only meaningful when a
       summarize model is set; harmless otherwise. */}}
{{- with .Values.memory.summarize.maxTokens }}
- { name: ENGRAM_SUMMARY_MAX_TOKENS, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.summarize.timeout }}
- { name: ENGRAM_SUMMARY_TIMEOUT, value: "{{ . }}" }
{{- end }}
{{- /* Typed decisions (Jev). An empty provider omits EVERY ENGRAM_DECISIONS_*
       var, so the server constructs no decider and makes no call (D-01) —
       the default render is byte-identical to before this block existed. */}}
{{- if .Values.memory.decisions.provider }}
- { name: ENGRAM_DECISIONS_PROVIDER, value: "{{ .Values.memory.decisions.provider }}" }
{{- with .Values.memory.decisions.baseURL }}
- { name: ENGRAM_DECISIONS_BASE_URL, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.decisions.path }}
- { name: ENGRAM_DECISIONS_PATH, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.decisions.model }}
- { name: ENGRAM_DECISIONS_MODEL, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.decisions.timeout }}
- { name: ENGRAM_DECISIONS_TIMEOUT, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.decisions.concurrency }}
- { name: ENGRAM_DECISIONS_CONCURRENCY, value: "{{ . }}" }
{{- end }}
{{- if .Values.memory.decisions.apiKeySecret.name }}
- name: ENGRAM_DECISIONS_API_KEY
  valueFrom:
    secretKeyRef:
      name: "{{ .Values.memory.decisions.apiKeySecret.name }}"
      key: "{{ .Values.memory.decisions.apiKeySecret.key }}"
{{- end }}
{{- end }}
{{- /* Fetch through engram (#1106). An empty provider omits every
       ENGRAM_FETCH_* variable, so the fetch stays off. */}}
{{- if .Values.memory.fetch.provider }}
- { name: ENGRAM_FETCH_PROVIDER, value: "{{ .Values.memory.fetch.provider }}" }
{{- with .Values.memory.fetch.maxAnswerChars }}
- { name: ENGRAM_FETCH_MAX_ANSWER_CHARS, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.fetch.reduceInputChars }}
- { name: ENGRAM_FETCH_REDUCE_INPUT_CHARS, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.fetch.reduceTimeout }}
- { name: ENGRAM_FETCH_REDUCE_TIMEOUT, value: "{{ . }}" }
{{- end }}
{{- end }}
{{- /* Shared egress rules (#1106, #1094). Each value renders only when set. */}}
{{- with .Values.memory.egress.allowedHosts }}
- { name: ENGRAM_EGRESS_ALLOWED_HOSTS, value: "{{ join "," . }}" }
{{- end }}
{{- with .Values.memory.egress.timeout }}
- { name: ENGRAM_EGRESS_TIMEOUT, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.egress.maxBytes }}
- { name: ENGRAM_EGRESS_MAX_BYTES, value: "{{ . }}" }
{{- end }}
{{- /* Search reranking (Jev, D-10). An unset or "lexical" ranker omits
       EVERY search variable, so the default render is byte-identical.
       Deliberately NOT nested under memory.decisions.provider — "jev"
       without a provider still renders here, so it fails loudly at server
       startup instead of silently rendering nothing (D-01). */}}
{{- if and .Values.memory.search.ranker (ne .Values.memory.search.ranker "lexical") }}
- { name: ENGRAM_SEARCH_RANKER, value: "{{ .Values.memory.search.ranker }}" }
{{- with .Values.memory.search.rerankTimeout }}
- { name: ENGRAM_SEARCH_RERANK_TIMEOUT, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.search.rerankAudit }}
- { name: ENGRAM_SEARCH_RERANK_AUDIT, value: "{{ . }}" }
{{- end }}
{{- end }}
{{- /* Query understanding (Jev, milestone 2026-09-25.01 Phase 6). These
       three rows are INDEPENDENT of memory.search.ranker — each one renders
       only when its own value is set, so the default render (every value
       empty) is byte-identical to before this block existed. Deliberately
       NOT nested under memory.decisions.provider, matching the ranker block
       above: an explicit "jev" with no provider configured still renders
       here and fails loudly at server startup instead of silently doing
       nothing. */}}
{{- with .Values.memory.search.understanding }}
- { name: ENGRAM_SEARCH_UNDERSTANDING, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.search.understandingTimeout }}
- { name: ENGRAM_SEARCH_UNDERSTANDING_TIMEOUT, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.search.understandingAudit }}
- { name: ENGRAM_SEARCH_UNDERSTANDING_AUDIT, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.flags }}
- { name: ENGRAM_FLAGS, value: {{ toJson . | quote }} }
{{- end }}
{{- with .Values.memory.flagsProvider }}
- { name: ENGRAM_FLAGS_PROVIDER, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.flagsOfrep.url }}
- { name: ENGRAM_FLAGS_OFREP_URL, value: "{{ . }}" }
{{- end }}
{{- if .Values.memory.flagsOfrep.tokenSecret.name }}
- name: ENGRAM_FLAGS_OFREP_TOKEN
  valueFrom:
    secretKeyRef:
      name: "{{ .Values.memory.flagsOfrep.tokenSecret.name }}"
      key: "{{ .Values.memory.flagsOfrep.tokenSecret.key }}"
{{- end }}
{{- /* Empty omits the var → server defaults the MCP transport to /mcp. "/" restores the legacy root catch-all. */}}
{{- with .Values.memory.mcpPath }}
- { name: ENGRAM_MCP_PATH, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.mcpResourceUrl }}
- { name: ENGRAM_MCP_RESOURCE_URL, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.mcpResourceOrigins }}
- { name: ENGRAM_MCP_RESOURCE_ORIGINS, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.oidc.issuer }}
- { name: ENGRAM_OIDC_ISSUER, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.oidc.audience }}
- { name: ENGRAM_OIDC_AUDIENCE, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.oidc.resourceMetadata }}
- { name: ENGRAM_OIDC_RESOURCE_METADATA, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.oidc.ownerClaim }}
- { name: ENGRAM_OWNER_CLAIM, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.oidc.clientID }}
- { name: ENGRAM_OIDC_CLIENT_ID, value: "{{ . }}" }
{{- end }}
{{- if .Values.memory.oidc.clientSecret.name }}
- name: ENGRAM_OIDC_CLIENT_SECRET
  valueFrom:
    secretKeyRef:
      name: "{{ .Values.memory.oidc.clientSecret.name }}"
      key: "{{ .Values.memory.oidc.clientSecret.key }}"
{{- end }}
{{- if .Values.memory.serviceAuth.staticTokensSecret.name }}
# ENGRAM_SERVICE_AUTH_STATIC_TOKENS: comma-separated `owner=token` pairs, one
# owner bucket per token. Secret-backed only — these are credentials, and the
# reference docs say to treat them exactly like ENGRAM_OIDC_CLIENT_SECRET
# above. There is no plain-value alternative here on purpose: a plain-value
# path would put live tokens in values.yaml and in `helm get values`.
- name: ENGRAM_SERVICE_AUTH_STATIC_TOKENS
  valueFrom:
    secretKeyRef:
      name: "{{ .Values.memory.serviceAuth.staticTokensSecret.name }}"
      key: "{{ .Values.memory.serviceAuth.staticTokensSecret.key }}"
{{- end }}
{{- with .Values.memory.serviceAuth.oidc.issuer }}
- { name: ENGRAM_SERVICE_AUTH_OIDC_ISSUER, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.serviceAuth.oidc.audience }}
- { name: ENGRAM_SERVICE_AUTH_OIDC_AUDIENCE, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.serviceAuth.ownerClaims }}
- { name: ENGRAM_SERVICE_AUTH_OWNER_CLAIMS, value: "{{ . }}" }
{{- end }}
{{- if ne (.Values.memory.ui.enabled | toString) "" }}
# Tri-state: "" omits (headless-if-creds), "false" is a hard
# off-switch — both "true" and "false" must reach the binary, so
# gate on non-empty rather than truthiness (toString tolerates a
# YAML bool from --set).
- { name: ENGRAM_UI_ENABLED, value: "{{ .Values.memory.ui.enabled }}" }
{{- end }}
{{- with .Values.memory.ui.issuer }}
# Empty omits → server defaults the UI login issuer to ENGRAM_OIDC_ISSUER.
- { name: ENGRAM_UI_ISSUER, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.ui.redirectURL }}
- { name: ENGRAM_UI_REDIRECT_URL, value: "{{ . }}" }
{{- end }}
{{- if .Values.memory.ui.cookieKeySecret.name }}
- name: ENGRAM_UI_COOKIE_KEY
  valueFrom:
    secretKeyRef:
      name: "{{ .Values.memory.ui.cookieKeySecret.name }}"
      key: "{{ .Values.memory.ui.cookieKeySecret.key }}"
{{- end }}
{{- if ne (.Values.memory.connect.headless | toString) "" }}
# Tri-state like ui.enabled above: "" omits (Connect mounted only if the UI
# is on), "false" is a hard off-switch — both "true" and "false" must reach
# the binary, so gate on non-empty rather than truthiness (toString
# tolerates a YAML bool from --set).
- { name: ENGRAM_CONNECT_HEADLESS, value: "{{ .Values.memory.connect.headless }}" }
{{- end }}
- { name: ENGRAM_LOG_LEVEL, value: "{{ .Values.observability.log.level }}" }
- { name: ENGRAM_LOG_FORMAT, value: "{{ .Values.observability.log.format }}" }
- { name: ENGRAM_LOG_STDOUT, value: "{{ .Values.observability.log.stdout }}" }
{{- with .Values.observability.otlpEndpoint }}
- { name: OTEL_EXPORTER_OTLP_ENDPOINT, value: "{{ . }}" }
{{- end }}
{{- if and .Values.observability.otlpEndpoint .Values.observability.otlpHeadersSecret.name }}
- name: OTEL_EXPORTER_OTLP_HEADERS
  valueFrom:
    secretKeyRef:
      name: "{{ .Values.observability.otlpHeadersSecret.name }}"
      key: "{{ .Values.observability.otlpHeadersSecret.key }}"
{{- else if and .Values.observability.otlpEndpoint .Values.observability.otlpHeaders }}
- { name: OTEL_EXPORTER_OTLP_HEADERS, value: "{{ .Values.observability.otlpHeaders }}" }
{{- end }}
{{- if and .Values.observability.otlpEndpoint .Values.observability.otlpInsecure }}
- { name: OTEL_EXPORTER_OTLP_INSECURE, value: "true" }
{{- end }}
{{- if and .Values.observability.otlpEndpoint .Values.observability.traces.sampler }}
- { name: OTEL_TRACES_SAMPLER, value: "{{ .Values.observability.traces.sampler }}" }
{{- end }}
{{- if and .Values.observability.otlpEndpoint .Values.observability.traces.samplerArg }}
- { name: OTEL_TRACES_SAMPLER_ARG, value: "{{ .Values.observability.traces.samplerArg }}" }
{{- end }}
{{- if and .Values.observability.otlpEndpoint .Values.observability.metrics.exportInterval }}
- { name: OTEL_METRIC_EXPORT_INTERVAL, value: "{{ .Values.observability.metrics.exportInterval }}" }
{{- end }}
{{- with .Values.memory.dueExpiryLead }}
- { name: ENGRAM_DUE_EXPIRY_LEAD, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.revalidate.maxAge }}
- { name: ENGRAM_REVALIDATE_MAX_AGE, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.revalidate.noValidatorLimits }}
- { name: ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.discoveryNegativeMaxTTL }}
- { name: ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL, value: "{{ . }}" }
{{- end }}
{{- with .Values.memory.discoveryNoteMaxContentBytes }}
- { name: ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES, value: "{{ . }}" }
{{- end }}
# Pod identity via the Downward API, folded into OTEL_RESOURCE_ATTRIBUTES.
# WithFromEnv() in the binary consumes these; same image works on a
# laptop, in Docker, and in k8s (orchestrator supplies its own identity).
- name: POD_NAME
  valueFrom: { fieldRef: { fieldPath: metadata.name } }
- name: POD_NAMESPACE
  valueFrom: { fieldRef: { fieldPath: metadata.namespace } }
- name: NODE_NAME
  valueFrom: { fieldRef: { fieldPath: spec.nodeName } }
- name: POD_UID
  valueFrom: { fieldRef: { fieldPath: metadata.uid } }
- name: OTEL_RESOURCE_ATTRIBUTES
  value: "k8s.pod.name=$(POD_NAME),k8s.namespace.name=$(POD_NAMESPACE),k8s.node.name=$(NODE_NAME),k8s.pod.uid=$(POD_UID){{ with .Values.observability.resourceAttributes }},{{ . }}{{ end }}"
{{- if .Values.memory.openai.caBundle.configMapName }}
# Go's crypto/x509 loads SSL_CERT_FILE instead of system roots —
# the mounted bundle must cover every TLS peer of this process.
- { name: SSL_CERT_FILE, value: "/etc/ssl/ca-bundle/{{ .Values.memory.openai.caBundle.key }}" }
{{- end }}
{{- end -}}

{{- /* The port number of memory.mcpListenAddr: the text after its last colon.
It fails on a value with no port, on a loopback host, which the Service port
cannot reach, and on the port of the http container port or of
memory.listenAddr. */}}
{{- define "engram.mcpListenPort" -}}
{{- $addr := .Values.memory.mcpListenAddr | toString -}}
{{- $parts := splitList ":" $addr -}}
{{- $port := last $parts -}}
{{- if or (lt (len $parts) 2) (not (regexMatch "^[0-9]+$" $port)) -}}
{{- fail (printf "memory.mcpListenAddr %q must end in :<port>, e.g. \":8081\"" $addr) -}}
{{- end -}}
{{- $host := trimSuffix (printf ":%s" $port) $addr -}}
{{- if regexMatch "(?i)^(localhost|127\\.[0-9.]+|\\[::1\\]|\\[::ffff:127\\.[0-9.]+\\])$" $host -}}
{{- fail (printf "memory.mcpListenAddr %q listens on loopback only, which the mcp Service port cannot reach; use \":%s\"" $addr $port) -}}
{{- end -}}
{{- $httpPort := last (splitList ":" (.Values.memory.listenAddr | toString)) -}}
{{- if or (eq $port "8080") (eq $port $httpPort) -}}
{{- fail (printf "memory.mcpListenAddr %q uses the port of the http listener; choose another port, e.g. \":8081\"" $addr) -}}
{{- end -}}
{{- $port -}}
{{- end -}}

{{/*
engram.positiveSeconds renders a value given in whole seconds, as an integer.
It takes (list "<value path>" <value>) and fails the render, naming the path,
unless the value is a number, a whole number, positive, and at most
9223372036 (the largest whole-second Go duration).
*/}}
{{- define "engram.positiveSeconds" -}}
{{- $path := index . 0 -}}
{{- $v := index . 1 -}}
{{- if not (or (kindIs "int" $v) (kindIs "int64" $v) (kindIs "float64" $v)) -}}
{{- fail (printf "%s must be a positive whole number of seconds, got %v" $path $v) -}}
{{- end -}}
{{- if ne (float64 $v) (float64 (int64 $v)) -}}
{{- fail (printf "%s must be a whole number of seconds, got %v" $path $v) -}}
{{- end -}}
{{- if or (le (float64 $v) (float64 0)) (gt (float64 $v) (float64 9223372036)) -}}
{{- fail (printf "%s must be between 1 and 9223372036 seconds, got %v" $path $v) -}}
{{- end -}}
{{- int64 $v -}}
{{- end -}}
