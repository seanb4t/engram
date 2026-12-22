// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/seanb4t/engram/internal/scope"
	"github.com/seanb4t/engram/internal/server"
	"github.com/seanb4t/engram/internal/store"
)

var (
	scopeMoveApply   bool
	scopeMoveMerge   bool
	scopeMoveOutput  string
	scopeMoveTimeout time.Duration
)

// scopeCmd groups the operator commands that act on a whole scope.
var scopeCmd = &cobra.Command{
	Use:   "scope",
	Short: "Operate on whole scopes of the store",
}

// scopeMoveCmd moves the records of one repository id to another, for every
// owner. It is registered through registerDestructive, so a bare run
// previews and --apply writes.
var scopeMoveCmd = &cobra.Command{
	Use:   "move <old-id> <new-id>",
	Short: "Move the records of a repository to a new repository id",
	Long: `Move the records of a repository to a new repository id, after the
repository changed its owner or its name.

A repository id is the form that a clone derives from its origin remote,
such as github.com/a/app. The command moves the records of every owner in
repo:<old-id>, in each repo:<old-id>:ws:<workspace>, in rule:repo:<old-id>
and in discovery:repo:<old-id> to the same scope of <new-id>. Each moved
record keeps its id and lists the scope that it left in former_scopes.

Without --apply the command shows the counts and changes no record.`,
	Args: scopeMoveArgs,
}

// scopeMoveStore is the part of the store that the command uses.
type scopeMoveStore interface {
	MoveScope(ctx context.Context, oldID, newID string, apply bool) (store.MoveScopeResult, error)
}

// scopeMoveStoreFromEnv opens the store of the command. It is a variable so
// that a test can give the command another store.
var scopeMoveStoreFromEnv = func() (scopeMoveStore, error) {
	st, err := server.StoreFromEnv()
	if err != nil {
		return nil, err
	}
	return st, nil
}

// scopeMoveArgs validates the two repository ids before the command opens
// the store. The new id must be in the form that a clone derives. The old
// id has no such rule, because it names what the store holds.
func scopeMoveArgs(_ *cobra.Command, args []string) error {
	if len(args) > 2 {
		return usageErrorf("engram scope move takes <old-id> and <new-id>, got %d arguments", len(args))
	}
	for i, name := range []string{"<old-id>", "<new-id>"} {
		switch {
		case len(args) <= i:
			return usageErrorf("%s is required: a repository id such as github.com/a/app", name)
		case strings.TrimSpace(args[i]) == "":
			return usageErrorf("%s is empty: give a repository id such as github.com/a/app", name)
		case strings.Contains(args[i], ":"):
			return usageErrorf("%s %q holds a colon: a repository id holds no scope prefix, so give the id alone, such as github.com/a/app",
				name, consoleText(args[i], false))
		}
	}
	oldID, newID := args[0], args[1]
	if oldID == newID {
		return usageErrorf("<old-id> and <new-id> are the same id %q: nothing to move", consoleText(oldID, false))
	}
	if derived := scope.NormalizeRemote(newID); derived != newID {
		return usageErrorf("<new-id> %q is not in the form that a clone derives: use %q", consoleText(newID, false), consoleText(derived, false))
	}
	return nil
}

// scopeMoveDoc is the JSON document of a move. WouldMove is the count of a
// preview. Moved and Remaining are the counts of an apply.
type scopeMoveDoc struct {
	DryRun    bool              `json:"dry_run"`
	OldRepo   string            `json:"old_repo"`
	NewRepo   string            `json:"new_repo"`
	Scopes    []store.ScopeMove `json:"scopes"`
	WouldMove uint64            `json:"would_move"`
	Moved     uint64            `json:"moved"`
	Remaining uint64            `json:"remaining"`
}

func newScopeMoveDoc(oldID, newID string, res store.MoveScopeResult, dryRun bool) scopeMoveDoc {
	doc := scopeMoveDoc{DryRun: dryRun, OldRepo: oldID, NewRepo: newID, Scopes: res.Scopes}
	if doc.Scopes == nil {
		doc.Scopes = []store.ScopeMove{}
	}
	for _, m := range res.Scopes {
		if dryRun {
			doc.WouldMove += m.Records
		}
		doc.Moved += m.Moved
		doc.Remaining += m.Remaining
	}
	return doc
}

// usedTargets returns each target scope that holds a record, cleaned for
// the terminal: a scope holds a workspace name that a client chose.
func usedTargets(scopes []store.ScopeMove) []string {
	var used []string
	for _, m := range scopes {
		if m.TargetRecords > 0 {
			used = append(used, consoleText(m.To, false))
		}
	}
	return used
}

