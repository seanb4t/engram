// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/surfaces"
)

var (
	listScope             string
	listCrossSpine        bool
	listLimit             uint64
	listOffset            uint64
	listCategories        []string
	listVisibility        string
	listTags              []string
	listFull              bool
	listCreatedAfter      string
	listCreatedBefore     string
	listPageToken         string
	listCursorMode        bool
	listIncludeArchived   bool
	listIncludeSuperseded bool
	listIncludeScheduled  bool
	listFormerScopes      []string
)

// listCmd is `engram list`, the second of the three D-01 subcommands.
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List memories on a remote engram server",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		// D-01/D-02/D-04 pre-flight guard, fired before any dialing.
		if err := requireScopeUnlessCrossSpine(listScope, listCrossSpine); err != nil {
			return err
		}
		client, format, timeout, err := clientFromFlags(cmd)
		if err != nil {
			return err
		}
		// The deadline comes from clientFromFlags' resolved timeout — the
		// single resolution point (D-05) — never a second resolution here.
		// cmd.Context() is only ever the PARENT of this derived context,
		// never passed to the Connect call directly (E-13).
		ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
		defer cancel()
		resp, err := client.ListMemories(ctx, connect.NewRequest(&engramv1.ListMemoriesRequest{
			Scope:             listScope,
			CrossSpine:        listCrossSpine,
			Limit:             listLimit,
			Offset:            listOffset,
			Categories:        listCategories,
			Visibility:        listVisibility,
			Tags:              listTags,
			Full:              listFull,
			CreatedAfter:      listCreatedAfter,
			CreatedBefore:     listCreatedBefore,
			PageToken:         listPageToken,
			CursorMode:        listCursorMode,
			IncludeArchived:   listIncludeArchived,
			IncludeSuperseded: listIncludeSuperseded,
			IncludeScheduled:  listIncludeScheduled,
			FormerScopes:      listFormerScopes,
		}))
		if err != nil {
			// Do not retry. Return wrapRPCError(err) and let Execute() map
			// it to a process exit code (D-09/D-10).
			return wrapRPCError(err)
		}
		// D-12: return nil regardless of how many memories came back — an
		// empty result set is a legitimate answer, not a failure.
		if format == formatText {
			if err := renderMemoryTable(cmd.OutOrStdout(), resp.Msg.GetMemories(), false); err != nil {
				return err
			}
			// The footer is data (total, next page token), not a
			// diagnostic, so it goes to stdout alongside the table.
			if resp.Msg.GetNextPageToken() != "" {
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "total: %d  next_page_token: %s\n",
					resp.Msg.GetTotal(), resp.Msg.GetNextPageToken())
			} else {
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "total: %d\n", resp.Msg.GetTotal())
			}
			if err != nil {
				return err
			}
			if err := renderRecallFooters(cmd.OutOrStdout(), listCrossSpine, resp.Msg.GetSearchedScopes(), resp.Msg.GetScopesTruncated(), resp.Msg.GetScopesUnknown(), resp.Msg.GetRecallGateHidden()); err != nil {
				return err
			}
			// The migration advisory is the least-related fact on screen,
			// so it reads last. A failed lookup never fails the command
			// (07-06, T-07-19): migrationFooterCounts derives its own
			// bounded context from cmd.Context() via the resolved timeout,
			// never a second full resolution here.
			pending, futureTotal, _ := migrationFooterCounts(cmd.Context(), client, timeout)
			return renderMigrationFooter(cmd.OutOrStdout(), pending, futureTotal)
		}
		return renderJSON(cmd.OutOrStdout(), resp.Msg)
	},
}

