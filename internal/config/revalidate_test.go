// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package config

import (
	"testing"
	"time"
)

func revalidateConfig() *Config {
	c := workerConfig()
	c.Worker.Jobs = "due,revalidate"
	c.Egress.AllowedHosts = "pkg.go.dev"
	c.Revalidate = RevalidateConfig{Interval: "1m", MaxAge: "24h", NoValidatorLimits: "html=168h,pdf=2160h,text=720h,other=720h", Batch: "20"}
	return c
}

func TestRevalidateConfig(t *testing.T) {
	t.Run("the defaults load", func(t *testing.T) {
		c, err := Load(nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Revalidate.Interval != "1m" || c.Revalidate.MaxAge != "24h" || c.Revalidate.Batch != "20" {
			t.Fatalf("defaults = %+v", c.Revalidate)
		}
		limits, err := c.RevalidateNoValidatorLimits()
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]time.Duration{"html": 168 * time.Hour, "pdf": 2160 * time.Hour, "text": 720 * time.Hour, "other": 720 * time.Hour}
		for k, v := range want {
			if limits[k] != v {
				t.Fatalf("limit %s = %s, want %s", k, limits[k], v)
			}
		}
	})
	t.Run("a missing class keeps its default", func(t *testing.T) {
		c := revalidateConfig()
		c.Revalidate.NoValidatorLimits = "html=24h"
		limits, err := c.RevalidateNoValidatorLimits()
		if err != nil || limits["html"] != 24*time.Hour || limits["pdf"] != 2160*time.Hour {
			t.Fatalf("limits = %v, %v", limits, err)
		}
	})

	bounds := []struct {
		name, key string
		set       func(*Config, string)
		ok, bad   []string
	}{
		{"interval", "ENGRAM_REVALIDATE_INTERVAL", func(c *Config, v string) { c.Revalidate.Interval = v }, []string{"10s", "1h"}, []string{"9s", "1h1s"}},
		{"max age", "ENGRAM_REVALIDATE_MAX_AGE", func(c *Config, v string) { c.Revalidate.MaxAge = v }, []string{"1h", "720h"}, []string{"59m", "721h"}},
		{"limit", "ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS", func(c *Config, v string) { c.Revalidate.NoValidatorLimits = "html=" + v }, []string{"1h", "8760h"}, []string{"59m", "8761h"}},
		{"batch", "ENGRAM_REVALIDATE_BATCH", func(c *Config, v string) { c.Revalidate.Batch = v }, []string{"1", "200"}, []string{"0", "201"}},
	}
	for _, b := range bounds {
		for _, v := range b.ok {
			t.Run(b.name+" "+v+" accepted", func(t *testing.T) {
				c := revalidateConfig()
				b.set(c, v)
				wantAccepted(t, c)
				if err := c.ValidateWorker(); err != nil {
					t.Fatalf("ValidateWorker() = %v, want nil", err)
				}
			})
		}
		for _, v := range b.bad {
			t.Run(b.name+" "+v+" rejected", func(t *testing.T) {
				c := revalidateConfig()
				b.set(c, v)
				wantRefused(t, c, b.key)
			})
		}
	}
	t.Run("a class named twice", func(t *testing.T) {
		c := revalidateConfig()
		c.Revalidate.NoValidatorLimits = "html=1h,html=2h"
		wantRefused(t, c, "ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS", "twice")
	})
	t.Run("an entry with no duration", func(t *testing.T) {
		c := revalidateConfig()
		c.Revalidate.NoValidatorLimits = "html"
		wantRefused(t, c, "ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS")
	})

	t.Run("An unknown media class", func(t *testing.T) {
		c := revalidateConfig()
		c.Revalidate.NoValidatorLimits = "html=168h,video=24h"
		wantRefused(t, c, "ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS", "video")
	})
	t.Run("A batch above the ceiling", func(t *testing.T) {
		c := revalidateConfig()
		c.Revalidate.Batch = "201"
		wantRefused(t, c, "ENGRAM_REVALIDATE_BATCH")
	})
	t.Run("Bounds are accepted", func(t *testing.T) {
		c := revalidateConfig()
		c.Revalidate.Interval, c.Revalidate.MaxAge, c.Revalidate.Batch = "10s", "720h", "200"
		wantAccepted(t, c)
		if err := c.ValidateWorker(); err != nil {
			t.Fatalf("ValidateWorker() = %v, want nil", err)
		}
	})
	t.Run("The job with an empty allowlist", func(t *testing.T) {
		c := revalidateConfig()
		c.Worker.Jobs = "revalidate"
		c.Egress.AllowedHosts = ""
		wantWorkerRefused(t, c, "ENGRAM_EGRESS_ALLOWED_HOSTS")
	})
	t.Run("an empty allowlist without the job", func(t *testing.T) {
		c := revalidateConfig()
		c.Worker.Jobs = "due"
		c.Egress.AllowedHosts = ""
		if err := c.ValidateWorker(); err != nil {
			t.Fatalf("ValidateWorker() = %v, want nil", err)
		}
	})
}
