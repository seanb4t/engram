// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// Package revalidate holds the rules of source revalidation (design D6 of
// discovery-source-revalidation): when a url citation is due for a check,
// and what one check means for its pin and its note. The lookup of engram
// serve and the revalidation job of engram worker share it.
package revalidate

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/fetch"
	"github.com/seanb4t/engram/internal/store"
)

// Limits are the ages after which a check is due again.
type Limits struct {
	// MaxAge applies to a pin with an ETag or a Last-Modified value.
	MaxAge time.Duration
	// NoValidator maps a media class to its limit. It applies to a pin with
	// neither validator, and to every pin for the unverified rule. A class
	// with no entry uses the entry of egress.MediaOther.
	NoValidator map[string]time.Duration
}

// ClassLimit is the limit of a media class. An unknown or empty class uses
// the limit of egress.MediaOther.
func (l Limits) ClassLimit(class string) time.Duration {
	if d, ok := l.NoValidator[class]; ok {
		return d
	}
	return l.NoValidator[string(egress.MediaOther)]
}

// Due reports whether a citation whose pin is pin (nil for no pin) is due
// for a check at now. A citation with no pin is due. A pin with a validator
// is due once its check is MaxAge old. A pin with neither validator is due
// once its check is as old as the limit of its media class.
func Due(pin *store.URLPin, now time.Time, l Limits) bool {
	if pin == nil {
		return true
	}
	limit := l.ClassLimit(pin.MediaClass)
	if pin.ETag != "" || pin.LastModified != "" {
		limit = l.MaxAge
	}
	return now.Sub(pin.CheckedAt) >= limit
}

// Outcome is the row of the outcome table of design D6 that one check took.
type Outcome string

// The outcomes of one check.
const (
	OutcomeFirst       Outcome = "first"
	OutcomeNotModified Outcome = "not_modified"
	OutcomeUnchanged   Outcome = "unchanged"
	OutcomeChanged     Outcome = "changed"
	OutcomeGone        Outcome = "gone"
	OutcomeFailed      Outcome = "failed"
)

// Input is one url citation to check.
type Input struct {
	// Target is the admitted target. Its URL is the canonical URL that keys
	// the pin.
	Target egress.Target
	// Pin is the pin of the last check, or nil for a citation never checked.
	Pin *store.URLPin
	// Now is the check time.
	Now    time.Time
	Limits Limits
	// Baseline is source_baseline_at, or created_at for a record without it.
	Baseline time.Time
}

// Result is what one check means for its pin and its note.
type Result struct {
	Outcome Outcome
	// Pin is the pin to store, or nil when there is none: a citation never
	// checked whose check did not give a whole answer.
	Pin *store.URLPin
	// Stale is the stale reason that the check gives the note, or empty.
	Stale string
	// Failure is the failure class of a failed check, or empty. An error
	// that is not an *egress.Failure, such as an ended context, has the
	// class egress.ClassNetwork.
	Failure egress.Class
}

// Check checks one url citation through p and applies the outcome table of
// design D6. A pin with a validator gets a conditional GET. Check never
// writes: the job merges the results of a record and writes them.
func Check(ctx context.Context, p fetch.Provider, in Input) Result {
	var opts []egress.GetOption
	if in.Pin != nil && (in.Pin.ETag != "" || in.Pin.LastModified != "") {
		opts = append(opts, egress.WithValidators(in.Pin.ETag, in.Pin.LastModified))
	}
	page, err := p.Fetch(ctx, in.Target, opts...)
	if err != nil {
		return failed(in, err)
	}
	next := &store.URLPin{
		Ref: in.Target.URL, ETag: page.ETag, LastModified: page.LastModified,
		ContentHash: page.Hash, MediaClass: string(page.Media), FetchedAt: page.FetchedAt, CheckedAt: in.Now,
	}
	switch {
	case in.Pin == nil:
		r := Result{Outcome: OutcomeFirst, Pin: next}
		if lm, perr := http.ParseTime(page.LastModified); perr == nil && lm.After(in.Baseline) {
			r.Stale = store.StaleChanged
		}
		return r
	case in.Pin.ContentHash == page.Hash:
		return Result{Outcome: OutcomeUnchanged, Pin: next}
	default:
		return Result{Outcome: OutcomeChanged, Pin: next, Stale: store.StaleChanged}
	}
}

// failed applies the rows of a check that gave no whole answer: a 304, a
// 404 or 410, and every other failure.
func failed(in Input, err error) Result {
	class, status := egress.ClassNetwork, 0
	if f, ok := errors.AsType[*egress.Failure](err); ok {
		class, status = f.Class, f.Status
	}
	moved := func() *store.URLPin {
		if in.Pin == nil {
			return nil
		}
		pin := *in.Pin
		pin.CheckedAt = in.Now
		return &pin
	}
	if class == egress.ClassHTTPError {
		switch {
		case status == http.StatusNotModified && in.Pin != nil:
			return Result{Outcome: OutcomeNotModified, Pin: moved()}
		case status == http.StatusNotFound || status == http.StatusGone:
			return Result{Outcome: OutcomeGone, Pin: moved(), Stale: store.StaleGone}
		}
	}
	r := Result{Outcome: OutcomeFailed, Pin: in.Pin, Failure: class}
	last, limit := in.Baseline, in.Limits.ClassLimit(string(egress.MediaOther))
	if in.Pin != nil {
		last, limit = in.Pin.CheckedAt, in.Limits.ClassLimit(in.Pin.MediaClass)
	}
	if in.Now.Sub(last) > limit {
		r.Stale = store.StaleUnverified
	}
	return r
}

// Merge is the stale reason of a record from the results of its
// citations: gone before changed before unverified, or empty when no
// result gives one.
func Merge(results []Result) string {
	reason := ""
	for _, r := range results {
		if rank(r.Stale) > rank(reason) {
			reason = r.Stale
		}
	}
	return reason
}

func rank(reason string) int {
	switch reason {
	case store.StaleGone:
		return 3
	case store.StaleChanged:
		return 2
	case store.StaleUnverified:
		return 1
	}
	return 0
}
