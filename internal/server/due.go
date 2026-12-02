// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// This file is the shared core of the due read and the owner verbs
// (server-worker-due-detection D7, D8): the list_due and mark_due MCP tools
// and the ListDue and MarkDue Connect RPCs call it, as archive.go is for
// archive and restore. Authz stays in the store: ListDue reads only the
// caller's own records, and MarkDue goes through the owner write gate.

package server

import (
	"cmp"
	"context"
	"errors"
	"time"

	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/surfaces"
)

// defaultDueExpiryLead is the registry default of ENGRAM_DUE_EXPIRY_LEAD.
// expiryLead falls back to it when dueLead is zero, as in a deps literal
// of a test.
const defaultDueExpiryLead = 24 * time.Hour

func (d *deps) expiryLead() time.Duration {
	return cmp.Or(d.dueLead, defaultDueExpiryLead)
}

type listDueArgs struct {
	Scope               string   `json:"scope,omitempty" jsonschema:"one scope to read; omit to read every scope you own records in"`
	Kind                string   `json:"kind,omitempty" jsonschema:"revealed | expiring | expired; omit for all three"`
	Tags                []string `json:"tags,omitempty" jsonschema:"a record must carry every listed tag"`
	IncludeAcknowledged bool     `json:"include_acknowledged,omitempty" jsonschema:"also return records you acknowledged in their current kind"`
	Limit               uint64   `json:"limit,omitempty" jsonschema:"max records to return (default 20)"`
	Cursor              string   `json:"cursor,omitempty" jsonschema:"opaque pagination cursor from a prior next_cursor; omit for the first page"`
}

// dueRecord is one due record as both lanes render it: the summary view of
// the record plus its due state.
type dueRecord struct {
	store.Memory
	DueKind      string     `json:"due_kind"`
	DueAt        time.Time  `json:"due_at"`
	Acknowledged bool       `json:"acknowledged"`
	NoticedAt    *time.Time `json:"noticed_at,omitempty"`
}

type coreDueResult struct {
	Records    []dueRecord
	NextCursor string
}

func (d *deps) listDue(ctx context.Context, c caller, a listDueArgs) (coreDueResult, error) {
	if err := rejectOverMaximumCount("limit", a.Limit); err != nil {
		return coreDueResult{}, err
	}
	kind := store.DueKind(a.Kind)
	if kind != "" && !kind.Valid() {
		return coreDueResult{}, argErrf(classMalformed, HintEnum, "kind", "kind must be one of revealed|expiring|expired")
	}
	items, next, err := d.st.ListDue(ctx, a.Scope, c.Subj, d.expiryLead(), store.DueListOptions{
		Kind: kind, Tags: a.Tags, IncludeAcknowledged: a.IncludeAcknowledged, Limit: a.Limit, Cursor: a.Cursor,
	})
	if errors.Is(err, store.ErrInvalidCursor) {
		return coreDueResult{}, argErrf(classMalformed, HintFormat, "cursor", "cursor must be a next_cursor from a prior call")
	}
	if err != nil {
		return coreDueResult{}, err
	}
	out := make([]dueRecord, 0, len(items))
	for _, it := range items {
		out = append(out, dueRecord{Memory: it.Memory, DueKind: string(it.Kind), DueAt: it.DueAt, Acknowledged: it.Acknowledged, NoticedAt: it.NoticedAt})
	}
	return coreDueResult{Records: out, NextCursor: next}, nil
}

type markDueArgs struct {
	IDs    []string `json:"ids,omitempty" jsonschema:"1 to 1000 ids to act on, each the memory's full UUID or its short_id"`
	Action string   `json:"action,omitempty" jsonschema:"acknowledge | snooze | done"`
	Until  string   `json:"until,omitempty" jsonschema:"RFC3339 time after now; required for snooze, rejected for other actions"`
}

// parseMarkDueArgs checks a mark_due call before any store read, in this
// order: ids, action, then until. Both lanes call it, so a rejection is the
// same envelope on MCP and Connect.
func parseMarkDueArgs(a markDueArgs, now time.Time) (store.DueAction, time.Time, error) {
	if err := validateArchiveIDs(a.IDs); err != nil {
		return "", time.Time{}, err
	}
	if a.Action == "" {
		return "", time.Time{}, argErrf(classMalformed, HintRequired, "action", "action is required")
	}
	action := store.DueAction(a.Action)
	if !action.Valid() {
		return "", time.Time{}, argErrf(classMalformed, HintEnum, "action", "action must be one of acknowledge|snooze|done")
	}
	if action != store.DueSnooze {
		if a.Until != "" {
			rule, _ := surfaces.RuleByID(surfaces.RuleMarkDueUntilOnlyForSnooze)
			return "", time.Time{}, conditionalErrf(classMalformed, rule)
		}
		return action, time.Time{}, nil
	}
	if a.Until == "" {
		rule, _ := surfaces.RuleByID(surfaces.RuleMarkDueSnoozeRequiresUntil)
		return "", time.Time{}, conditionalErrf(classMalformed, rule)
	}
	until, err := time.Parse(time.RFC3339, a.Until)
	if err != nil {
		return "", time.Time{}, argErrf(classMalformed, HintFormat, "until", "until must be RFC3339")
	}
	if err := rejectNotFuture("until", until, now); err != nil {
		return "", time.Time{}, err
	}
	return action, until, nil
}

// markDue is the batch core of mark_due and MarkDue. It loops the ids in
// order, as archiveBatch does. An id that does not resolve, or that the
// caller does not own, reads not_found with no canonical id. Any other
// error aborts the call, and the ids already done keep their new state.
func (d *deps) markDue(ctx context.Context, c caller, a markDueArgs) ([]archiveResult, error) {
	action, until, err := parseMarkDueArgs(a, d.clock())
	if err != nil {
		return nil, err
	}
	out := make([]archiveResult, 0, len(a.IDs))
	for _, token := range a.IDs {
		id, err := d.st.ResolvePointID(ctx, token)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrAmbiguousShortID) {
				out = append(out, archiveResult{Requested: token, Outcome: string(store.DueOutcomeNotFound)})
				continue
			}
			return nil, err
		}
		res, err := d.st.MarkDue(ctx, id, c.Subj, action, until, d.expiryLead())
		if errors.Is(err, store.ErrNotFound) {
			out = append(out, archiveResult{Requested: token, Outcome: string(store.DueOutcomeNotFound)})
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, archiveResult{Requested: token, ID: id, Outcome: string(res)})
	}
	return out, nil
}