func init() {
	addClientFlags(listCmd)
	// The --scope Usage string composes surfaces.RuleByID's declared
	// Sentence verbatim (D-03) rather than restating the rule as a second
	// literal — mirrors client_search.go's identical composition. This
	// cobra file is denylisted by TestClientFilesImportBoundary from
	// importing internal/server, which is exactly why the rule value
	// lives in the stdlib-only internal/surfaces leaf package instead.
	scopeRule, _ := surfaces.RuleByID(surfaces.RuleScopeRequiredUnlessCrossSpine)
	listCmd.Flags().StringVar(&listScope, "scope", "",
		scopeRule.Sentence+"; omit and pass --cross-spine to span every scope you can read; mutually exclusive with --cross-spine")
	listCmd.Flags().BoolVar(&listCrossSpine, "cross-spine", false,
		"span every scope you can read; mutually exclusive with --scope")
	listCmd.Flags().Uint64Var(&listLimit, "limit", 0, "max results per page; 0 resolves to the maximum, 1000; a larger value is rejected")
	// The --offset/--cursor-mode/--page-token Usage strings compose
	// surfaces.RuleByID's declared paging-trio Sentence verbatim (D-03),
	// mirroring the --scope composition above, rather than each restating
	// the mutual-exclusion rule as a separate literal.
	pagingRule, _ := surfaces.RuleByID(surfaces.RulePagingMutuallyExclusive)
	listCmd.Flags().Uint64Var(&listOffset, "offset", 0, "offset-for-UI paging; "+pagingRule.Sentence)
	listCmd.Flags().StringSliceVar(&listCategories, "categories", nil, "category filter (empty = all categories)")
	listCmd.Flags().StringVar(&listVisibility, "visibility", "", `visibility filter: "" (all), "private", or "shared"`)
	listCmd.Flags().StringSliceVar(&listTags, "tags", nil, "tag filter (records must carry ALL listed tags)")
	listCmd.Flags().BoolVar(&listFull, "full", false, "return full content instead of summaries")
	listCmd.Flags().StringVar(&listCreatedAfter, "created-after", "", "RFC3339 inclusive lower bound on created_at")
	listCmd.Flags().StringVar(&listCreatedBefore, "created-before", "", "RFC3339 exclusive upper bound on created_at")
	listCmd.Flags().StringVar(&listPageToken, "page-token", "", "opaque cursor from a previous response's next_page_token; "+pagingRule.Sentence)
	listCmd.Flags().BoolVar(&listCursorMode, "cursor-mode", false, "opt into cursor paging on the first (tokenless) page; "+pagingRule.Sentence)
	listCmd.Flags().BoolVar(&listIncludeArchived, "include-archived", false, "include archived records, which are hidden by default")
	listCmd.Flags().BoolVar(&listIncludeSuperseded, "include-superseded", false, "include superseded records, which are hidden by default")
	listCmd.Flags().BoolVar(&listIncludeScheduled, "include-scheduled", false, "include records outside their validity window (not-yet-active AND already-expired), which are hidden by default")
	listCmd.Flags().StringArrayVar(&listFormerScopes, "former-scope", nil,
		"keep only records that engram scope move took out of this scope; repeat the flag for more scopes (a record must match one of them)")
	// D-07/D-08: the paging trio is mutually exclusive as a declared cobra
	// flag group, validated centrally by rootCmd.PersistentPreRunE calling
	// cmd.ValidateFlagGroups() before RunE ever dials. cobra's flag groups
	// count a *supplied* flag, not its value, so --offset 0 --page-token ""
	// is rejected too (D-08's widened blast radius) — this is what closes
	// the previously-unenforced trio without a fourth hand-rolled guard.
	listCmd.MarkFlagsMutuallyExclusive("offset", "cursor-mode", "page-token")
	// D-07: the second of the three exclusivity claim sites, shared with
	// searchCmd's declaration above — MarkFlagsMutuallyExclusive is a
	// per-Command method, so the group must be declared here too, not just
	// once on searchCmd. requireScopeUnlessCrossSpine (client_common.go)
	// still enforces the surviving asymmetric half.
	listCmd.MarkFlagsMutuallyExclusive("scope", "cross-spine")
	rootCmd.AddCommand(listCmd)
}
