// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"strings"
	"testing"
)

// TestServeFlagsExit covers the serve side of "Invalid flag configuration
// stops the start": an invalid ENGRAM_FLAGS exits 2 before serve listens, and
// the error names the key at fault.
func TestServeFlagsExit(t *testing.T) {
	cases := []struct {
		name  string
		flags string
		want  []string
	}{
		{"Not JSON", `on`, []string{"ENGRAM_FLAGS"}},
		{"An undeclared flag", `{"consent.skip":{"default":"on"}}`, []string{"ENGRAM_FLAGS", "consent.skip"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("ENGRAM_FLAGS", c.flags)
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
