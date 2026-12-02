// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// Package worker runs the background jobs of engram worker (design D1, D2).
// Each job runs on its interval under gocron, never overlaps itself, and
// runs only while its feature flag resolves to on. A job reaches the store
// only through a JobStore, which bounds what it can write.
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jonboulle/clockwork"

	"github.com/seanb4t/engram/internal/flags"
	"github.com/seanb4t/engram/internal/telemetry"
)

// DefaultStopTimeout is how long Shutdown waits for a run in progress.
const DefaultStopTimeout = 15 * time.Second

// The outcomes of engram.worker.job.runs.
const (
	OutcomeOK       = "ok"
	OutcomeError    = "error"
	OutcomeDisabled = "disabled"
)

// Job is one background job.
type Job struct {
	Name     string
	Interval time.Duration
	// Flag is the rollout and kill switch of the job, read at the start of
	// each run.
	Flag flags.BoolFlag
	Run  func(context.Context) error
}

// FlagReader is the part of *flags.Client that the worker reads. A nil
// *flags.Client resolves every flag to its declared default.
type FlagReader interface {
	Bool(ctx context.Context, f flags.BoolFlag, ec flags.Context) bool
}

// Options configures a Worker and RunOnce. Each zero field has a default,
// except Metrics: a nil Metrics records nothing.
type Options struct {
	Clock       clockwork.Clock
	StopTimeout time.Duration
	Flags       FlagReader
	Metrics     *telemetry.WorkerMetrics
	Logger      *slog.Logger
}

func (o Options) withDefaults() Options {
	if o.Clock == nil {
		o.Clock = clockwork.NewRealClock()
	}
	if o.StopTimeout == 0 {
		o.StopTimeout = DefaultStopTimeout
	}
	if o.Flags == nil {
		o.Flags = (*flags.Client)(nil)
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return o
}

// Worker schedules jobs on their intervals.
type Worker struct {
	s    gocron.Scheduler
	opts Options

	mu      sync.Mutex
	running map[string]int
}

// New builds a Worker for jobs. Start runs them.
func New(jobs []Job, opts Options) (*Worker, error) {
	opts = opts.withDefaults()
	s, err := gocron.NewScheduler(gocron.WithClock(opts.Clock), gocron.WithStopTimeout(opts.StopTimeout))
	if err != nil {
		return nil, fmt.Errorf("worker scheduler: %w", err)
	}
	w := &Worker{s: s, opts: opts, running: map[string]int{}}
	for _, j := range jobs {
		_, err := s.NewJob(
			gocron.DurationJob(j.Interval),
			// gocron injects a context that it cancels at Shutdown.
			gocron.NewTask(func(ctx context.Context) {
				w.track(j.Name, 1)
				defer w.track(j.Name, -1)
				_, _ = run(ctx, j, opts)
			}),
			gocron.WithName(j.Name),
			gocron.WithSingletonMode(gocron.LimitModeReschedule),
			gocron.WithStartAt(gocron.WithStartImmediately()),
		)
		if err != nil {
			_ = s.Shutdown()
			return nil, fmt.Errorf("worker job %s: %w", j.Name, err)
		}
	}
	return w, nil
}

func (w *Worker) track(name string, delta int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.running[name] += delta
}

// Start starts the schedule. Each job runs at once, then on its interval.
func (w *Worker) Start() { w.s.Start() }

// Shutdown starts no new run and cancels the context of each run in
// progress. It waits up to the stop timeout. If a run is still in progress
// after the wait, it logs the job and the timeout and returns nil, so the
// process can still exit 0.
func (w *Worker) Shutdown() error {
	err := w.s.Shutdown()
	if errors.Is(err, gocron.ErrStopJobsTimedOut) || errors.Is(err, gocron.ErrStopExecutorTimedOut) ||
		errors.Is(err, gocron.ErrStopSchedulerTimedOut) {
		w.mu.Lock()
		defer w.mu.Unlock()
		for name, n := range w.running {
			if n > 0 {
				w.opts.Logger.Warn("worker job did not stop within the wait", "job", name, "timeout", w.opts.StopTimeout)
			}
		}
		return nil
	}
	return err
}

// RunOnce runs each job one time, in order, with no schedule. It returns
// the errors of the failed runs, joined.
func RunOnce(ctx context.Context, jobs []Job, opts Options) error {
	opts = opts.withDefaults()
	var errs []error
	for _, j := range jobs {
		ran, err := run(ctx, j, opts)
		if err != nil {
			errs = append(errs, fmt.Errorf("worker job %s: %w", j.Name, err))
		}
		if !ran {
			opts.Logger.Info("worker job did not run: its flag is off", "job", j.Name, "flag", j.Flag.Key)
		}
	}
	return errors.Join(errs...)
}

// run is one run of j. While the flag of j resolves to off, it makes no
// store call and counts the run as disabled. A failed run is logged and
// counted, and the schedule runs the job again on the next tick. ran is
// false only when the flag kept the job from running.
func run(ctx context.Context, j Job, opts Options) (ran bool, err error) {
	if !opts.Flags.Bool(ctx, j.Flag, flags.ServerContext()) {
		opts.Metrics.Run(ctx, j.Name, OutcomeDisabled, 0)
		opts.Logger.Debug("worker job is off by its flag", "job", j.Name, "flag", j.Flag.Key)
		return false, nil
	}
	start := opts.Clock.Now()
	err = j.Run(ctx)
	seconds := opts.Clock.Since(start).Seconds()
	if err != nil {
		opts.Metrics.Run(ctx, j.Name, OutcomeError, seconds)
		opts.Logger.Error("worker job run failed", "job", j.Name, "err", err)
		return true, err
	}
	opts.Metrics.Run(ctx, j.Name, OutcomeOK, seconds)
	return true, nil
}
