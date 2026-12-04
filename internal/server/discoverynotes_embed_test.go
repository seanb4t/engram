// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"strings"
	"sync"
	"testing"
)

// textRecorder records each document text it embeds and returns the fixed
// vector of fakeEmbedder, so the write goes through to the store.
type textRecorder struct {
	mu    sync.Mutex
	texts []string
}

func (r *textRecorder) Embed(ctx context.Context, text string) ([]float32, error) {
	r.mu.Lock()
	r.texts = append(r.texts, text)
	r.mu.Unlock()
	return fakeEmbedder{}.Embed(ctx, text)
}

func (r *textRecorder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	return fakeEmbedder{}.EmbedQuery(ctx, text)
}

func (r *textRecorder) last(t *testing.T) string {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.texts) == 0 {
		t.Fatal("the embedder received no document text")
	}
	return r.texts[len(r.texts)-1]
}

// phraseEmbedder maps a text that holds phrase to one direction, a text
// that holds decoy halfway between, and any other text to a near-orthogonal
// direction. A search for phrase ranks a record whose embedded text holds
// phrase above the decoy, and the decoy above every other record.
type phraseEmbedder struct{ phrase, decoy string }

func (p phraseEmbedder) vec(text string) []float32 {
	switch {
	case strings.Contains(text, p.phrase):
		return []float32{1, 0.01, 0}
	case strings.Contains(text, p.decoy):
		return []float32{0.5, 0.5, 0}
	}
	return []float32{0.01, 1, 0}
}

func (p phraseEmbedder) Embed(_ context.Context, text string) ([]float32, error) {
	return p.vec(text), nil
}

func (p phraseEmbedder) EmbedQuery(_ context.Context, text string) ([]float32, error) {
	return p.vec(text), nil
}

func TestDiscoveryQueriesEmbedded(t *testing.T) {
	t.Run("A query term finds the note", func(t *testing.T) {
		f := newNoteFixture(t)
		const phrase = "how do retries back off"
		f.d.em = phraseEmbedder{phrase: phrase, decoy: "pagination"}
		decoy, err := f.store(storeDiscoveryArgs{Content: "a page about pagination", Kind: "source", Citations: urlCites()})
		if err != nil {
			t.Fatalf("store decoy: %v", err)
		}
		note, err := f.store(storeDiscoveryArgs{
			Content: "the client doubles its delay up to a limit", Kind: "source", Citations: urlCites(),
			Queries: []string{phrase},
		})
		if err != nil {
			t.Fatalf("store note: %v", err)
		}
		hits, err := f.d.searchDiscovery(f.ctx, f.c, searchDiscoveryArgs{Query: phrase, Scope: f.scope, K: 1})
		if err != nil {
			t.Fatalf("search: %v", err)
		}
		if len(hits) != 1 || hits[0].ID != note {
			t.Fatalf("hits = %v, want only the note %s (decoy %s)", hits, note, decoy)
		}
	})
	t.Run("A record without queries embeds as before", func(t *testing.T) {
		f := newNoteFixture(t)
		rec := &textRecorder{}
		f.d.em = rec
		if _, err := f.store(storeDiscoveryArgs{
			Content: "the map of the store", Kind: "map", Citations: fileCites(), Tags: []string{"store", "qdrant"},
		}); err != nil {
			t.Fatalf("store: %v", err)
		}
		// The text that the release before this change sent: content, then
		// the tags part.
		const want = "the map of the store\n\ntags: store, qdrant"
		if got := rec.last(t); got != want {
			t.Fatalf("embedded text = %q, want %q", got, want)
		}
	})
	t.Run("A content update keeps the queries in the vector", func(t *testing.T) {
		const queriesPart = "\n\nqueries: why x; how y"
		for name, upd := range map[string]updateArgs{
			"content": {Content: ptr("the page now says z")},
			"tags":    {Tags: &[]string{"z"}},
		} {
			t.Run(name, func(t *testing.T) {
				f := newNoteFixture(t)
				rec := &textRecorder{}
				f.d.em = rec
				id, err := f.store(storeDiscoveryArgs{
					Content: "the page says x", Kind: "source", Citations: urlCites(), Queries: []string{"why x", "how y"},
				})
				if err != nil {
					t.Fatalf("store: %v", err)
				}
				upd.ID = id
				if _, err := f.d.updateMemory(f.ctx, f.c, upd); err != nil {
					t.Fatalf("update: %v", err)
				}
				if got := rec.last(t); !strings.HasSuffix(got, queriesPart) {
					t.Fatalf("embedded text = %q, want a suffix %q", got, queriesPart)
				}
			})
		}
	})
	t.Run("An add_queries update re-embeds with the new query", func(t *testing.T) {
		f := newNoteFixture(t)
		rec := &textRecorder{}
		f.d.em = rec
		id, err := f.store(storeDiscoveryArgs{
			Content: "the page says x", Kind: "source", Citations: urlCites(), Queries: []string{"why x"},
		})
		if err != nil {
			t.Fatalf("store: %v", err)
		}
		embeds := func() int { rec.mu.Lock(); defer rec.mu.Unlock(); return len(rec.texts) }
		stored := embeds()
		if _, err := f.d.updateMemory(f.ctx, f.c, updateArgs{ID: id, AddQueries: []string{"how y"}}); err != nil {
			t.Fatalf("update: %v", err)
		}
		if embeds() == stored {
			t.Fatal("the update embedded nothing, want a re-embed")
		}
		const want = "the page says x\n\nqueries: why x; how y"
		if got := rec.last(t); got != want {
			t.Fatalf("embedded text = %q, want %q", got, want)
		}
	})
}

func ptr[T any](v T) *T { return &v }
