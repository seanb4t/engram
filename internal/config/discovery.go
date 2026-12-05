// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package config

import (
	"fmt"
	"time"
)

// The ranges of the research-note limits (design D15 of
// discovery-research-notes).
const (
	DiscoveryNegativeMaxTTLFloor        = time.Hour
	DiscoveryNegativeMaxTTLCeiling      = 168 * time.Hour
	DiscoveryNoteMaxContentBytesMin     = 1024
	DiscoveryNoteMaxContentBytesMax     = 65536
	DefaultDiscoveryNegativeMaxTTL      = 72 * time.Hour
	DefaultDiscoveryNoteMaxContentBytes = 8192
)

// DiscoveryConfig holds the limits of the research notes: the ceiling on the
// expiry of a negative note and the content cap of a source or negative note.
type DiscoveryConfig struct {
	NegativeMaxTTL      string `koanf:"negative_max_ttl"`
	NoteMaxContentBytes string `koanf:"note_max_content_bytes"`
}

// DiscoveryNegativeMaxTTL returns ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL, parsed and
// in range. An empty value is the default.
func (c *Config) DiscoveryNegativeMaxTTL() (time.Duration, error) {
	if c.Discovery.NegativeMaxTTL == "" {
		return DefaultDiscoveryNegativeMaxTTL, nil
	}
	d, err := ParseDurationRange(c.Discovery.NegativeMaxTTL, DiscoveryNegativeMaxTTLFloor, DiscoveryNegativeMaxTTLCeiling)
	if err != nil {
		return 0, fmt.Errorf("ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL %q: %w", c.Discovery.NegativeMaxTTL, err)
	}
	return d, nil
}

// DiscoveryNoteMaxContentBytes returns ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES,
// parsed and in range. An empty value is the default.
func (c *Config) DiscoveryNoteMaxContentBytes() (int, error) {
	if c.Discovery.NoteMaxContentBytes == "" {
		return DefaultDiscoveryNoteMaxContentBytes, nil
	}
	n, err := ParseIntRange(c.Discovery.NoteMaxContentBytes, DiscoveryNoteMaxContentBytesMin, DiscoveryNoteMaxContentBytesMax)
	if err != nil {
		return 0, fmt.Errorf("ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES %q: %w", c.Discovery.NoteMaxContentBytes, err)
	}
	return n, nil
}

// validateDiscovery checks each research-note limit.
func (c *Config) validateDiscovery() []error {
	var errs []error
	if _, err := c.DiscoveryNegativeMaxTTL(); err != nil {
		errs = append(errs, err)
	}
	if _, err := c.DiscoveryNoteMaxContentBytes(); err != nil {
		errs = append(errs, err)
	}
	return errs
}
