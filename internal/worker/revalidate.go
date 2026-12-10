// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package worker

import (
	"context"
	"time"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/fetch"
	"github.com/seanb4t/engram/internal/revalidate"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/telemetry"
)

// RevalidateUserAgent is the User-Agent of each request of the
// revalidation job.
const RevalidateUserAgent = "engram-revalidate"

// RevalidateSettings are the parsed settings of the revalidation job.
type RevalidateSettings struct {
	Allow  egress.Allowlist
	Limits revalidate.Limits
	// Batch is the most marked notes that one run checks.
	Batch int
	// Ports replaces port 443 in the target check. Only tests set it.
	Ports []int
}

// RevalidateJob returns the run of the revalidation job (design D5 of
// discovery-source-revalidation). Each run reads up to Batch marked notes,
// oldest mark first. For each note it admits each url citation, checks each
// canonical URL once with revalidate.Check, and writes the pins, the check
// time, a new stale mark and the end of the mark in one write. The write
// lands only while the note still carries the mark and the baseline that the
// run read, so an owner content write after the read wins. The job holds no outcome rule of
// its own, and writes only the keys of revalidateJobKey.
func RevalidateJob(st RevalidateStore, p fetch.Provider, s RevalidateSettings, now func() time.Time, m *telemetry.WorkerMetrics) func(context.Context) error {
	w := revalidateJobStore(st)
	return func(ctx context.Context) error {
		notes, err := st.ListMarked(ctx, s.Batch)
		if err != nil {
			return err
		}
		for _, note := range notes {
			if err := ctx.Err(); err != nil {
				return err
			}
			if note.RevalidateRequestedAt == nil {
				continue
			}
			fields := checkNote(ctx, p, s, note, now().UTC(), m)
			if err := w.SetServerFields(ctx, note.ID, store.RevalidateReadMatch(*note.RevalidateRequestedAt, note.SourceBaselineAt), fields); err != nil {
				return err
			}
		}
		return nil
	}
}

// checkNote checks the url citations of m and returns the fields of the job
// write.
func checkNote(ctx context.Context, p fetch.Provider, s RevalidateSettings, m store.Memory, at time.Time, metrics *telemetry.WorkerMetrics) map[string]any {
	baseline := m.CreatedAt
	if m.SourceBaselineAt != nil {
		baseline = *m.SourceBaselineAt
	}
	pins := map[string]store.URLPin{}
	var order []string
	for _, pin := range m.URLPins {
		if _, ok := pins[pin.Ref]; !ok {
			order = append(order, pin.Ref)
		}
		pins[pin.Ref] = pin
	}
	var results []revalidate.Result
	checked := map[string]bool{}
	for _, c := range m.Citations {
		if c.Kind != "url" {
			continue
		}
		t, err := s.Allow.Admit(c.Ref, s.Ports)
		if err != nil || checked[t.URL] {
			continue
		}
		checked[t.URL] = true
		var old *store.URLPin
		if pin, ok := pins[t.URL]; ok {
			old = &pin
		}
		r := revalidate.Check(ctx, p, revalidate.Input{Target: t, Pin: old, Now: at, Limits: s.Limits, Baseline: baseline})
		results = append(results, r)
		metrics.Checked(ctx, string(r.Outcome), string(r.Failure))
		if r.Pin != nil {
			if _, ok := pins[t.URL]; !ok {
				order = append(order, t.URL)
			}
			pins[t.URL] = *r.Pin
		}
	}
	list := make([]store.URLPin, 0, len(order))
	for _, ref := range order {
		list = append(list, pins[ref])
	}
	fields := map[string]any{
		store.URLPinsKey:               store.URLPinsPayload(list),
		store.RevalidatedAtKey:         at.Unix(),
		store.RevalidateRequestedAtKey: nil,
	}
	// A note that is stale stays as it is: only an owner write clears or
	// replaces a stale mark (design D2).
	if reason := revalidate.Merge(results); reason != "" && m.StaleAt == nil {
		fields[store.StaleAtKey] = at.Format(time.RFC3339)
		fields[store.StaleReasonKey] = reason
	}
	return fields
}
