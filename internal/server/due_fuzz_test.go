// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/engram/internal/store"
)

// FuzzMarkDueParams checks the mark_due argument decoder. An accepted input
// has 1 to 1000 ids and a known action. For snooze it has an until after
// now, and for any other action it has none. A rejected input is always an
// argError with one field.
func FuzzMarkDueParams(f *testing.F) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	f.Add(1, "acknowledge", "")
	f.Add(3, "snooze", "2026-12-03T12:00:00Z")
	f.Add(0, "done", "")
	f.Add(1001, "done", "")
	f.Add(1, "snooze", "")
	f.Add(1, "done", "2026-12-03T12:00:00Z")
	f.Add(1, "snooze", "tomorrow")
	f.Add(1, "snooze", "2026-12-02T12:00:00Z")
	f.Add(1, "dismiss", "")
	f.Fuzz(func(t *testing.T, n int, action, until string) {
		n = max(0, min(n, 1100))
		ids := make([]string, n)
		for i := range ids {
			ids[i] = "id"
		}
		got, at, err := parseMarkDueArgs(markDueArgs{IDs: ids, Action: action, Until: until}, now)
		if err != nil {
			if fields := argFieldsOf(err); len(fields) != 1 {
				t.Fatalf("rejection fields = %v, want one field (err %v)", fields, err)
			}
			return
		}
		if n < 1 || n > 1000 {
			t.Fatalf("accepted %d ids", n)
		}
		if !got.Valid() || string(got) != action {
			t.Fatalf("accepted action %q as %q", action, got)
		}
		if got == store.DueSnooze {
			if strings.TrimSpace(until) == "" || !at.After(now) {
				t.Fatalf("accepted snooze with until %q (parsed %v)", until, at)
			}
		} else if until != "" {
			t.Fatalf("accepted until %q on action %q", until, action)
		}
	})
}
