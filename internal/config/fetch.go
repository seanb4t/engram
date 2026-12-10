// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package config

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/seanb4t/engram/internal/egress"
)

// The ranges of the fetch and egress keys (design D10 of discovery-engram-fetch).
const (
	FetchMaxAnswerCharsMin    = 100
	FetchMaxAnswerCharsMax    = 20000
	FetchReduceInputCharsMin  = 1000
	FetchReduceInputCharsMax  = 400000
	FetchReduceTimeoutFloor   = time.Second
	FetchReduceTimeoutCeiling = 10 * time.Minute
	EgressTimeoutFloor        = time.Second
	EgressTimeoutCeiling      = time.Minute
	EgressMaxBytesMin         = 1024
	EgressMaxBytesMax         = 16 << 20
)

// FetchProviderBuiltin is the only fetch provider of this release.
const FetchProviderBuiltin = "builtin"

// ParseIntRange parses value as an integer in [lo, hi].
func ParseIntRange(value string, lo, hi int) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("must be an integer from %d to %d: %w", lo, hi, err)
	}
	if n < lo || n > hi {
		return 0, fmt.Errorf("must be an integer from %d to %d", lo, hi)
	}
	return n, nil
}

// ParseDurationRange parses value as a duration in [lo, hi].
func ParseDurationRange(value string, lo, hi time.Duration) (time.Duration, error) {
	d, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("must be a duration from %s to %s: %w", lo, hi, err)
	}
	if d < lo || d > hi {
		return 0, fmt.Errorf("must be a duration from %s to %s", lo, hi)
	}
	return d, nil
}

// validateEgress checks each egress key that holds a value. An empty value
// falls back to its registry default at load, so it is not checked here.
func (c *Config) validateEgress() []error {
	var errs []error
	if _, err := egress.ParseAllowlist(c.Egress.AllowedHosts); err != nil {
		errs = append(errs, fmt.Errorf("ENGRAM_EGRESS_ALLOWED_HOSTS: %w", err))
	}
	if v := c.Egress.Timeout; v != "" {
		if _, err := ParseDurationRange(v, EgressTimeoutFloor, EgressTimeoutCeiling); err != nil {
			errs = append(errs, fmt.Errorf("ENGRAM_EGRESS_TIMEOUT %q: %w", v, err))
		}
	}
	if v := c.Egress.MaxBytes; v != "" {
		if _, err := ParseIntRange(v, EgressMaxBytesMin, EgressMaxBytesMax); err != nil {
			errs = append(errs, fmt.Errorf("ENGRAM_EGRESS_MAX_BYTES %q: %w", v, err))
		}
	}
	return errs
}

// validateFetch checks the fetch keys while a provider is set.
func (c *Config) validateFetch() []error {
	switch c.Fetch.Provider {
	case "":
		return nil
	case FetchProviderBuiltin:
	default:
		return []error{fmt.Errorf("ENGRAM_FETCH_PROVIDER %q: must be empty (off) or %q", c.Fetch.Provider, FetchProviderBuiltin)}
	}
	var errs []error
	if c.Summarize.Model == "" {
		errs = append(errs, errors.New("ENGRAM_FETCH_PROVIDER=builtin requires ENGRAM_SUMMARY_MODEL to be set"))
	}
	if c.Egress.AllowedHosts == "" {
		errs = append(errs, errors.New("ENGRAM_FETCH_PROVIDER=builtin requires ENGRAM_EGRESS_ALLOWED_HOSTS to be set"))
	}
	if _, err := ParseIntRange(c.Fetch.MaxAnswerChars, FetchMaxAnswerCharsMin, FetchMaxAnswerCharsMax); err != nil {
		errs = append(errs, fmt.Errorf("ENGRAM_FETCH_MAX_ANSWER_CHARS %q: %w", c.Fetch.MaxAnswerChars, err))
	}
	if _, err := ParseIntRange(c.Fetch.ReduceInputChars, FetchReduceInputCharsMin, FetchReduceInputCharsMax); err != nil {
		errs = append(errs, fmt.Errorf("ENGRAM_FETCH_REDUCE_INPUT_CHARS %q: %w", c.Fetch.ReduceInputChars, err))
	}
	if _, err := ParseDurationRange(c.Fetch.ReduceTimeout, FetchReduceTimeoutFloor, FetchReduceTimeoutCeiling); err != nil {
		errs = append(errs, fmt.Errorf("ENGRAM_FETCH_REDUCE_TIMEOUT %q: %w", c.Fetch.ReduceTimeout, err))
	}
	return errs
}

// EgressSettings is the parsed egress configuration shared by every caller
// of the outbound guard.
type EgressSettings struct {
	Allow    egress.Allowlist
	Timeout  time.Duration
	MaxBytes int64
}

// EgressSettings returns ENGRAM_EGRESS_ALLOWED_HOSTS, ENGRAM_EGRESS_TIMEOUT
// and ENGRAM_EGRESS_MAX_BYTES, parsed and in range.
func (c *Config) EgressSettings() (EgressSettings, error) {
	allow, err := egress.ParseAllowlist(c.Egress.AllowedHosts)
	if err != nil {
		return EgressSettings{}, fmt.Errorf("ENGRAM_EGRESS_ALLOWED_HOSTS: %w", err)
	}
	timeout, err := ParseDurationRange(c.Egress.Timeout, EgressTimeoutFloor, EgressTimeoutCeiling)
	if err != nil {
		return EgressSettings{}, fmt.Errorf("ENGRAM_EGRESS_TIMEOUT: %w", err)
	}
	maxBytes, err := ParseIntRange(c.Egress.MaxBytes, EgressMaxBytesMin, EgressMaxBytesMax)
	if err != nil {
		return EgressSettings{}, fmt.Errorf("ENGRAM_EGRESS_MAX_BYTES: %w", err)
	}
	return EgressSettings{Allow: allow, Timeout: timeout, MaxBytes: int64(maxBytes)}, nil
}
