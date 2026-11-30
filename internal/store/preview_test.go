// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// TestStorePreviewMatchesWrite runs each preview and then the write on the same
// records: the outcome a preview promises is the outcome the write gives.
func TestStorePreviewMatchesWrite(t *testing.T) {
	s := newTestStore(t, dialTestClient(t), testCollection("preview"))
	ctx := context.Background()
	if err := s.EnsureCollection(ctx, 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	// Point ids are global to the collection, so they carry the run.
	run := uint32(time.Now().UnixNano())
	var checks atomic.Uint32
	subjects := map[string]Subject{"alice": Authenticated("alice"), "bob": Authenticated("bob"), "anonymous": Anonymous()}
	rapid.Check(t, func(t *rapid.T) {
		n := checks.Add(1)
		scope := fmt.Sprintf("preview-test:%d:%d", run, n)
		defer func() { _ = s.DeleteAllRaw(ctx, scope) }()

		ids := make([]string, 0, 5)
		ids = append(ids, fmt.Sprintf("%08x-%04x-4000-8000-ffffffffffff", run, n)) // never stored
		for i := range rapid.IntRange(1, 4).Draw(t, "records") {
			id := fmt.Sprintf("%08x-%04x-4000-8000-%012x", run, n, i)
			m := Memory{
				ID: id, Content: "v", Scope: scope, CreatedAt: time.Now().UTC(),
				Owner:      rapid.SampledFrom([]string{"alice", "bob", ""}).Draw(t, "owner"),
				Visibility: rapid.SampledFrom([]string{"private", "shared"}).Draw(t, "visibility"),
			}
			if rapid.Bool().Draw(t, "archived") {
				at := time.Now().UTC()
				m.ArchivedAt = &at
			}
			if err := s.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
				t.Fatalf("upsert: %v", err)
			}
			ids = append(ids, id)
		}

		for range rapid.IntRange(1, 6).Draw(t, "steps") {
			subj := subjects[rapid.SampledFrom([]string{"alice", "bob", "anonymous"}).Draw(t, "subject")]
			id := rapid.SampledFrom(ids).Draw(t, "id")
			switch op := rapid.SampledFrom([]string{"archive", "restore", "delete", "delete_all"}).Draw(t, "op"); op {
			case "archive", "restore":
				preview, write := s.PreviewArchive, s.ArchiveAs
				if op == "restore" {
					preview, write = s.PreviewRestore, s.RestoreAs
				}
				want, _, perr := preview(ctx, id, subj)
				got, werr := write(ctx, id, subj)
				if want.Outcome != got.Outcome || errors.Is(perr, ErrNotFound) != errors.Is(werr, ErrNotFound) {
					t.Fatalf("%s %s: preview (%q, %v), write (%q, %v)", op, id, want.Outcome, perr, got.Outcome, werr)
				}
			case "delete":
				_, perr := s.PreviewDelete(ctx, id, subj)
				werr := s.Delete(ctx, id, subj)
				if errors.Is(perr, ErrNotFound) != errors.Is(werr, ErrNotFound) {
					t.Fatalf("delete %s: preview %v, write %v", id, perr, werr)
				}
			case "delete_all":
				before := countStored(ctx, t, s, ids)
				want, perr := s.PreviewDeleteAll(ctx, scope, subj)
				werr := s.DeleteAll(ctx, scope, subj)
				if perr != nil || werr != nil {
					t.Fatalf("delete_all: preview %v, write %v", perr, werr)
				}
				if got := before - countStored(ctx, t, s, ids); got != want {
					t.Fatalf("delete_all: preview counted %d, write deleted %d", want, got)
				}
			}
		}
	})
}

func countStored(ctx context.Context, t *rapid.T, s *Store, ids []string) (n uint64) {
	for _, id := range ids {
		_, err := s.Get(ctx, id)
		switch {
		case err == nil:
			n++
		case !errors.Is(err, ErrNotFound):
			t.Fatalf("get %s: %v", id, err)
		}
	}
	return n
}
