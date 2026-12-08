// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// The ranges of the due keys (design D11 of server-worker-due-detection).
const (
	DueIntervalFloor     = 10 * time.Second
	DueIntervalCeiling   = time.Hour
	DueExpiryLeadFloor   = time.Minute
	DueExpiryLeadCeiling = 720 * time.Hour
)

// WorkerJobDue is the name of the due detection job in ENGRAM_WORKER_JOBS.
const WorkerJobDue = "due"

// workerJobs is every job name that ENGRAM_WORKER_JOBS accepts.
var workerJobs = []string{WorkerJobDue, WorkerJobRevalidate}

// WorkerConfig is the wiring of `engram worker`: the jobs that this process
// can run and the address of its health routes. Whether a named job runs is
// also gated by its feature flag in internal/flags.
type WorkerConfig struct {
	Jobs       string `koanf:"jobs"`
	ListenAddr string `koanf:"listen_addr"`
}

// DueConfig holds the limits of the due state. ExpiryLead is read by the
// serve role (the due read) and the worker role (the due job).
type DueConfig struct {
	Interval   string `koanf:"interval"`
	ExpiryLead string `koanf:"expiry_lead"`
}

// DueInterval returns ENGRAM_DUE_INTERVAL, parsed and in range.
func (c *Config) DueInterval() (time.Duration, error) {
	d, err := ParseDurationRange(c.Due.Interval, DueIntervalFloor, DueIntervalCeiling)
	if err != nil {
		return 0, fmt.Errorf("ENGRAM_DUE_INTERVAL %q: %w", c.Due.Interval, err)
	}
	return d, nil
}

// DueExpiryLead returns ENGRAM_DUE_EXPIRY_LEAD, parsed and in range.
func (c *Config) DueExpiryLead() (time.Duration, error) {
	d, err := ParseDurationRange(c.Due.ExpiryLead, DueExpiryLeadFloor, DueExpiryLeadCeiling)
	if err != nil {
		return 0, fmt.Errorf("ENGRAM_DUE_EXPIRY_LEAD %q: %w", c.Due.ExpiryLead, err)
	}
	return d, nil
}

// validateDue checks each due key that holds a value. An empty value falls
// back to its registry default at load, so it is not checked here.
func (c *Config) validateDue() []error {
	var errs []error
	if c.Due.Interval != "" {
		if _, err := c.DueInterval(); err != nil {
			errs = append(errs, err)
		}
	}
	if c.Due.ExpiryLead != "" {
		if _, err := c.DueExpiryLead(); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// WorkerJobs parses ENGRAM_WORKER_JOBS into its job names, in the given
// order. It rejects an empty list, an empty entry, a duplicate and an
// unknown name. Each error names the key.
func (c *Config) WorkerJobs() ([]string, error) {
	raw := strings.TrimSpace(c.Worker.Jobs)
	if raw == "" {
		return nil, fmt.Errorf("ENGRAM_WORKER_JOBS: no job is enabled; set it to a comma list of %s", strings.Join(workerJobs, ", "))
	}
	var jobs []string
	var errs []error
	for name := range strings.SplitSeq(raw, ",") {
		name = strings.TrimSpace(name)
		switch {
		case name == "":
			errs = append(errs, fmt.Errorf("ENGRAM_WORKER_JOBS %q: an entry is empty", raw))
		case !slices.Contains(workerJobs, name):
			errs = append(errs, fmt.Errorf("ENGRAM_WORKER_JOBS: unknown job %q (want one of %s)", name, strings.Join(workerJobs, ", ")))
		case slices.Contains(jobs, name):
			errs = append(errs, fmt.Errorf("ENGRAM_WORKER_JOBS: job %q is named twice", name))
		default:
			jobs = append(jobs, name)
		}
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return jobs, nil
}

// ValidateWorker checks the keys that only `engram worker` reads: the job
// list, the listen address, the due interval and, with the revalidation job
// named, the allowlist, the revalidation interval and the batch.
// Config.Validate already checked the shape of every due and revalidation
// key that holds a value.
func (c *Config) ValidateWorker() error {
	var errs []error
	jobs, err := c.WorkerJobs()
	if err != nil {
		errs = append(errs, err)
	}
	if slices.Contains(jobs, WorkerJobRevalidate) {
		if strings.TrimSpace(c.Egress.AllowedHosts) == "" {
			errs = append(errs, errors.New("ENGRAM_EGRESS_ALLOWED_HOSTS: must not be empty while ENGRAM_WORKER_JOBS names revalidate"))
		}
		if _, err := c.RevalidateInterval(); err != nil {
			errs = append(errs, err)
		}
		if _, err := c.RevalidateBatch(); err != nil {
			errs = append(errs, err)
		}
	}
	if strings.TrimSpace(c.Worker.ListenAddr) == "" {
		errs = append(errs, errors.New("ENGRAM_WORKER_LISTEN_ADDR: must not be empty"))
	}
	if _, err := c.DueInterval(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
