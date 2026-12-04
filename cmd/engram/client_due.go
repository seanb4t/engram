// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
)

var (
	dueScope       string
	dueKind        string
	dueTags        []string
	dueIncludeAck  bool
	dueLimit       uint64
	dueCursor      string
	dueSnoozeUntil string
	dueSnoozeFor   time.Duration
)

// dueCmd is `engram due`, the client-tier verb over the ListDue RPC: the
// caller's own due records across every scope they own, or one scope with
// --scope, the same read the list_due MCP tool makes. Its three
// subcommands are the actions of the MarkDue RPC. None of them previews,
// because none deletes or overwrites content.
var dueCmd = &cobra.Command{
	Use:   "due",
	Short: "List your due records: revealed, expiring or expired reminders and handoffs",
	Args:  noPositionalArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		client, format, timeout, err := clientFromFlags(cmd)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
		defer cancel()
		resp, err := client.ListDue(ctx, connect.NewRequest(&engramv1.ListDueRequest{
			Scope:               dueScope,
			Kind:                dueKind,
			Tags:                dueTags,
			IncludeAcknowledged: dueIncludeAck,
			Limit:               dueLimit,
			PageToken:           dueCursor,
		}))
		if err != nil {
			return wrapRPCError(err)
		}
		if format != formatText {
			return renderJSON(cmd.OutOrStdout(), resp.Msg)
		}
		return renderDueTable(cmd.OutOrStdout(), resp.Msg)
	},
}

// renderDueTable renders one row per due record, then the cursor of the
// next page when there is one.
func renderDueTable(w io.Writer, msg *engramv1.ListDueResponse) error {
	if len(msg.GetRecords()) == 0 && msg.GetNextPageToken() == "" {
		_, err := fmt.Fprintln(w, "no record is due")
		return err
	}
	mems := make([]*engramv1.Memory, len(msg.GetRecords()))
	for i, r := range msg.GetRecords() {
		mems[i] = r.GetMemory()
	}
	if err := writeExternalNotices(w, mems); err != nil {
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprint(tw, "SHORT_ID\tSCOPE\tDUE_KIND\tDUE_AT\tSUMMARY\n"); err != nil {
		return err
	}
	for _, r := range msg.GetRecords() {
		m := r.GetMemory()
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", m.GetShortId(), sanitizeViewValue(m.GetScope()),
			r.GetDueKind(), r.GetDueAt(), truncateSummary(m.GetSummary(), 80)); err != nil {
			return err
		}
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if next := msg.GetNextPageToken(); next != "" {
		if _, err := fmt.Fprintf(w, "next_page_token: %s\n", sanitizeViewValue(next)); err != nil {
			return err
		}
	}
	return nil
}

// markDueRun calls MarkDue once with ids in the caller's order and renders
// one outcome per id.
func markDueRun(cmd *cobra.Command, ids []string, action, until string) error {
	client, format, timeout, err := clientFromFlags(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
	defer cancel()
	resp, err := client.MarkDue(ctx, connect.NewRequest(&engramv1.MarkDueRequest{Ids: ids, Action: action, Until: until}))
	if err != nil {
		return wrapRPCError(err)
	}
	return renderBatchOutcomes(cmd, format, "due "+action, len(resp.Msg.GetResults()), resp.Msg)
}

var dueAckCmd = &cobra.Command{
	Use:   "ack <id>...",
	Short: "Acknowledge due records until their due kind changes",
	Args:  atLeastOneID,
	RunE: func(cmd *cobra.Command, args []string) error {
		return markDueRun(cmd, args, "acknowledge", "")
	},
}

var dueSnoozeCmd = &cobra.Command{
	Use:   "snooze <id>...",
	Short: "Move the reveal time of due records to a later time",
	Args:  atLeastOneID,
	RunE: func(cmd *cobra.Command, args []string) error {
		until, err := snoozeUntil(cmd)
		if err != nil {
			return err
		}
		return markDueRun(cmd, args, "snooze", until)
	},
}

// snoozeUntil resolves exactly one of --until and --for to an RFC 3339
// time, before any request is built.
func snoozeUntil(cmd *cobra.Command) (string, error) {
	hasUntil, hasFor := cmd.Flags().Changed("until"), cmd.Flags().Changed("for")
	switch {
	case hasUntil && hasFor:
		return "", usageErrorf("--until and --for are mutually exclusive: give exactly one")
	case !hasUntil && !hasFor:
		return "", usageErrorf("snooze needs exactly one of --until or --for")
	case hasFor && dueSnoozeFor <= 0:
		return "", usageErrorf("--for %s must be a positive duration", dueSnoozeFor)
	case hasFor:
		return cliNow().Add(dueSnoozeFor).UTC().Format(time.RFC3339), nil
	}
	return dueSnoozeUntil, nil
}

var dueDoneCmd = &cobra.Command{
	Use:   "done <id>...",
	Short: "Mark due records done, so they are never due again",
	Args:  atLeastOneID,
	RunE: func(cmd *cobra.Command, args []string) error {
		return markDueRun(cmd, args, "done", "")
	},
}

func init() {
	for _, c := range []*cobra.Command{dueCmd, dueAckCmd, dueSnoozeCmd, dueDoneCmd} {
		addClientFlags(c)
	}
	f := dueCmd.Flags()
	f.StringVar(&dueScope, "scope", "", "one scope to read; omit to read every scope you own")
	f.StringVar(&dueKind, "kind", "", `one due kind: "revealed", "expiring" or "expired"; omit for all three`)
	f.StringSliceVar(&dueTags, "tag", nil, "tag filter (records must carry ALL listed tags); repeatable")
	f.BoolVar(&dueIncludeAck, "include-acknowledged", false, "also list records acknowledged in their current kind")
	f.Uint64Var(&dueLimit, "limit", 0, "max results per page; 0 resolves to the default, 20; a value above the maximum, 1000, is rejected")
	f.StringVar(&dueCursor, "cursor", "", "opaque cursor from a previous response's next_page_token")
	dueSnoozeCmd.Flags().StringVar(&dueSnoozeUntil, "until", "", "RFC3339 time after now and before the record's not_after; exactly one of --until or --for")
	dueSnoozeCmd.Flags().DurationVar(&dueSnoozeFor, "for", 0, "a duration from now, for example 2h; exactly one of --until or --for")
	dueCmd.AddCommand(dueAckCmd, dueSnoozeCmd, dueDoneCmd)
	rootCmd.AddCommand(dueCmd)
}
