// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package fetch

import (
	"context"
	"errors"
	"time"

	"github.com/seanb4t/engram/internal/egress"
)

// Builtin fetches through the egress guard and extracts the main text. It
// calls internal/egress and nothing else.
type Builtin struct {
	client *egress.Client
	now    func() time.Time
}

// NewBuiltin returns the built-in provider. A nil now means time.Now.
func NewBuiltin(client *egress.Client, now func() time.Time) *Builtin {
	if now == nil {
		now = time.Now
	}
	return &Builtin{client: client, now: now}
}

// Fetch implements Provider.
func (b *Builtin) Fetch(ctx context.Context, target egress.Target, opts ...egress.GetOption) (Page, error) {
	// The receipt and the response both carry the time at second precision.
	at := b.now().UTC().Truncate(time.Second)
	resp, err := b.client.Get(ctx, target, opts...)
	if err != nil {
		page := Page{URL: target.URL, FetchedAt: at}
		if f, ok := errors.AsType[*egress.Failure](err); ok {
			page.Status, page.FinalURL = f.Status, f.FinalURL
		}
		return page, err
	}
	c := egress.Extract(resp.Body, resp.ContentType, resp.FinalURL)
	return Page{
		URL:          target.URL,
		FinalURL:     resp.FinalURL,
		Status:       resp.Status,
		ETag:         resp.ETag,
		LastModified: resp.LastModified,
		Media:        c.Media,
		Text:         c.Text,
		Hash:         c.Hash,
		FetchedAt:    at,
	}, nil
}
