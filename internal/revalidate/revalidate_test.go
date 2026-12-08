// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package revalidate

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/store"
)

var classes = []string{"html", "pdf", "text", "other"}

func drawLimits(t *rapid.T) Limits {
	l := Limits{
		MaxAge:      time.Duration(rapid.IntRange(1, 720).Draw(t, "max_age_h")) * time.Hour,
		NoValidator: map[string]time.Duration{},
	}
	for _, c := range classes {
		l.NoValidator[c] = time.Duration(rapid.IntRange(1, 8760).Draw(t, c+"_h")) * time.Hour
	}
	return l
}

func drawPin(t *rapid.T, checked time.Time) store.URLPin {
	pin := store.URLPin{
		Ref:        "https://pkg.go.dev/net/http",
		MediaClass: rapid.SampledFrom(append(classes, "", "video")).Draw(t, "media_class"),
		CheckedAt:  checked,
	}
	if rapid.Bool().Draw(t, "etag") {
		pin.ETag = `"v1"`
	}
	if rapid.Bool().Draw(t, "last_modified") {
		pin.LastModified = "Wed, 21 Oct 2015 07:28:00 GMT"
	}
	return pin
}

// TestPropertyRevalidateDue holds the due rule of design D6 over drawn pins,
// clocks and limits.
func TestPropertyRevalidateDue(t *testing.T) {
	t.Run("A validator-less page is not checked before its limit", func(t *testing.T) {
		now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
		l := Limits{MaxAge: 24 * time.Hour, NoValidator: map[string]time.Duration{"html": 168 * time.Hour, "other": 720 * time.Hour}}
		pin := store.URLPin{MediaClass: "html", CheckedAt: now.Add(-100 * time.Hour)}
		if Due(&pin, now, l) {
			t.Fatal("a pin checked 100h ago is due under a 168h limit")
		}
		pin.CheckedAt = now.Add(-169 * time.Hour)
		if !Due(&pin, now, l) {
			t.Fatal("a pin checked 169h ago is not due under a 168h limit")
		}
	})

	rapid.Check(t, func(t *rapid.T) {
		now := time.Unix(rapid.Int64Range(1e9, 3e9).Draw(t, "now"), 0).UTC()
		checked := now.Add(-time.Duration(rapid.Int64Range(0, 9000).Draw(t, "age_h")) * time.Hour)
		l := drawLimits(t)
		pin := drawPin(t, checked)
		validated := pin.ETag != "" || pin.LastModified != ""

		if !Due(nil, now, l) {
			t.Fatal("a citation with no pin is not due")
		}

		limit := l.NoValidator["other"]
		if d, ok := l.NoValidator[pin.MediaClass]; ok {
			limit = d
		}
		if validated {
			limit = l.MaxAge
		}
		if Due(&pin, checked.Add(limit-time.Second), l) {
			t.Fatalf("due one second before the limit %v (pin %+v)", limit, pin)
		}
		if !Due(&pin, checked.Add(limit), l) {
			t.Fatalf("not due at the limit %v (pin %+v)", limit, pin)
		}

		got := Due(&pin, now, l)
		if later := now.Add(time.Duration(rapid.IntRange(0, 9000).Draw(t, "later_h")) * time.Hour); got && !Due(&pin, later, l) {
			t.Fatal("a due pin is not due at a later time")
		}
		other := drawLimits(t)
		if validated {
			other.MaxAge = l.MaxAge
		} else {
			other.NoValidator = l.NoValidator
		}
		if Due(&pin, now, other) != got {
			t.Fatalf("the result depends on a limit that does not apply (validated=%v)", validated)
		}
	})
}
