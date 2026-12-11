// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/surfaces"
)

var (
	searchDiscoveryQuery string
	searchDiscoveryURL   string
	searchDiscoveryScope string
	searchDiscoveryK     uint64
)

// searchDiscoveryCmd is `engram search-discovery`, the client-tier verb
// over the SearchDiscoveries RPC: semantic search over the discovery pool
// in one discovery:* scope — the same read the search_discovery MCP tool
// makes, with archived and superseded discoveries absent on both lanes.
// The text lane renders the whole response through the operator view, so
// each discovery's kind, citations and score are shown.
var searchDiscoveryCmd = &cobra.Command{
	Use:   "search-discovery",
	Short: "Search citation-backed discoveries in a discovery scope",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		if searchDiscoveryQuery == "" && searchDiscoveryURL == "" {
			return usageErrorf("field=query hint=required: --query or --url is required")
		}
		client, format, timeout, err := clientFromFlags(cmd)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
		defer cancel()
		resp, err := client.SearchDiscoveries(ctx, connect.NewRequest(&engramv1.SearchDiscoveriesRequest{
			Query: searchDiscoveryQuery,
			Url:   searchDiscoveryURL,
			Scope: searchDiscoveryScope,
			K:     searchDiscoveryK,
		}))
		if err != nil {
			return wrapRPCError(err)
		}
		if format == formatText {
			if err := writeExternalNotices(cmd.OutOrStdout(), resp.Msg.GetDiscoveries()); err != nil {
				return err
			}
			headline := fmt.Sprintf("discoveries: %d", len(resp.Msg.GetDiscoveries()))
			doc, err := discoveriesView(resp.Msg, time.Now())
			if err != nil {
				return err
			}
			return renderOperatorView(cmd.OutOrStdout(), headline, doc)
		}
		return renderJSON(cmd.OutOrStdout(), resp.Msg)
	},
}

func init() {
	addClientFlags(searchDiscoveryCmd)
	searchDiscoveryCmd.Flags().StringVar(&searchDiscoveryQuery, "query", "", "search query; required unless --url")
	queryOrURL, _ := surfaces.RuleByID(surfaces.RuleSearchDiscoveryQueryOrURL)
	searchDiscoveryCmd.Flags().StringVar(&searchDiscoveryURL, "url", "", "look up discoveries cited to this exact URL in every discovery scope you can read; "+queryOrURL.Sentence)
	searchDiscoveryCmd.Flags().StringVar(&searchDiscoveryScope, "scope", "", "discovery scope (discovery:repo:<repo>); omit to span every discovery scope you can read")
	searchDiscoveryCmd.Flags().Uint64Var(&searchDiscoveryK, "k", 0, "max results; 0 resolves to the default, 20 for --query and 8 for --url; a value above the maximum, 1000, is rejected")
	rootCmd.AddCommand(searchDiscoveryCmd)
}

// discoveriesView is the operator view document of a search-discovery
// response: its protojson form, with each discovery that carries derived
// state given a state field of the canonical state words (memoryStateCell).
func discoveriesView(resp *engramv1.SearchDiscoveriesResponse, now time.Time) (any, error) {
	b, err := protojson.MarshalOptions{UseProtoNames: true, EmitDefaultValues: true}.Marshal(resp)
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	items, _ := doc["discoveries"].([]any)
	for i, m := range resp.GetDiscoveries() {
		if state := memoryStateCell(m, now); state != "" && i < len(items) {
			if item, ok := items[i].(map[string]any); ok {
				item["state"] = state
			}
		}
	}
	return doc, nil
}
