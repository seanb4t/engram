// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// Package egress holds the rules for every server request to a URL that a
// caller supplies: the allowlist, the canonical URL, the address guard, the
// bounds on each response and the closed set of failure classes.
package egress

import (
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"github.com/nationallibraryofnorway/whatwg-url/canonicalizer"
	"github.com/nationallibraryofnorway/whatwg-url/url"
)

// MaxURLBytes bounds a caller URL before it is parsed.
const MaxURLBytes = 2048

// TargetHint names why a caller URL was refused. The values are the hint
// codes of the server's argument errors.
type TargetHint string

// The target hints.
const (
	HintRequired TargetHint = "required"
	HintTooLong  TargetHint = "too_long"
	HintFormat   TargetHint = "format"
	HintEnum     TargetHint = "enum"
)

// TargetError is a refused caller URL. Its Detail never holds the URL.
type TargetError struct {
	Hint   TargetHint
	Detail string
}

func (e *TargetError) Error() string { return string(e.Hint) + ": " + e.Detail }

func targetErr(h TargetHint, detail string) error { return &TargetError{Hint: h, Detail: detail} }

// Target is a caller URL that passed the shape checks, in canonical form.
type Target struct {
	URL  string
	Host string
}

// trimDot removes one trailing dot of a host.
func trimDot(_ *url.Url, host string) string { return strings.TrimSuffix(host, ".") }

// profile parses by the WHATWG URL Standard, drops the fragment and the
// trailing dot of the host, and keeps the query as sent.
var profile = canonicalizer.WhatWg().Then(canonicalizer.RemoveFragment, canonicalizer.RewriteHostname(trimDot))

// Shape runs the checks that need no allowlist: presence, length, parse,
// scheme, port and user information. ports lists the ports a test allows in
// place of 443; nil means 443 only.
func Shape(raw string, ports []int) (Target, error) {
	switch {
	case raw == "":
		return Target{}, targetErr(HintRequired, "url is required")
	case len(raw) > MaxURLBytes:
		return Target{}, targetErr(HintTooLong, fmt.Sprintf("url must be at most %d bytes", MaxURLBytes))
	}
	u, err := profile.Parse(raw)
	if err != nil {
		return Target{}, targetErr(HintFormat, "url must parse as a URL")
	}
	if u.Scheme() != "https" {
		return Target{}, targetErr(HintFormat, "url must use https")
	}
	if u.Username() != "" || u.Password() != "" {
		return Target{}, targetErr(HintFormat, "url must carry no user information")
	}
	if !portAllowed(u.Port(), ports) {
		return Target{}, targetErr(HintFormat, "url must use port 443")
	}
	if u.Hostname() == "" {
		return Target{}, targetErr(HintFormat, "url must name a host")
	}
	return Target{URL: u.Href(true), Host: u.Hostname()}, nil
}

func portAllowed(port string, ports []int) bool {
	if port == "" {
		return ports == nil || slices.Contains(ports, 443)
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		return false
	}
	if ports == nil {
		return n == 443
	}
	return slices.Contains(ports, n)
}

// Allowlist is the set of canonical hosts the server may request.
type Allowlist struct {
	hosts map[string]struct{}
}

// ParseAllowlist reads a comma list of host names. An empty list is valid and
// allows nothing. Each entry must be a canonical host name: not empty, no
// surrounding space, no wildcard, no IP address, and equal to its own
// canonical form.
func ParseAllowlist(list string) (Allowlist, error) {
	a := Allowlist{hosts: map[string]struct{}{}}
	if list == "" {
		return a, nil
	}
	for entry := range strings.SplitSeq(list, ",") {
		if err := checkEntry(entry); err != nil {
			return Allowlist{}, fmt.Errorf("entry %q: %w", entry, err)
		}
		a.hosts[entry] = struct{}{}
	}
	return a, nil
}

// TestAllowlist builds an allowlist with no entry rules, so that a test can
// allow a loopback IP literal. No configuration key reaches it.
func TestAllowlist(hosts ...string) Allowlist {
	a := Allowlist{hosts: map[string]struct{}{}}
	for _, h := range hosts {
		a.hosts[h] = struct{}{}
	}
	return a
}

// Hosts returns the entries of the allowlist, sorted.
func (a Allowlist) Hosts() []string {
	return slices.Sorted(maps.Keys(a.hosts))
}

func checkEntry(entry string) error {
	switch {
	case entry == "":
		return fmt.Errorf("must not be empty")
	case strings.TrimSpace(entry) != entry:
		return fmt.Errorf("must have no surrounding space")
	case strings.Contains(entry, "*"):
		return fmt.Errorf("must not be a wildcard")
	case strings.ContainsAny(entry, "[]"):
		return fmt.Errorf("must not be an IP address")
	}
	if _, err := netip.ParseAddr(entry); err == nil {
		return fmt.Errorf("must not be an IP address")
	}
	u, err := profile.Parse("https://" + entry + "/")
	if err != nil || u.Hostname() != entry || u.Port() != "" || u.Href(true) != "https://"+entry+"/" {
		return fmt.Errorf("must be a lower-case host name with no scheme, port or path")
	}
	if u.IsIPv4() || u.IsIPv6() {
		return fmt.Errorf("must not be an IP address")
	}
	return nil
}

// Empty reports whether the allowlist holds no host.
func (a Allowlist) Empty() bool { return len(a.hosts) == 0 }

// Check refuses a target whose canonical host is not an entry.
func (a Allowlist) Check(t Target) error {
	if _, ok := a.hosts[t.Host]; !ok {
		return targetErr(HintEnum, "url host must be on the operator allowlist")
	}
	return nil
}

// Admit runs Shape, then Check: the one admit rule for a caller URL that the
// server may request. ports is the Shape test seam; nil means 443 only.
func (a Allowlist) Admit(raw string, ports []int) (Target, error) {
	t, err := Shape(raw, ports)
	if err != nil {
		return Target{}, err
	}
	if err := a.Check(t); err != nil {
		return Target{}, err
	}
	return t, nil
}
