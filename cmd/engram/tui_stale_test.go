// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
)

func staleMemory(id, summary string) *engramv1.Memory {
	m := testMemory(id, summary)
	m.StaleAt, m.StaleReason = timestamppb.New(consoleNow.Add(-time.Hour)), "changed"
	return m
}

// The summaries hold no state word, so a check of a state word can match
// only the state cell of the row.

// rawLine returns the rendered line of the console view that holds sub, with
// its escape sequences.
func rawLine(h *consoleHarness, sub string) string {
	for _, l := range strings.Split(h.m.View().Content, "\n") {
		if strings.Contains(ansiCSI.ReplaceAllString(l, ""), sub) {
			return l
		}
	}
	return ""
}

var mutedDecision = sgrFor(engramTheme.dark.muted) + "decision"

// TestTUIStaleState covers the modified terminal-console requirement "Rows
// and detail show derived state in canonical order".
func TestTUIStaleState(t *testing.T) {
	both := testMemory("aaaaaaaaa1", "first note")
	both.ArchivedAt, both.SupersededBy = timestamppb.New(consoleNow), stringPtr("id-x")
	expiredStale := staleMemory("bbbbbbbbb2", "second note")
	expiredStale.NotAfter = timestamppb.New(consoleNow.Add(-time.Hour))
	onlyStale := staleMemory("ccccccccc3", "third note")
	rows := []*engramv1.Memory{onlyStale, both, expiredStale}
	h := newConsoleHarness(t, &stubEngramService{listFn: listOf(rows...), getFn: getFrom(nil, rows...)})

	t.Run("Record that is archived and superseded", func(t *testing.T) {
		if !strings.Contains(h.line("first note"), "archived superseded") {
			t.Fatalf("row %q, want the state archived superseded", h.line("first note"))
		}
	})

	t.Run("Record that is expired and stale", func(t *testing.T) {
		if !strings.Contains(h.line("second note"), "expired stale") {
			t.Fatalf("row %q, want the state expired stale", h.line("second note"))
		}
		if !strings.Contains(rawLine(h, "second note"), mutedDecision) {
			t.Fatal("the expired and stale row is not muted")
		}
	})

	t.Run("Record that is only stale", func(t *testing.T) {
		row := h.line("third note")
		if !strings.Contains(row, "stale") || strings.Contains(row, "expired") {
			t.Fatalf("row %q, want the state stale alone", row)
		}
		if strings.Contains(rawLine(h, "third note"), mutedDecision) {
			t.Fatal("the stale row is muted")
		}
		// The first row is selected, so the preview shows its state and
		// its reason.
		if !strings.Contains(ansiCSI.ReplaceAllString(h.m.View().Content, ""), "state: stale · stale: changed") {
			t.Fatalf("preview of the stale record lacks its state and reason:\n%s", ansiCSI.ReplaceAllString(h.m.View().Content, ""))
		}
	})
}

// TestTUIStaleDim covers the requirement "Stale never dims a record" in the
// terminal console.
func TestTUIStaleDim(t *testing.T) {
	lead := testMemory("aaaaaaaaa1", "selected first")
	onlyStale := staleMemory("bbbbbbbbb2", "third note")
	expiredStale := staleMemory("ccccccccc3", "second note")
	expiredStale.NotAfter = timestamppb.New(consoleNow.Add(-time.Hour))
	h := newConsoleHarness(t, &stubEngramService{listFn: listOf(lead, onlyStale, expiredStale)})

	t.Run("A stale row is not muted", func(t *testing.T) {
		if strings.Contains(rawLine(h, "third note"), mutedDecision) {
			t.Fatal("the stale row is muted")
		}
		if !strings.Contains(h.line("third note"), "stale") {
			t.Fatalf("row %q lacks the stale word", h.line("third note"))
		}
	})

	t.Run("An expired and stale row is muted", func(t *testing.T) {
		if !strings.Contains(rawLine(h, "second note"), mutedDecision) {
			t.Fatal("the expired and stale row is not muted")
		}
	})
}
