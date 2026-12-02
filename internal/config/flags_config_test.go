// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package config

import (
	"strings"
	"testing"
)

// TestFlagsProviderSettings covers the requirement "Invalid provider
// configuration stops the start": one subtest per scenario, plus the env load
// of the four keys.
func TestFlagsProviderSettings(t *testing.T) {
	t.Run("the four keys load from the environment", func(t *testing.T) {
		t.Setenv("ENGRAM_QDRANT_ADDR", "localhost:6334")
		t.Setenv("ENGRAM_FLAGS", `{"a.b":{"default":"on"}}`)
		t.Setenv("ENGRAM_FLAGS_PROVIDER", "")
		t.Setenv("ENGRAM_FLAGS_OFREP_URL", "http://flags:8016")
		t.Setenv("ENGRAM_FLAGS_OFREP_TOKEN", "tok")
		cfg, err := Load(nil)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		want := FlagsConfig{Rules: `{"a.b":{"default":"on"}}`, Provider: "config", OFREPURL: "http://flags:8016", OFREPToken: "tok"}
		if cfg.Flags != want {
			t.Errorf("Flags = %+v, want %+v", cfg.Flags, want)
		}
	})

	ofrep := func(c *Config) {
		c.Flags.Provider = "ofrep"
		c.Flags.OFREPURL = "http://flags.example.com:8016"
	}
	cases := []struct {
		name   string
		mutate func(*Config)
		want   []string // empty: Validate must accept
	}{
		{"An unknown provider", func(c *Config) { c.Flags.Provider = "flagd" }, []string{"ENGRAM_FLAGS_PROVIDER"}},
		{"OFREP without a URL", func(c *Config) { ofrep(c); c.Flags.OFREPURL = "" }, []string{"ENGRAM_FLAGS_OFREP_URL"}},
		{"A URL that is not http", func(c *Config) { ofrep(c); c.Flags.OFREPURL = "ftp://flags.example.com" }, []string{"ENGRAM_FLAGS_OFREP_URL"}},
		{"OFREP with an empty object", func(c *Config) { ofrep(c); c.Flags.Rules = " {} " }, nil},
		{"OFREP and configuration rules together", func(c *Config) { ofrep(c); c.Flags.Rules = `{"a.b":{"default":"on"}}` }, []string{"ENGRAM_FLAGS ", "ENGRAM_FLAGS_PROVIDER"}},
		{"OFREP with null", func(c *Config) { ofrep(c); c.Flags.Rules = "null" }, []string{"ENGRAM_FLAGS ", "ENGRAM_FLAGS_PROVIDER"}},
		{"OFREP with one flag entry", func(c *Config) { ofrep(c); c.Flags.Rules = `{"a.b":{}}` }, []string{"ENGRAM_FLAGS ", "ENGRAM_FLAGS_PROVIDER"}},
		{"the configuration provider with rules", func(c *Config) { c.Flags.Provider = "config"; c.Flags.Rules = `{"a.b":{}}` }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := validConfig()
			tc.mutate(c)
			err := c.Validate()
			if len(tc.want) == 0 {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil, want an error naming %v", tc.want)
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("Validate() error = %q, want substring %q", err, w)
				}
			}
		})
	}
}
