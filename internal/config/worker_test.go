// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package config

import (
	"strings"
	"testing"
)

func workerConfig() *Config {
	c := validConfig()
	c.Worker = WorkerConfig{Jobs: "due", ListenAddr: ":8081"}
	c.Due = DueConfig{Interval: "1m", ExpiryLead: "24h"}
	return c
}

func wantWorkerRefused(t *testing.T, c *Config, names ...string) {
	t.Helper()
	err := c.ValidateWorker()
	if err == nil {
		t.Fatalf("ValidateWorker() = nil, want an error naming %v", names)
	}
	for _, n := range names {
		if !strings.Contains(err.Error(), n) {
			t.Fatalf("ValidateWorker() = %q, want it to name %q", err, n)
		}
	}
}

func TestWorkerSettings(t *testing.T) {
	t.Run("Interval below the floor", func(t *testing.T) {
		c := workerConfig()
		c.Due.Interval = "9s"
		wantRefused(t, c, "ENGRAM_DUE_INTERVAL")
	})
	t.Run("Lead above the ceiling", func(t *testing.T) {
		c := workerConfig()
		c.Due.ExpiryLead = "721h"
		wantRefused(t, c, "ENGRAM_DUE_EXPIRY_LEAD")
	})
	t.Run("Bounds are accepted", func(t *testing.T) {
		c := workerConfig()
		c.Due = DueConfig{Interval: "10s", ExpiryLead: "720h"}
		wantAccepted(t, c)
		if err := c.ValidateWorker(); err != nil {
			t.Fatalf("ValidateWorker() = %v, want nil", err)
		}
	})
	for _, v := range []string{"10s", "1h"} {
		t.Run("interval "+v+" accepted", func(t *testing.T) {
			c := workerConfig()
			c.Due.Interval = v
			wantAccepted(t, c)
		})
	}
	for _, v := range []string{"1h1s", "nope"} {
		t.Run("interval "+v+" rejected", func(t *testing.T) {
			c := workerConfig()
			c.Due.Interval = v
			wantRefused(t, c, "ENGRAM_DUE_INTERVAL")
		})
	}
	for _, v := range []string{"1m", "720h"} {
		t.Run("lead "+v+" accepted", func(t *testing.T) {
			c := workerConfig()
			c.Due.ExpiryLead = v
			wantAccepted(t, c)
		})
	}
	t.Run("lead 59s rejected", func(t *testing.T) {
		c := workerConfig()
		c.Due.ExpiryLead = "59s"
		wantRefused(t, c, "ENGRAM_DUE_EXPIRY_LEAD")
	})
	t.Run("No job is enabled", func(t *testing.T) {
		c := workerConfig()
		c.Worker.Jobs = ""
		wantWorkerRefused(t, c, "ENGRAM_WORKER_JOBS")
	})
	t.Run("An unknown job name", func(t *testing.T) {
		c := workerConfig()
		c.Worker.Jobs = "due,revalidate"
		wantWorkerRefused(t, c, "ENGRAM_WORKER_JOBS", "revalidate")
	})
	t.Run("a job named twice", func(t *testing.T) {
		c := workerConfig()
		c.Worker.Jobs = "due, due"
		wantWorkerRefused(t, c, "ENGRAM_WORKER_JOBS", "twice")
	})
	t.Run("an empty listen address", func(t *testing.T) {
		c := workerConfig()
		c.Worker.ListenAddr = " "
		wantWorkerRefused(t, c, "ENGRAM_WORKER_LISTEN_ADDR")
	})
	t.Run("the defaults load", func(t *testing.T) {
		t.Setenv("ENGRAM_WORKER_JOBS", "due")
		c, err := Load(nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Worker.ListenAddr != ":8081" || c.Due.Interval != "1m" || c.Due.ExpiryLead != "24h" {
			t.Fatalf("defaults = %+v %+v", c.Worker, c.Due)
		}
		jobs, err := c.WorkerJobs()
		if err != nil || len(jobs) != 1 || jobs[0] != WorkerJobDue {
			t.Fatalf("WorkerJobs() = %v, %v", jobs, err)
		}
	})
}
