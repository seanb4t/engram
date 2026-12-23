// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package telemetry

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// ToolMetrics holds the engram-specific instruments. Built from the global
// meter; records are no-ops when telemetry is disabled.
type ToolMetrics struct {
	calls                    metric.Int64Counter
	duration                 metric.Float64Histogram
	authFailures             metric.Int64Counter
	resourceMetadataRefusals metric.Int64Counter
}

// NewToolMetrics constructs the instruments. Instrument creation errors (only
// possible on invalid names, which are constant here) are ignored: a nil
// instrument from the no-op provider still records safely.
func NewToolMetrics(m metric.Meter) *ToolMetrics {
	calls, _ := m.Int64Counter("engram.tool.calls")
	dur, _ := m.Float64Histogram("engram.tool.duration",
		metric.WithUnit("ms"), metric.WithDescription("tool handler latency"))
	auth, _ := m.Int64Counter("engram.auth.failures")
	refused, _ := m.Int64Counter("engram.resource_metadata.refused",
		metric.WithUnit("{request}"),
		metric.WithDescription("protected-resource metadata requests refused because the origin is not allowed"))
	return &ToolMetrics{calls: calls, duration: dur, authFailures: auth, resourceMetadataRefusals: refused}
}

// Record logs one tool call's count and latency.
func (t *ToolMetrics) Record(ctx context.Context, tool, outcome string, ms float64) {
	attrs := metric.WithAttributes(attribute.String("tool", tool), attribute.String("outcome", outcome))
	t.calls.Add(ctx, 1, attrs)
	t.duration.Record(ctx, ms, attrs)
}

// RecordAuthFailure counts a rejected request by reason.
func (t *ToolMetrics) RecordAuthFailure(ctx context.Context, reason string) {
	t.authFailures.Add(ctx, 1, metric.WithAttributes(attribute.String("reason", reason)))
}

// RecordResourceMetadataRefused counts one protected-resource metadata
// request refused for its origin.
func (t *ToolMetrics) RecordResourceMetadataRefused(ctx context.Context) {
	t.resourceMetadataRefusals.Add(ctx, 1)
}

// layerMetrics holds the per-operation latency instruments for the store,
// embed, and auth seams. It is package state so the Record* helpers below can
// be called from internal/store|embed|auth WITHOUT those packages importing the
// meter or threading an instrument handle through every call. The dependency is
// one-way: those packages import telemetry; telemetry imports none of them.
type layerMetrics struct {
	storeDur metric.Float64Histogram
	embedDur metric.Float64Histogram
	authDur  metric.Float64Histogram
	fetches  metric.Int64Counter

	fetchPageChars   metric.Int64Counter
	fetchAnswerChars metric.Int64Counter
}

// layer is nil until InitLayerMetrics runs (telemetry disabled => helpers no-op).
var layer *layerMetrics

// InitLayerMetrics builds the store/embed/auth latency histograms from m and
// installs them as package state. Called once from serve.go after the meter
// provider is registered. Instrument-creation errors are ignored: a nil
// instrument from the no-op provider still records safely.
func InitLayerMetrics(m metric.Meter) {
	storeDur, _ := m.Float64Histogram("engram.store.duration",
		metric.WithUnit("ms"), metric.WithDescription("store operation latency"))
	embedDur, _ := m.Float64Histogram("engram.embed.duration",
		metric.WithUnit("ms"), metric.WithDescription("embedder call latency"))
	authDur, _ := m.Float64Histogram("engram.auth.verify.duration",
		metric.WithUnit("ms"), metric.WithDescription("token verification latency"))
	fetches, _ := m.Int64Counter("engram.fetch.calls",
		metric.WithUnit("{call}"), metric.WithDescription("fetch_source calls by outcome"))
	fetchPageChars, _ := m.Int64Counter("engram.fetch.page.chars",
		metric.WithUnit("{character}"), metric.WithDescription("characters of main text read by answered fetch_source calls"))
	fetchAnswerChars, _ := m.Int64Counter("engram.fetch.answer.chars",
		metric.WithUnit("{character}"), metric.WithDescription("characters of the answers that fetch_source returned"))
	layer = &layerMetrics{
		storeDur: storeDur, embedDur: embedDur, authDur: authDur, fetches: fetches,
		fetchPageChars: fetchPageChars, fetchAnswerChars: fetchAnswerChars,
	}
}

func outcomeOf(err error) string {
	if err != nil {
		return "error"
	}
	return "ok"
}

func msSince(start time.Time) float64 {
	return float64(time.Since(start).Microseconds()) / 1000.0
}

