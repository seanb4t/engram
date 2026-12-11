// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// Package fetch defines the provider that fetches one page for fetch_source.
// A provider returns the page and its source facts. It never reduces the page
// and never writes to the store.
package fetch

import (
	"context"
	"time"

	"github.com/seanb4t/engram/internal/egress"
)

// Provider fetches one page that passed the egress target check and the
// allowlist. A failure is an *egress.Failure, so callers read its class with
// errors.As.
type Provider interface {
	Fetch(ctx context.Context, target egress.Target, opts ...egress.GetOption) (Page, error)
}

// Page is one whole answer and the facts the server saw. With a failure it
// holds the URL, the fetch time and, when an answer came, its status and
// final URL.
type Page struct {
	URL          string
	FinalURL     string
	Status       int
	ETag         string
	LastModified string
	Media        egress.MediaClass
	Text         string
	Hash         string
	FetchedAt    time.Time
}