func scopeMovePreviewHeadline(doc scopeMoveDoc) string {
	oldID, newID := consoleText(doc.OldRepo, false), consoleText(doc.NewRepo, false)
	if len(doc.Scopes) == 0 {
		return fmt.Sprintf("preview: no scope of %s holds a record, so --apply moves 0 records", oldID)
	}
	head := fmt.Sprintf("preview: %d record(s) in %d scope(s) of %s would move to %s", doc.WouldMove, len(doc.Scopes), oldID, newID)
	if used := usedTargets(doc.Scopes); len(used) > 0 {
		return fmt.Sprintf("%s; %d target scope(s) already hold records, so re-run with --merge --apply to move them there", head, len(used))
	}
	return head + "; re-run with --apply to move them"
}

func scopeMoveApplyHeadline(doc scopeMoveDoc) string {
	oldID, newID := consoleText(doc.OldRepo, false), consoleText(doc.NewRepo, false)
	head := fmt.Sprintf("moved %d record(s) from %s to %s; %d remain in the old scopes", doc.Moved, oldID, newID, doc.Remaining)
	if doc.Remaining == 0 {
		return head
	}
	return fmt.Sprintf("%s, because another write put them there during the run; run `engram scope move %s %s --merge --apply` to move them",
		head, oldID, newID)
}

// scopeMoveErr classifies a store error of the apply. After a write ran, the
// text also says how to finish, and the exit code stays the code of the
// failure.
func scopeMoveErr(err error, writeSent bool) error {
	err = classifyOperatorErr(err)
	if !writeSent {
		return err
	}
	return &cliError{
		code: exitCodeFromError(err),
		err:  fmt.Errorf("%w; a write was sent before this failure, so some records may have moved: run the preview to see what remains, then run again with --merge --apply", err),
	}
}

func scopeMoveRun(ctx context.Context, cmd *cobra.Command, apply bool) error {
	args := cmd.Flags().Args()
	oldID, newID := args[0], args[1]
	format, err := operatorOutputFormat(cmd, scopeMoveOutput)
	if err != nil {
		return err
	}
	st, err := scopeMoveStoreFromEnv()
	if err != nil {
		return classifyOperatorErrConstruction(err)
	}
	if scopeMoveTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, scopeMoveTimeout)
		defer cancel()
	}

	// The preview and the merge gate read the same listing. The gate looks
	// at every target scope of the run before the first write.
	if !apply || !scopeMoveMerge {
		listed, lerr := st.MoveScope(ctx, oldID, newID, false)
		if lerr != nil {
			return classifyOperatorErr(lerr)
		}
		if !apply {
			doc := newScopeMoveDoc(oldID, newID, listed, true)
			return renderOperator(cmd, format, scopeMovePreviewHeadline(doc), doc)
		}
		if used := usedTargets(listed.Scopes); len(used) > 0 {
			return usageErrorf("%d target scope(s) already hold records: %s; no record moved; run again with --merge --apply to move the records into them",
				len(used), strings.Join(used, ", "))
		}
	}

	res, err := st.MoveScope(ctx, oldID, newID, true)
	if err != nil {
		return scopeMoveErr(err, res.WriteSent)
	}
	doc := newScopeMoveDoc(oldID, newID, res, false)
	if err := renderOperator(cmd, format, scopeMoveApplyHeadline(doc), doc); err != nil {
		return err
	}
	if doc.Remaining > 0 {
		return &cliError{code: exitPartial, err: fmt.Errorf(
			"engram scope move --apply: %d record(s) remain in the old scopes of %s; run again with --merge --apply to move them",
			doc.Remaining, consoleText(oldID, false))}
	}
	return nil
}

func init() {
	// The command key holds the group, so the verb joins its group before
	// registerDestructive reads the key.
	scopeCmd.AddCommand(scopeMoveCmd)
	rootCmd.AddCommand(scopeCmd)
	addOperatorOutputFlag(scopeMoveCmd, &scopeMoveOutput)
	scopeMoveCmd.Flags().BoolVar(&scopeMoveMerge, "merge", false,
		"with --apply, also move into a target scope that already holds records")
	scopeMoveCmd.Flags().DurationVar(&scopeMoveTimeout, "timeout", 5*time.Minute,
		"max wall-clock for the move (0 disables); also cancellable via Ctrl-C")
	registerDestructive(scopeMoveCmd, &scopeMoveApply,
		func(ctx context.Context, cmd *cobra.Command) error { return scopeMoveRun(ctx, cmd, false) },
		func(ctx context.Context, cmd *cobra.Command) error { return scopeMoveRun(ctx, cmd, true) })
}