// RecordStoreOp records one store method's latency keyed by operation+outcome.
func RecordStoreOp(ctx context.Context, op string, start time.Time, err error) {
	if layer == nil {
		return
	}
	layer.storeDur.Record(ctx, msSince(start), metric.WithAttributes(
		attribute.String("operation", op), attribute.String("outcome", outcomeOf(err))))
}

// RecordEmbed records one embedder call's latency keyed by outcome.
func RecordEmbed(ctx context.Context, start time.Time, err error) {
	if layer == nil {
		return
	}
	layer.embedDur.Record(ctx, msSince(start),
		metric.WithAttributes(attribute.String("outcome", outcomeOf(err))))
}

// RecordFetch counts one fetch_source call by outcome. The outcome is a
// failure class, ok, or disabled for an off switch.
func RecordFetch(ctx context.Context, outcome string) {
	if layer == nil {
		return
	}
	layer.fetches.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", outcome)))
}

// RecordFetchChars counts the main text of the page and the answer of one
// answered fetch. The counters carry no host, because a host shows what a user
// reads.
func RecordFetchChars(ctx context.Context, page, answer int) {
	if layer == nil {
		return
	}
	layer.fetchPageChars.Add(ctx, int64(page))
	layer.fetchAnswerChars.Add(ctx, int64(answer))
}

// RecordAuthVerify records one token verification's latency keyed by outcome.
func RecordAuthVerify(ctx context.Context, start time.Time, err error) {
	if layer == nil {
		return
	}
	layer.authDur.Record(ctx, msSince(start),
		metric.WithAttributes(attribute.String("outcome", outcomeOf(err))))
}

// SummaryQueueMetrics holds the STATIC instruments for the async-on-write
// summary worker: per-outcome counters plus a fill-latency histogram. Built
// once from the global meter in serve.go, mirroring NewToolMetrics.
//
// This type deliberately does NOT own the queue-depth observable gauge — see
// RegisterSummaryQueueDepth below for why that instrument is registered
// separately, later, from buildDepsFromEnv (Wave 3).
type SummaryQueueMetrics struct {
	enqueued metric.Int64Counter
	dropped  metric.Int64Counter
	failed   metric.Int64Counter
	retried  metric.Int64Counter
	fillDur  metric.Float64Histogram
}

// NewSummaryQueueMetrics constructs the static enqueue/drop/fail/retry
// counters and the fill-latency histogram from m. It takes ONLY the meter —
// no depth callback — because at the point this is called (serve.go startup,
// before the queue exists) there is no live queue to sample. Instrument
// creation errors are ignored: a nil instrument from the no-op provider still
// records safely (same idiom as NewToolMetrics).
func NewSummaryQueueMetrics(m metric.Meter) *SummaryQueueMetrics {
	enqueued, _ := m.Int64Counter("engram.summary_queue.enqueued")
	dropped, _ := m.Int64Counter("engram.summary_queue.dropped")
	failed, _ := m.Int64Counter("engram.summary_queue.failed")
	retried, _ := m.Int64Counter("engram.summary_queue.retried")
	fillDur, _ := m.Float64Histogram("engram.summary_queue.fill.duration",
		metric.WithUnit("s"), metric.WithDescription("async summary fill latency"))
	return &SummaryQueueMetrics{enqueued: enqueued, dropped: dropped, failed: failed, retried: retried, fillDur: fillDur}
}

// Enqueued counts one record successfully enqueued for async summary fill.
func (s *SummaryQueueMetrics) Enqueued(ctx context.Context) {
	s.enqueued.Add(ctx, 1)
}

// Dropped counts one record that could not be enqueued (queue full).
func (s *SummaryQueueMetrics) Dropped(ctx context.Context) {
	s.dropped.Add(ctx, 1)
}

// Failed counts one fill that exhausted its retry budget without success.
func (s *SummaryQueueMetrics) Failed(ctx context.Context) {
	s.failed.Add(ctx, 1)
}

// Retried counts one fill attempt that failed and was retried.
func (s *SummaryQueueMetrics) Retried(ctx context.Context) {
	s.retried.Add(ctx, 1)
}

// RecordFill records one fill attempt's latency in seconds.
func (s *SummaryQueueMetrics) RecordFill(ctx context.Context, seconds float64) {
	s.fillDur.Record(ctx, seconds)
}

// RegisterSummaryQueueDepth registers the async summary queue's depth as an
// Int64ObservableGauge, sampled via depth on each collection pass.
//
// This is a STANDALONE helper, deliberately separate from
// NewSummaryQueueMetrics: it must be called AFTER the summary queue is
// constructed (from buildDepsFromEnv in Wave 3), because only there does the
// depth() closure have a live queue (e.g. len(ch)) to read. Calling it from
// serve.go — where NewSummaryQueueMetrics runs — would have nothing to close
// over, since the queue does not exist yet at that point in startup. Both
// symbols' doc comments describe this split so 11-01 (static instruments)
// and 11-03 (depth gauge wiring) stay compile-consistent.
func RegisterSummaryQueueDepth(m metric.Meter, depth func() int64) {
	_, _ = m.Int64ObservableGauge("engram.summary_queue.depth",
		metric.WithUnit("{item}"),
		metric.WithDescription("async summary queue depth"),
		metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
			o.Observe(depth())
			return nil
		}),
	)
}

