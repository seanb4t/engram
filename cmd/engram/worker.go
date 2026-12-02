// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jonboulle/clockwork"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel"

	"github.com/seanb4t/engram/internal/config"
	"github.com/seanb4t/engram/internal/flags"
	"github.com/seanb4t/engram/internal/server"
	"github.com/seanb4t/engram/internal/telemetry"
	"github.com/seanb4t/engram/internal/worker"
)

var workerOnce bool

// workerCmd is the worker role of the binary (design D1). It runs the jobs
// that ENGRAM_WORKER_JOBS names, each while its feature flag is on, and
// serves only the health routes. engram serve runs no job.
var workerCmd = &cobra.Command{
	Use:   "worker",
	Short: "Run the background jobs that ENGRAM_WORKER_JOBS names",
	Args:  noPositionalArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		return runWorker(cmd)
	},
}

func init() {
	workerCmd.Flags().BoolVar(&workerOnce, "once", false, "run each enabled job one time, serve no route, and exit")
	rootCmd.AddCommand(workerCmd)
}

// workerBackend is the store that engram worker opens: the job store
// surface plus the health check of the readiness route.
type workerBackend interface {
	worker.DueStore
	HealthCheck(ctx context.Context) error
}

// The seams of engram worker that the command tests replace.
var (
	workerNewStore = func() (workerBackend, error) { return server.StoreFromEnv() }
	workerClock    = clockwork.NewRealClock()
	workerStopWait = worker.DefaultStopTimeout
	workerSignals  = func(ctx context.Context) (context.Context, context.CancelFunc) {
		return signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	}
	// workerLogger, when set, receives the worker log in place of the
	// telemetry logger.
	workerLogger *slog.Logger
	// workerListening, when set, gets the health listener once it is bound.
	workerListening func(net.Listener)
	// workerHealthChecked, when set, runs after each stored health check.
	workerHealthChecked func()
)

func runWorker(cmd *cobra.Command) error {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return usageErrorf("load config: %w", err)
	}
	// Bucket 1: every setting is checked before the first store call.
	if err := cfg.Validate(); err != nil {
		return usageErrorf("invalid configuration: %w", err)
	}
	if err := cfg.ValidateWorker(); err != nil {
		return usageErrorf("%w", err)
	}
	names, _ := cfg.WorkerJobs()
	interval, _ := cfg.DueInterval()
	lead, _ := cfg.DueExpiryLead()
	if err := cfg.Flags.Validate(); err != nil {
		return usageErrorf("%w", err)
	}

	logger, shutdownTelemetry, err := telemetry.Setup(context.Background(), telemetry.ConfigFromEnv("engram", resolvedVersion()))
	if err != nil {
		return usageErrorf("telemetry setup: %w", err)
	}
	slog.SetDefault(logger)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = shutdownTelemetry(ctx)
	}()
	if workerLogger != nil {
		logger = workerLogger
	}
	meter := otel.Meter("github.com/seanb4t/engram")
	telemetry.InitLayerMetrics(meter)

	flagClient, err := flags.New(context.Background(), flags.Declared, flags.Options{
		Rules:      cfg.Flags.Rules,
		Provider:   cfg.Flags.Provider,
		OFREPURL:   cfg.Flags.OFREPURL,
		OFREPToken: cfg.Flags.OFREPToken,
	})
	if err != nil {
		return usageErrorf("%w", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := flagClient.Shutdown(ctx); err != nil {
			logger.Warn("feature flag provider shutdown failed", "err", err)
		}
	}()

	st, err := workerNewStore()
	if err != nil {
		return classifyOperatorErrConstruction(err)
	}
	opts := worker.Options{
		Clock:       workerClock,
		StopTimeout: workerStopWait,
		Flags:       flagClient,
		Metrics:     telemetry.NewWorkerMetrics(meter),
		Logger:      logger,
	}
	jobs := workerJobs(names, st, interval, lead, opts)

	if workerOnce {
		if err := worker.RunOnce(cmd.Context(), jobs, opts); err != nil {
			return classifyOperatorErr(err)
		}
		return nil
	}

	ctx, stop := workerSignals(cmd.Context())
	defer stop()
	ln, err := net.Listen("tcp", cfg.Worker.ListenAddr)
	if err != nil {
		return usageErrorf("ENGRAM_WORKER_LISTEN_ADDR %q: %w", cfg.Worker.ListenAddr, err)
	}
	health := &healthLoop{ping: st.HealthCheck, timeout: healthPingTimeout, checked: workerHealthChecked}
	ticker := time.NewTicker(healthInterval)
	defer ticker.Stop()
	go health.run(ctx, ticker.C)
	srv := &http.Server{Handler: workerHealthHandler(health), ReadHeaderTimeout: 5 * time.Second}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	if workerListening != nil {
		workerListening(ln)
	}

	w, err := worker.New(jobs, opts)
	if err != nil {
		_ = srv.Close()
		return err
	}
	w.Start()
	logger.Info("engram worker started", "jobs", names, "listen_addr", ln.Addr().String())

	// A stopped health listener ends the worker with an error, so that the
	// supervisor restarts it instead of probing a port that no longer
	// answers.
	var stopErr error
	select {
	case <-ctx.Done():
	case err := <-served:
		logger.Error("worker health listener stopped", "err", err)
		stopErr = fmt.Errorf("worker health listener stopped: %w", err)
	}
	logger.Info("engram worker stopping")
	if err := w.Shutdown(); err != nil {
		logger.Warn("worker shutdown", "err", err)
	}
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Warn("worker health listener shutdown", "err", err)
	}
	return stopErr
}

// workerJobs builds the jobs that names enable, in the given order.
func workerJobs(names []string, st worker.DueStore, interval, lead time.Duration, opts worker.Options) []worker.Job {
	jobs := make([]worker.Job, 0, len(names))
	for _, name := range names {
		if name == "due" {
			jobs = append(jobs, worker.Job{
				Name:     "due",
				Interval: interval,
				Flag:     flags.WorkerDue,
				Run:      worker.DueJob(st, lead, interval, opts.Clock.Now, opts.Metrics),
			})
		}
	}
	return jobs
}

// workerHealthHandler serves GET /livez and GET /readyz, with no
// authentication, and answers 404 to every other request.
func workerHealthHandler(h *healthLoop) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			switch r.URL.Path {
			case "/livez":
				w.WriteHeader(http.StatusOK)
				return
			case "/readyz":
				if h.ok.Load() {
					w.WriteHeader(http.StatusOK)
				} else {
					w.WriteHeader(http.StatusServiceUnavailable)
				}
				return
			}
		}
		http.NotFound(w, r)
	})
}
