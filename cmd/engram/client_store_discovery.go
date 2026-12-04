// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
)

var (
	storeDiscoveryContent    string
	storeDiscoveryKind       string
	storeDiscoveryCitations  []string
	storeDiscoveryScope      string
	storeDiscoveryTags       []string
	storeDiscoverySummary    string
	storeDiscoveryID         string
	storeDiscoveryQueries    []string
	storeDiscoveryProviders  []string
	storeDiscoveryNotAfter   string
	storeDiscoverySupersedes []string
)

// storeDiscoveryCmd is `engram store-discovery`, the client-tier verb over
// the StoreDiscovery RPC: a citation-backed discovery in a discovery:*
// scope, the same write the store_discovery MCP tool makes. --id replaces
// an existing discovery in place. Every rejection (missing citations, a
// kind outside map, fact, source and negative, a non-discovery scope)
// comes from the shared server-side core with its field=/hint= envelope.
var storeDiscoveryCmd = &cobra.Command{
	Use:   "store-discovery",
	Short: "Store a citation-backed discovery in a discovery scope",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		if storeDiscoveryContent == "" {
			return usageErrorf("field=content hint=required: --content is required")
		}
		citations, err := parseCitationFlags(storeDiscoveryCitations)
		if err != nil {
			return err
		}
		notAfter, err := parseWindowBound("not_after", storeDiscoveryNotAfter)
		if err != nil {
			return err
		}
		client, format, timeout, err := clientFromFlags(cmd)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
		defer cancel()
		resp, err := client.StoreDiscovery(ctx, connect.NewRequest(&engramv1.StoreDiscoveryRequest{
			Content:    storeDiscoveryContent,
			Kind:       storeDiscoveryKind,
			Citations:  citations,
			Scope:      storeDiscoveryScope,
			Tags:       storeDiscoveryTags,
			Summary:    storeDiscoverySummary,
			Id:         storeDiscoveryID,
			Queries:    storeDiscoveryQueries,
			Providers:  storeDiscoveryProviders,
			NotAfter:   notAfter,
			Supersedes: storeDiscoverySupersedes,
		}))
		if err != nil {
			return wrapRPCError(err)
		}
		if format == formatText {
			return renderIDLine(cmd.OutOrStdout(), "stored discovery", resp.Msg.GetShortId(), resp.Msg.GetId())
		}
		return renderJSON(cmd.OutOrStdout(), resp.Msg)
	},
}

func init() {
	addClientFlags(storeDiscoveryCmd)
	storeDiscoveryCmd.Flags().StringVar(&storeDiscoveryContent, "content", "", "discovery content (required)")
	storeDiscoveryCmd.Flags().StringVar(&storeDiscoveryKind, "kind", "", `discovery kind: "map", "fact", "source" or "negative" (required)`)
	storeDiscoveryCmd.Flags().StringSliceVar(&storeDiscoveryCitations, "citation", nil,
		"citation as <kind>:<ref> (kind: file, commit, url or repo); repeatable; at least one is required, except on a negative")
	storeDiscoveryCmd.Flags().StringArrayVar(&storeDiscoveryQueries, "query", nil,
		"a question this discovery answers, embedded with the content; repeatable; at most 32; required on a negative")
	storeDiscoveryCmd.Flags().StringArrayVar(&storeDiscoveryProviders, "provider", nil,
		"a tool that searched and found nothing; repeatable; at most 16; required on a negative and rejected on other kinds")
	storeDiscoveryCmd.Flags().StringVar(&storeDiscoveryNotAfter, "not-after", "",
		"RFC3339 expiry; required on a negative, within the operator ceiling")
	storeDiscoveryCmd.Flags().StringSliceVar(&storeDiscoverySupersedes, "supersedes", nil,
		"id of a discovery this one replaces with history; repeatable; not with --id")
	storeDiscoveryCmd.Flags().StringVar(&storeDiscoveryScope, "scope", "", "discovery scope: discovery:repo:<repo>, or discovery:user for your own (required)")
	storeDiscoveryCmd.Flags().StringSliceVar(&storeDiscoveryTags, "tags", nil, "tags to attach to the discovery")
	storeDiscoveryCmd.Flags().StringVar(&storeDiscoverySummary, "summary", "", "client-authored summary")
	storeDiscoveryCmd.Flags().StringVar(&storeDiscoveryID, "id", "", "id (full UUID or short id) of an existing discovery to replace in place; omit to create")
	rootCmd.AddCommand(storeDiscoveryCmd)
}
