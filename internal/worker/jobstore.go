// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package worker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/seanb4t/engram/internal/store"
)

// ErrKeyNotAllowed rejects a job write that names a key outside the
// allowlist of the job.
var ErrKeyNotAllowed = errors.New("key is outside the job allowlist")

// JobStore is the only write surface that a job gets (design D3): it stamps
// server-owned keys. It has no method that creates, upserts, supersedes,
// archives, restores or deletes a record, so no job can call one.
// TestJobStoreMethodSet pins this set. Each job reads through its own scan
// interface, so a new job adds a reader and leaves JobStore as it is.
type JobStore interface {
	SetServerFields(ctx context.Context, id string, match store.Match, fields map[string]any) error
}

// DueScanner is the read of the due job.
type DueScanner interface {
	ScanDueUnnoticed(ctx context.Context, now time.Time, lead time.Duration, fn func(store.DueCandidate) error) error
}

// DueStore is the store that the due job gets: its scan and the job write.
type DueStore interface {
	DueScanner
	JobStore
}

// dueJobKey reports whether the due job may write key. The allowlist is
// code: no setting and no flag reads into it, so no configuration can
// widen it. TestJobStoreAllowlist pins it.
func dueJobKey(key string) bool {
	switch key {
	case store.DueNoticedKindKey, store.DueNoticedAtKey:
		return true
	}
	return false
}

// RevalidateScanner is the read of the revalidation job: the open marks,
// oldest first.
type RevalidateScanner interface {
	ListMarked(ctx context.Context, limit int) ([]store.Memory, error)
}

// RevalidateStore is the store that the revalidation job gets: its scan and
// the job write.
type RevalidateStore interface {
	RevalidateScanner
	JobStore
}

// revalidateJobKey reports whether the revalidation job may write key
// (design D5 of discovery-source-revalidation). The allowlist is code, as
// dueJobKey is. TestJobStoreAllowlist pins it.
func revalidateJobKey(key string) bool {
	switch key {
	case store.URLPinsKey, store.StaleAtKey, store.StaleReasonKey, store.RevalidateRequestedAtKey, store.RevalidatedAtKey:
		return true
	}
	return false
}

// limitedStore is a JobStore that rejects a write with any key outside its
// allowlist before the write reaches the store.
type limitedStore struct {
	backend JobStore
	allowed func(string) bool
}

// dueJobStore wraps backend in the allowlist of the due job. DueJob applies
// it itself, so no caller can hand the job an unlimited write.
func dueJobStore(backend JobStore) JobStore {
	return limitedStore{backend: backend, allowed: dueJobKey}
}

// revalidateJobStore wraps backend in the allowlist of the revalidation
// job. RevalidateJob applies it itself.
func revalidateJobStore(backend JobStore) JobStore {
	return limitedStore{backend: backend, allowed: revalidateJobKey}
}

func (l limitedStore) SetServerFields(ctx context.Context, id string, match store.Match, fields map[string]any) error {
	if len(fields) == 0 {
		return fmt.Errorf("worker job store: no field to write: %w", ErrKeyNotAllowed)
	}
	for k := range fields {
		if !l.allowed(k) {
			return fmt.Errorf("worker job store: %q: %w", k, ErrKeyNotAllowed)
		}
	}
	return l.backend.SetServerFields(ctx, id, match, fields)
}
