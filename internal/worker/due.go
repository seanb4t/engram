// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package worker

import (
	"context"
	"time"

	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/telemetry"
)

// DueJob returns the run function of the due job (design D6). One run reads,
// across all owners, the records that are due at now and not noticed in
// their current kind, and stamps each with the kind and now. The stamp
// lands only while the record still matches, so a stamp that races a
// snooze, a done or an archive writes nothing. A run stops when ctx ends or
// when budget passes, and the next run picks up the rest.
func DueJob(st DueStore, lead, budget time.Duration, now func() time.Time, m *telemetry.WorkerMetrics) func(context.Context) error {
	w := dueJobStore(st)
	return func(ctx context.Context) error {
		at := now()
		rctx, cancel := context.WithTimeout(ctx, budget)
		defer cancel()
		err := st.ScanDueUnnoticed(rctx, at, lead, func(c store.DueCandidate) error {
			if err := rctx.Err(); err != nil {
				return err
			}
			fields := map[string]any{store.DueNoticedKindKey: string(c.Kind), store.DueNoticedAtKey: at.Unix()}
			if err := w.SetServerFields(rctx, c.ID, store.DueUnnoticedMatch(c.Kind, at, lead), fields); err != nil {
				return err
			}
			m.Noticed(rctx, string(c.Kind))
			return nil
		})
		if err != nil && rctx.Err() != nil && ctx.Err() == nil {
			// The run used its budget. A store error that the deadline
			// caused does not always wrap it, so the run context decides.
			// The rest waits for the next run.
			return nil
		}
		return err
	}
}
