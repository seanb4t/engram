// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"strings"
	"testing"
)

// TestServeFlagsExit covers the serve side of "Invalid flag configuration
// stops the start" and "Invalid provider configuration stops the start": an
// invalid ENGRAM_FLAGS* value exits 2 before serve listens, and the error
// names the keys at fault.
func TestServeFlagsExit(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want []string
	}{
		{"Not JSON", map[string]string{"ENGRAM_FLAGS": `on`}, []string{"ENGRAM_FLAGS"}},
		{"An undeclared flag", map[string]string{"ENGRAM_FLAGS": `{"consent.skip":{"default":"on"}}`}, []string{"ENGRAM_FLAGS", "consent.skip"}},
		{"OFREP and configuration rules together", map[string]string{
			"ENGRAM_FLAGS_PROVIDER": "ofrep", "ENGRAM_FLAGS_OFREP_URL": "http://flags.example.com",
			"ENGRAM_FLAGS": `{"example.behavior":{"default":"on"}}`,
		}, []string{"ENGRAM_FLAGS and", "ENGRAM_FLAGS_PROVIDER"}},
		{"A URL that is not http", map[string]string{
			"ENGRAM_FLAGS_PROVIDER": "ofrep", "ENGRAM_FLAGS_OFREP_URL": "ftp://flags.example.com",
		}, []string{"ENGRAM_FLAGS_OFREP_URL"}},
		{"Lead above the ceiling", map[string]string{"ENGRAM_DUE_EXPIRY_LEAD": "721h"}, []string{"ENGRAM_DUE_EXPIRY_LEAD"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			resetClientFlags(t)
			resetEveryCommandFlagState(t, rootCmd)

			_, _, err := runClient(t, "serve", "--listen-addr", "127.0.0.1:0")
			if got := exitCodeFromError(err); got != exitUsage {
				t.Fatalf("exitCodeFromError(err) = %d, want exitUsage (%d); err=%v", got, exitUsage, err)
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not contain %q", err, w)
				}
			}
		})
	}
}
