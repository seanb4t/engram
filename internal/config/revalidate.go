// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package config

import (
	"fmt"
	"maps"
	"strings"
	"time"
)

// The ranges of the revalidation keys (design D9 of discovery-source-revalidation).
const (
	RevalidateIntervalFloor   = 10 * time.Second
	RevalidateIntervalCeiling = time.Hour
	RevalidateMaxAgeFloor     = time.Hour
	RevalidateMaxAgeCeiling   = 720 * time.Hour
	RevalidateLimitFloor      = time.Hour
	RevalidateLimitCeiling    = 8760 * time.Hour
	RevalidateBatchMin        = 1
	RevalidateBatchMax        = 200
)

// WorkerJobRevalidate is the name of the revalidation job in ENGRAM_WORKER_JOBS.
const WorkerJobRevalidate = "revalidate"

// RevalidateConfig holds the limits of source revalidation. MaxAge and
// NoValidatorLimits are read by the serve role (the mark on use) and the
// worker role (the job). Interval and Batch are read by the worker only.
type RevalidateConfig struct {
	Interval          string `koanf:"interval"`
	MaxAge            string `koanf:"max_age"`
	NoValidatorLimits string `koanf:"no_validator_limits"`
	Batch             string `koanf:"batch"`
}

// defaultNoValidatorLimits is the limit of each media class that
// ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS does not name.
var defaultNoValidatorLimits = map[string]time.Duration{
	"html":  168 * time.Hour,
	"pdf":   2160 * time.Hour,
	"text":  720 * time.Hour,
	"other": 720 * time.Hour,
}

// RevalidateInterval returns ENGRAM_REVALIDATE_INTERVAL, parsed and in range.
func (c *Config) RevalidateInterval() (time.Duration, error) {
	d, err := ParseDurationRange(c.Revalidate.Interval, RevalidateIntervalFloor, RevalidateIntervalCeiling)
	if err != nil {
		return 0, fmt.Errorf("ENGRAM_REVALIDATE_INTERVAL %q: %w", c.Revalidate.Interval, err)
	}
	return d, nil
}

// RevalidateMaxAge returns ENGRAM_REVALIDATE_MAX_AGE, parsed and in range.
func (c *Config) RevalidateMaxAge() (time.Duration, error) {
	d, err := ParseDurationRange(c.Revalidate.MaxAge, RevalidateMaxAgeFloor, RevalidateMaxAgeCeiling)
	if err != nil {
		return 0, fmt.Errorf("ENGRAM_REVALIDATE_MAX_AGE %q: %w", c.Revalidate.MaxAge, err)
	}
	return d, nil
}

// RevalidateBatch returns ENGRAM_REVALIDATE_BATCH, parsed and in range.
func (c *Config) RevalidateBatch() (int, error) {
	n, err := ParseIntRange(c.Revalidate.Batch, RevalidateBatchMin, RevalidateBatchMax)
	if err != nil {
		return 0, fmt.Errorf("ENGRAM_REVALIDATE_BATCH %q: %w", c.Revalidate.Batch, err)
	}
	return n, nil
}

// RevalidateNoValidatorLimits returns the limit of each media class: the
// classes that ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS names, and the default
// of each class it does not name.
func (c *Config) RevalidateNoValidatorLimits() (map[string]time.Duration, error) {
	out := maps.Clone(defaultNoValidatorLimits)
	raw := strings.TrimSpace(c.Revalidate.NoValidatorLimits)
	if raw == "" {
		return out, nil
	}
	seen := map[string]bool{}
	for entry := range strings.SplitSeq(raw, ",") {
		class, value, ok := strings.Cut(strings.TrimSpace(entry), "=")
		class = strings.TrimSpace(class)
		switch {
		case !ok:
			return nil, fmt.Errorf("ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS: entry %q must be class=duration", entry)
		case !knownMediaClass(class):
			return nil, fmt.Errorf("ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS: unknown media class %q (want html, other, pdf or text)", class)
		case seen[class]:
			return nil, fmt.Errorf("ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS: media class %q is named twice", class)
		}
		seen[class] = true
		d, err := ParseDurationRange(strings.TrimSpace(value), RevalidateLimitFloor, RevalidateLimitCeiling)
		if err != nil {
			return nil, fmt.Errorf("ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS %s=%q: %w", class, value, err)
		}
		out[class] = d
	}
	return out, nil
}

// validateRevalidate checks each revalidation key that holds a value. An
// empty value falls back to its registry default at load, so it is not
// checked here. Both roles call it through Validate.
func (c *Config) validateRevalidate() []error {
	var errs []error
	if c.Revalidate.Interval != "" {
		if _, err := c.RevalidateInterval(); err != nil {
			errs = append(errs, err)
		}
	}
	if c.Revalidate.MaxAge != "" {
		if _, err := c.RevalidateMaxAge(); err != nil {
			errs = append(errs, err)
		}
	}
	if _, err := c.RevalidateNoValidatorLimits(); err != nil {
		errs = append(errs, err)
	}
	if c.Revalidate.Batch != "" {
		if _, err := c.RevalidateBatch(); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

func knownMediaClass(class string) bool {
	_, ok := defaultNoValidatorLimits[class]
	return ok
}
