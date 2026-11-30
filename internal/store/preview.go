// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// This file holds the read-only previews of the caller-facing writes: what
// ArchiveAs, RestoreAs, Delete and DeleteAll would do, without doing it. Each
// preview applies the same ownership gate and classification as its write. A
// preview takes no record lock, so the write keeps its own checks.

package store

import (
	"context"
	"errors"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/seanb4t/engram/internal/authz"
	"github.com/seanb4t/engram/internal/telemetry"
)

// PreviewArchive returns the outcome ArchiveAs would give id, and the record
// when the caller can write it. A record the caller cannot write reads as
// ArchiveOutcomeNotFound with ErrNotFound, exactly as ArchiveAs reports it.
func (s *Store) PreviewArchive(ctx context.Context, id string, subj Subject) (ArchiveResult, Memory, error) {
	return s.previewArchiveState(ctx, "PreviewArchive", id, subj, archiveOutcome)
}

// PreviewRestore is PreviewArchive for RestoreAs.
func (s *Store) PreviewRestore(ctx context.Context, id string, subj Subject) (ArchiveResult, Memory, error) {
	return s.previewArchiveState(ctx, "PreviewRestore", id, subj, restoreOutcome)
}

func (s *Store) previewArchiveState(ctx context.Context, op, id string, subj Subject, classify func(Memory) ArchiveOutcome) (res ArchiveResult, cur Memory, err error) {
	ctx, span := tracer.Start(ctx, "store."+op,
		trace.WithAttributes(attribute.String("engram.id", id), attribute.String("engram.owner", ownerOf(subj))))
	defer span.End()
	start := time.Now()
	defer func() {
		telemetry.RecordStoreOp(ctx, op, start, err)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
	}()

	cur, err = s.getWritable(ctx, id, subj, authz.ActionArchive)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ArchiveResult{ID: id, Outcome: ArchiveOutcomeNotFound}, Memory{}, err
		}
		return ArchiveResult{ID: id}, Memory{}, err
	}
	return ArchiveResult{ID: id, Outcome: classify(cur)}, cur, nil
}

// PreviewDelete returns the record Delete would remove, or ErrNotFound when the
// caller cannot delete it.
func (s *Store) PreviewDelete(ctx context.Context, id string, subj Subject) (cur Memory, err error) {
	ctx, span := tracer.Start(ctx, "store.PreviewDelete",
		trace.WithAttributes(attribute.String("engram.id", id), attribute.String("engram.owner", ownerOf(subj))))
	defer span.End()
	start := time.Now()
	defer func() {
		telemetry.RecordStoreOp(ctx, "PreviewDelete", start, err)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
	}()
	return s.getWritable(ctx, id, subj, authz.ActionDelete)
}

// PreviewDeleteAll returns the ids of the records DeleteAll would remove.
func (s *Store) PreviewDeleteAll(ctx context.Context, scope string, subj Subject) (ids []string, err error) {
	ctx, span := tracer.Start(ctx, "store.PreviewDeleteAll", trace.WithAttributes(
		attribute.String("engram.scope", scope),
		attribute.String("engram.owner", ownerOf(subj)),
	))
	defer span.End()
	start := time.Now()
	defer func() {
		telemetry.RecordStoreOp(ctx, "PreviewDeleteAll", start, err)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
	}()

	filter, err := s.deleteAllFilter(ctx, scope, subj)
	if err != nil || filter == nil {
		return nil, err
	}
	// The identity view is the smallest budgeted one; only the id is read.
	err = s.scrollAllPoints(ctx, s.collection, filter, nearDuplicateIdentityView(), func(p *qdrant.RetrievedPoint) error {
		ids = append(ids, p.GetId().GetUuid())
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}
