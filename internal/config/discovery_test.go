// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package config

import (
	"testing"
	"time"
)

func TestDiscoveryResearchConfig(t *testing.T) {
	t.Run("Defaults", func(t *testing.T) {
		c := validConfig()
		ttl, err := c.DiscoveryNegativeMaxTTL()
		if err != nil || ttl != 72*time.Hour {
			t.Fatalf("DiscoveryNegativeMaxTTL() = %v, %v, want 72h", ttl, err)
		}
		n, err := c.DiscoveryNoteMaxContentBytes()
		if err != nil || n != 8192 {
			t.Fatalf("DiscoveryNoteMaxContentBytes() = %d, %v, want 8192", n, err)
		}
		wantAccepted(t, c)
	})
	t.Run("Registry defaults", func(t *testing.T) {
		want := map[string]string{
			"ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL":       "72h",
			"ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES": "8192",
		}
		for _, e := range registry {
			if d, ok := want[e.Env]; ok {
				if e.Default != d {
					t.Errorf("%s default = %q, want %q", e.Env, e.Default, d)
				}
				delete(want, e.Env)
			}
		}
		for env := range want {
			t.Errorf("%s has no registry row", env)
		}
	})
	for _, v := range []string{"1h", "168h"} {
		t.Run("negative max ttl "+v+" accepted", func(t *testing.T) {
			c := validConfig()
			c.Discovery.NegativeMaxTTL = v
			wantAccepted(t, c)
		})
	}
	for _, v := range []string{"59m59s", "168h1s", "soon"} {
		t.Run("negative max ttl "+v+" rejected", func(t *testing.T) {
			c := validConfig()
			c.Discovery.NegativeMaxTTL = v
			wantRefused(t, c, "ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL")
		})
	}
	for _, v := range []string{"1024", "65536"} {
		t.Run("note max content bytes "+v+" accepted", func(t *testing.T) {
			c := validConfig()
			c.Discovery.NoteMaxContentBytes = v
			wantAccepted(t, c)
		})
	}
	for _, v := range []string{"1023", "65537", "big"} {
		t.Run("note max content bytes "+v+" rejected", func(t *testing.T) {
			c := validConfig()
			c.Discovery.NoteMaxContentBytes = v
			wantRefused(t, c, "ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES")
		})
	}
}
