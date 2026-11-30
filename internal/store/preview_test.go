// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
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
				want, shown, perr := preview(ctx, id, subj)
				// The record the form prints is the stored one.
				if perr == nil {
					if cur, err := s.Get(ctx, id); err != nil || cur.ID != shown.ID || cur.Owner != shown.Owner || (cur.ArchivedAt == nil) != (shown.ArchivedAt == nil) {
						t.Fatalf("%s %s: preview showed %+v, stored %+v (%v)", op, id, shown, cur, err)
					}
				}
				got, werr := write(ctx, id, subj)
				notFoundOrNil(t, perr, werr)
				if want.Outcome != got.Outcome || errors.Is(perr, ErrNotFound) != errors.Is(werr, ErrNotFound) {
					t.Fatalf("%s %s: preview (%q, %v), write (%q, %v)", op, id, want.Outcome, perr, got.Outcome, werr)
				}
			case "delete":
				shown, perr := s.PreviewDelete(ctx, id, subj)
				if perr == nil && shown.ID != id {
					t.Fatalf("delete %s: preview showed %s", id, shown.ID)
				}
				werr := s.Delete(ctx, id, subj)
				notFoundOrNil(t, perr, werr)
				if errors.Is(perr, ErrNotFound) != errors.Is(werr, ErrNotFound) {
					t.Fatalf("delete %s: preview %v, write %v", id, perr, werr)
				}
			case "delete_all":
				before := stored(ctx, t, s, ids)
				want, perr := s.PreviewDeleteAll(ctx, scope, subj)
				werr := s.DeleteAll(ctx, scope, subj)
				if perr != nil || werr != nil {
					t.Fatalf("delete_all: preview %v, write %v", perr, werr)
				}
				after := stored(ctx, t, s, ids)
				got := slices.DeleteFunc(before, func(id string) bool { return slices.Contains(after, id) })
				slices.Sort(got)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Fatalf("delete_all: preview named %v, write deleted %v", want, got)
				}
			}
		}
	})
}

// notFoundOrNil keeps an unrelated failure from reading as agreement.
func notFoundOrNil(t *rapid.T, errs ...error) {
	for _, err := range errs {
		if err != nil && !errors.Is(err, ErrNotFound) {
			t.Fatalf("unexpected error: %v", err)
		}
	}
}

func stored(ctx context.Context, t *rapid.T, s *Store, ids []string) (found []string) {
	for _, id := range ids {
		_, err := s.Get(ctx, id)
		switch {
		case err == nil:
			found = append(found, id)
		case !errors.Is(err, ErrNotFound):
			t.Fatalf("get %s: %v", id, err)
		}
	}
	return found
}
