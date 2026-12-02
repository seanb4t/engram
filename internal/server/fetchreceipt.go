// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const (
	// receiptKeyLabel separates the receipt key from every other key derived
	// from ui.cookie_key.
	receiptKeyLabel = "engram-fetch-receipt-v1"
	receiptVersion  = 1
	receiptPrefix   = "v1."
)

// fetchReceipt is what the server saw for one fetch. It is signed, not
// encrypted: it names only the caller and what the caller asked for, and
// only the caller receives it.
type fetchReceipt struct {
	V            int       `json:"v"`
	Owner        string    `json:"owner"`
	URL          string    `json:"url"`
	FinalURL     string    `json:"final_url"`
	Status       int       `json:"status"`
	ETag         string    `json:"etag,omitempty"`
	LastModified string    `json:"last_modified,omitempty"`
	ContentHash  string    `json:"content_hash,omitempty"`
	MediaClass   string    `json:"media_class,omitempty"`
	FetchedAt    time.Time `json:"fetched_at"`
}

// receiptSigner issues and verifies fetch receipts.
type receiptSigner struct {
	token signedToken
}

func newReceiptSigner(cookieKey []byte) (*receiptSigner, error) {
	t, err := newSignedToken(cookieKey, receiptKeyLabel)
	if err != nil {
		return nil, err
	}
	return &receiptSigner{token: t}, nil
}

// issueReceipt returns the signed token for r.
func (s *receiptSigner) issueReceipt(r fetchReceipt) (string, error) {
	r.V = receiptVersion
	payload, err := json.Marshal(r)
	if err != nil {
		return "", fmt.Errorf("encode fetch receipt: %w", err)
	}
	return receiptPrefix + s.token.seal(payload), nil
}

// verifyReceipt returns the payload of a token that issueReceipt made with
// the same key. It refuses every other token, and an unknown version.
func (s *receiptSigner) verifyReceipt(token string) (fetchReceipt, bool) {
	rest, ok := strings.CutPrefix(token, receiptPrefix)
	if !ok {
		return fetchReceipt{}, false
	}
	payload, ok := s.token.open(rest)
	if !ok {
		return fetchReceipt{}, false
	}
	var r fetchReceipt
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil || r.V != receiptVersion {
		return fetchReceipt{}, false
	}
	return r, true
}
