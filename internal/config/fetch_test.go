// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package config

import (
	"strings"
	"testing"
)

func fetchOn() *Config {
	c := validConfig()
	c.Summarize = SummarizeConfig{
		Model: "summary-model", MaxChars: "280", MaxTokens: "1024", Timeout: "30s", DrainBytes: "262144",
		DrainTimeout: "2s", MaxTimeout: "10m", OnWrite: "false", Workers: "2", QueueSize: "256",
	}
	c.Fetch = FetchConfig{Provider: "builtin", MaxAnswerChars: "2000", ReduceInputChars: "60000", ReduceTimeout: "60s"}
	c.Egress = EgressConfig{AllowedHosts: "pkg.go.dev", Timeout: "10s", MaxBytes: "2097152"}
	return c
}

func wantRefused(t *testing.T, c *Config, names ...string) {
	t.Helper()
	err := c.Validate()
	if err == nil {
		t.Fatalf("Validate() = nil, want an error naming %v", names)
	}
	for _, n := range names {
		if !strings.Contains(err.Error(), n) {
			t.Fatalf("Validate() = %q, want it to name %q", err, n)
		}
	}
}

func wantAccepted(t *testing.T, c *Config) {
	t.Helper()
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestEgressSettings(t *testing.T) {
	for _, entry := range []string{"*.go.dev", "PKG.go.dev", "10.0.0.1", "[::1]", "pkg.go.dev,,go.dev", "pkg.go.dev, go.dev", "pkg.go.dev,", "https://pkg.go.dev", "pkg.go.dev:443"} {
		name := map[string]string{
			"*.go.dev":   "A wildcard entry",
			"PKG.go.dev": "An entry that is not canonical",
			"10.0.0.1":   "An IP literal entry",
		}[entry]
		if name == "" {
			name = "entry " + entry
		}
		t.Run(name, func(t *testing.T) {
			c := validConfig()
			c.Egress.AllowedHosts = entry
			bad := entry
			if i := strings.IndexAny(entry, ","); i >= 0 {
				bad = "ENGRAM_EGRESS_ALLOWED_HOSTS"
			}
			wantRefused(t, c, "ENGRAM_EGRESS_ALLOWED_HOSTS", bad)
		})
	}
	t.Run("a list of canonical hosts is accepted", func(t *testing.T) {
		c := validConfig()
		c.Egress.AllowedHosts = "pkg.go.dev,go.dev,xn--bcher-kva.example"
		wantAccepted(t, c)
	})
	ranges := []struct {
		env, lo, hi, below, above string
		set                       func(*Config, string)
	}{
		{"ENGRAM_EGRESS_MAX_BYTES", "1024", "16777216", "1023", "16777217", func(c *Config, v string) { c.Egress.MaxBytes = v }},
		{"ENGRAM_EGRESS_TIMEOUT", "1s", "60s", "999ms", "61s", func(c *Config, v string) { c.Egress.Timeout = v }},
	}
	for _, r := range ranges {
		t.Run(r.env+" range ends", func(t *testing.T) {
			for _, v := range []string{r.lo, r.hi} {
				c := validConfig()
				r.set(c, v)
				wantAccepted(t, c)
			}
			for _, v := range []string{r.below, r.above} {
				c := validConfig()
				r.set(c, v)
				wantRefused(t, c, r.env)
			}
		})
	}
	t.Run("an egress key is checked with the provider empty", func(t *testing.T) {
		c := validConfig()
		c.Egress.MaxBytes = "0"
		wantRefused(t, c, "ENGRAM_EGRESS_MAX_BYTES")
	})
}

func TestFetchSettings(t *testing.T) {
	t.Run("An unknown provider", func(t *testing.T) {
		c := fetchOn()
		c.Fetch.Provider = "firecrawl"
		wantRefused(t, c, "ENGRAM_FETCH_PROVIDER", "firecrawl")
	})
	t.Run("The built-in provider with no summary model", func(t *testing.T) {
		c := fetchOn()
		c.Summarize.Model = ""
		wantRefused(t, c, "ENGRAM_SUMMARY_MODEL")
	})
	t.Run("The built-in provider with no allowlist", func(t *testing.T) {
		c := fetchOn()
		c.Egress.AllowedHosts = ""
		wantRefused(t, c, "ENGRAM_EGRESS_ALLOWED_HOSTS")
	})
	t.Run("A bound out of its range", func(t *testing.T) {
		c := fetchOn()
		c.Fetch.MaxAnswerChars = "0"
		wantRefused(t, c, "ENGRAM_FETCH_MAX_ANSWER_CHARS")
	})
	t.Run("the built-in provider with valid keys is accepted", func(t *testing.T) {
		wantAccepted(t, fetchOn())
	})
	t.Run("the provider empty skips the fetch bounds", func(t *testing.T) {
		c := validConfig()
		c.Fetch = FetchConfig{MaxAnswerChars: "0", ReduceInputChars: "x", ReduceTimeout: "0"}
		wantAccepted(t, c)
	})
	ranges := []struct {
		env, lo, hi, below, above string
		set                       func(*Config, string)
	}{
		{"ENGRAM_FETCH_MAX_ANSWER_CHARS", "100", "20000", "99", "20001", func(c *Config, v string) { c.Fetch.MaxAnswerChars = v }},
		{"ENGRAM_FETCH_REDUCE_INPUT_CHARS", "1000", "400000", "999", "400001", func(c *Config, v string) { c.Fetch.ReduceInputChars = v }},
		{"ENGRAM_FETCH_REDUCE_TIMEOUT", "1s", "10m", "999ms", "10m1s", func(c *Config, v string) { c.Fetch.ReduceTimeout = v }},
	}
	for _, r := range ranges {
		t.Run(r.env+" range ends", func(t *testing.T) {
			for _, v := range []string{r.lo, r.hi} {
				c := fetchOn()
				r.set(c, v)
				wantAccepted(t, c)
			}
			for _, v := range []string{r.below, r.above} {
				c := fetchOn()
				r.set(c, v)
				wantRefused(t, c, r.env)
			}
		})
	}
}
