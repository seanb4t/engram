// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"time"

	"github.com/seanb4t/engram/internal/config"
	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/flags"
	"github.com/seanb4t/engram/internal/revalidate"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/telemetry"
)

// revalidateRules decide which lookup result gets a revalidation mark
// (design D4 of discovery-source-revalidation).
type revalidateRules struct {
	allow  egress.Allowlist
	limits revalidate.Limits
	// ports replaces port 443 in the target check. Only tests set it.
	ports []int
}

// needsMark reports whether m is a discovery with no open mark and with an
// allowlisted url citation whose check is due at now.
func (r revalidateRules) needsMark(m store.Memory, now time.Time) bool {
	if m.Category != "discovery" || m.RevalidateRequestedAt != nil {
		return false
	}
	for _, c := range m.Citations {
		if c.Kind != "url" {
			continue
		}
		t, err := r.allow.Admit(c.Ref, r.ports)
		if err != nil {
			continue
		}
		var pin *store.URLPin
		for i := range m.URLPins {
			if m.URLPins[i].Ref == t.URL {
				pin = &m.URLPins[i]
				break
			}
		}
		if revalidate.Due(pin, now, r.limits) {
			return true
		}
	}
	return false
}

// buildRevalidateQueue builds the mark queue: an idQueue that writes each id
// with Store.MarkRevalidation, and the rules that pick the ids. Register
// starts the queue after its options, so the metrics of
// WithRevalidateQueueMetrics are in place before a worker runs.
func buildRevalidateQueue(cfg *config.Config, st *store.Store) (*idQueue, revalidateRules, error) {
	eg, err := cfg.EgressSettings()
	if err != nil {
		return nil, revalidateRules{}, err
	}
	maxAge, err := cfg.RevalidateMaxAge()
	if err != nil {
		return nil, revalidateRules{}, err
	}
	limits, err := cfg.RevalidateNoValidatorLimits()
	if err != nil {
		return nil, revalidateRules{}, err
	}
	const workers = 1
	const queueSize = 256
	q := newIDQueue(workers, queueSize, nil, st.MarkRevalidation)
	q.name = "revalidate"
	return q, revalidateRules{allow: eg.Allow, limits: revalidate.Limits{MaxAge: maxAge, NoValidator: limits}}, nil
}

// markForRevalidation enqueues a mark for each lookup result that needs one,
// while the flag worker.revalidate is on. It never waits for the mark.
func (d *deps) markForRevalidation(ctx context.Context, ms ...store.Memory) {
	if d.revalidateQueue == nil || len(ms) == 0 {
		return
	}
	if !d.flags.Bool(ctx, flags.WorkerRevalidate, flags.ServerContext()) {
		return
	}
	now := d.clock()
	for _, m := range ms {
		if d.revalidateRules.needsMark(m, now) {
			d.revalidateQueue.tryEnqueue(m.ID)
		}
	}
}

// WithRevalidateQueueMetrics gives the mark queue its counters,
// engram.revalidate_queue.*. Without it the queue counts nothing.
func WithRevalidateQueueMetrics(m *telemetry.IDQueueMetrics) RegisterOption {
	return func(d *deps) error {
		if d.revalidateQueue != nil {
			d.revalidateQueue.metrics = m
		}
		return nil
	}
}

// drainQueues stops the queues of the server and waits for their work,
// bounded by ctx: the summary queue, the usage queue, then the mark queue.
// Each is a nil-safe no-op when disabled.
func (d *deps) drainQueues(ctx context.Context) {
	d.summaryQueue.Shutdown(ctx)
	d.usageQueue.Shutdown(ctx)
	d.revalidateQueue.Shutdown(ctx)
}
