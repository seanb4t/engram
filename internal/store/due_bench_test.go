// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/qdrant/go-client/qdrant"
)

const (
	benchDueRecords = 4000
	benchDueDue     = 1000
	benchDueOwner   = "bench-due-owner"
	benchDueLead    = 24 * time.Hour
)

// BenchmarkDue measures the due job scan and the due read over a
// collection shaped like production (the record count, the payload size
// and a mix of derived states of BenchmarkFacetTags), first with no due
// record and then with 1000 due records of one owner across twelve
// scopes. Set ENGRAM_BENCH_DUE=1 to run it (task bench:due).
func BenchmarkDue(b *testing.B) {
	if os.Getenv("ENGRAM_BENCH_DUE") == "" {
		b.Skip("set ENGRAM_BENCH_DUE=1 to run (needs Qdrant)")
	}
	ctx := context.Background()
	collection := testCollection("bench_due")
	c := dialTestClient(b)
	_ = c.DeleteCollection(ctx, collection)
	b.Cleanup(func() { _ = c.DeleteCollection(ctx, collection) })
	s := newTestStore(b, c, collection)
	if err := s.EnsureCollection(ctx, 3); err != nil {
		b.Fatal(err)
	}
	now := time.Now().UTC()
	seedBenchDue(b, s, 0, benchDueRecords, now, false)

	cases := []struct {
		name string
		want int
	}{{"empty", 0}, {"due_1000", benchDueDue}}
	for _, tc := range cases {
		if tc.want > 0 {
			seedBenchDue(b, s, benchDueRecords, tc.want, now, true)
		}
		b.Run("scan/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				n := 0
				if err := s.ScanDueUnnoticed(ctx, now, benchDueLead, func(DueCandidate) error { n++; return nil }); err != nil {
					b.Fatal(err)
				}
				if n != tc.want {
					b.Fatalf("scan found %d due records, want %d", n, tc.want)
				}
			}
		})
		b.Run("list/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				items, _, err := s.ListDue(ctx, "", Authenticated(benchDueOwner), benchDueLead, DueListOptions{Limit: MaxRecallLimit})
				if err != nil {
					b.Fatal(err)
				}
				if len(items) != tc.want {
					b.Fatalf("list found %d due records, want %d", len(items), tc.want)
				}
			}
		})
	}
}

// seedBenchDue writes n records from index first. With due false, no
// record is due: a twentieth is archived, a twentieth superseded and a
// twentieth not yet revealed, and the rest carry no window. With due true,
// every record was revealed an hour ago and belongs to benchDueOwner.
func seedBenchDue(b *testing.B, s *Store, first, n int, now time.Time, due bool) {
	b.Helper()
	ctx := context.Background()
	r := rand.New(rand.NewPCG(1078, uint64(first)))
	owners := []string{benchDueOwner, "bench-due-b", "bench-due-c"}
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	superseder := "00000000-0000-0000-0000-000000001078"
	points := make([]*qdrant.PointStruct, 0, n)
	for i := first; i < first+n; i++ {
		m := Memory{
			ID:        fmt.Sprintf("00000000-0000-4000-8000-%012d", i),
			Content:   strings.Repeat("x", 800+r.IntN(3400)),
			Summary:   strings.Repeat("s", 200),
			Scope:     fmt.Sprintf("repo:bench/%02d", i%12),
			Owner:     owners[i%len(owners)],
			Category:  "gotcha",
			CreatedAt: now.Add(-time.Duration(i) * time.Minute),
		}
		switch {
		case due:
			m.Owner = benchDueOwner
			m.NotBefore = &past
		case i%20 == 1:
			m.ArchivedAt = &past
		case i%20 == 2:
			m.SupersededBy = &superseder
		case i%20 == 4:
			m.NotBefore = &future
		}
		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewID(m.ID),
			Vectors: qdrant.NewVectors(r.Float32(), r.Float32(), r.Float32()),
			Payload: qdrant.NewValueMap(payload(m)),
		})
	}
	for start := 0; start < len(points); start += 500 {
		end := min(start+500, len(points))
		if _, err := s.client.Upsert(ctx, &qdrant.UpsertPoints{
			CollectionName: s.collection, Wait: qdrant.PtrOf(true), Points: points[start:end],
		}); err != nil {
			b.Fatal(err)
		}
	}
}