// IDQueueMetrics holds the STATIC instruments of one id queue of the server:
// per-outcome counters only. The usage queue (D-10) counts as
// engram.usage_queue.* and the revalidation mark queue as
// engram.revalidate_queue.*. Built once from the global meter in serve.go,
// mirroring NewSummaryQueueMetrics. Deliberately has NO retried counter: a
// queue makes a single attempt, so a failed write is simply lost.
type IDQueueMetrics struct {
	enqueued metric.Int64Counter
	dropped  metric.Int64Counter
	failed   metric.Int64Counter
}

// NewIDQueueMetrics constructs the static enqueue/drop/fail counters from m,
// named prefix.enqueued, prefix.dropped and prefix.failed. Instrument
// creation errors are ignored: a nil instrument from the no-op provider
// still records safely (same idiom as NewSummaryQueueMetrics).
func NewIDQueueMetrics(m metric.Meter, prefix string) *IDQueueMetrics {
	enqueued, _ := m.Int64Counter(prefix + ".enqueued")
	dropped, _ := m.Int64Counter(prefix + ".dropped")
	failed, _ := m.Int64Counter(prefix + ".failed")
	return &IDQueueMetrics{enqueued: enqueued, dropped: dropped, failed: failed}
}

// Enqueued counts one record id successfully enqueued.
func (u *IDQueueMetrics) Enqueued(ctx context.Context) {
	u.enqueued.Add(ctx, 1)
}

// Dropped counts one record that could not be enqueued (queue full or closed).
func (u *IDQueueMetrics) Dropped(ctx context.Context) {
	u.dropped.Add(ctx, 1)
}

// Failed counts one write attempt that errored. There is no retry (D-10):
// the attempt is simply lost.
func (u *IDQueueMetrics) Failed(ctx context.Context) {
	u.failed.Add(ctx, 1)
}

// WorkerMetrics holds the instruments of engram worker: one run counter by
// job and outcome (ok, error or disabled), one run-duration histogram by
// job, the due job's noticed counter by kind, and the revalidation job's
// check counter by outcome and failure class. Built once from the global
// meter, mirroring NewSummaryQueueMetrics.
type WorkerMetrics struct {
	runs     metric.Int64Counter
	duration metric.Float64Histogram
	noticed  metric.Int64Counter
	checks   metric.Int64Counter
}

// NewWorkerMetrics constructs the worker instruments from m. Instrument
// creation errors are ignored: a nil instrument from the no-op provider
// still records safely.
func NewWorkerMetrics(m metric.Meter) *WorkerMetrics {
	runs, _ := m.Int64Counter("engram.worker.job.runs")
	duration, _ := m.Float64Histogram("engram.worker.job.duration",
		metric.WithUnit("s"), metric.WithDescription("worker job run duration"))
	noticed, _ := m.Int64Counter("engram.due.noticed")
	checks, _ := m.Int64Counter("engram.revalidate.checks",
		metric.WithDescription("revalidation checks of url citations by outcome and failure class"))
	return &WorkerMetrics{runs: runs, duration: duration, noticed: noticed, checks: checks}
}

// Run counts one run of job with its outcome and, unless the run was
// disabled, records its duration.
func (w *WorkerMetrics) Run(ctx context.Context, job, outcome string, seconds float64) {
	if w == nil {
		return
	}
	w.runs.Add(ctx, 1, metric.WithAttributes(attribute.String("job", job), attribute.String("outcome", outcome)))
	if outcome != "disabled" {
		w.duration.Record(ctx, seconds, metric.WithAttributes(attribute.String("job", job)))
	}
}

// Noticed counts one stamp write that the due job sent for a record in
// kind. A write that the match clause stopped, because the record changed
// after the scan, counts too.
func (w *WorkerMetrics) Noticed(ctx context.Context, kind string) {
	if w == nil {
		return
	}
	w.noticed.Add(ctx, 1, metric.WithAttributes(attribute.String("kind", kind)))
}

// Checked counts one check of a url citation by the revalidation job, with
// its outcome and, for a failed check, its failure class (empty otherwise).
func (w *WorkerMetrics) Checked(ctx context.Context, outcome, class string) {
	if w == nil {
		return
	}
	w.checks.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", outcome), attribute.String("class", class)))
}
