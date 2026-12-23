// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
)

// fetchHostsCmd is `engram fetch-hosts`, the client-tier verb over the
// ListFetchHosts RPC. With the fetch off, text output writes one line to
// stderr, and JSON output still writes the document, so that a script reads
// `enabled` and `hosts` in both cases.
var fetchHostsCmd = &cobra.Command{
	Use:   "fetch-hosts",
	Short: "List the sites that the server can fetch",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		client, format, timeout, err := clientFromFlags(cmd)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
		defer cancel()
		resp, err := client.ListFetchHosts(ctx, connect.NewRequest(&engramv1.ListFetchHostsRequest{}))
		if err != nil {
			return wrapRPCError(err)
		}
		if format != formatText {
			return renderJSON(cmd.OutOrStdout(), resp.Msg)
		}
		if !resp.Msg.GetEnabled() {
			return printFetchOff(cmd)
		}
		for _, h := range resp.Msg.GetHosts() {
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), sanitizeViewValue(h)); err != nil {
				return err
			}
		}
		return nil
	},
}

func init() {
	addClientFlags(fetchHostsCmd)
	rootCmd.AddCommand(fetchHostsCmd)
}
