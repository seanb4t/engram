// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/gen/go/engram/v1/engramv1connect"
	"github.com/seanb4t/engram/internal/config"
	"github.com/seanb4t/engram/internal/scope"
	"github.com/seanb4t/engram/internal/surfaces"
)

// primeDigestLimit is how many of the most recent records the primer lists
// per scope, the same bound the session-start hook's instruction text asks
// the agent to use.
const primeDigestLimit = 10

// primeDigestPage is the page size of one digest read: the places of a
// group plus room for the handoffs, which the digest leaves out. The server
// rejects a limit above its list maximum, so the sum must stay at or under
// it.
const primeDigestPage = primeDigestLimit + primeHandoffRoom

// primeHandoffTag is the tag of a handoff record, which a session leaves for
// the next one.
const primeHandoffTag = "handoff"

// primeHandoffRoom is how many handoff records one digest page can hold
// beside the places of a group.
const primeHandoffRoom = 100

// primeDueLimit is the page size of the primer's one due read. A full page
// makes the due line say "at least".
const primeDueLimit = 1000

// primeDueScopesShown is how many scopes the due line names.
const primeDueScopesShown = 3

// primeMovedLimit is the page size of the moved read.
const primeMovedLimit = 20

// The values of a scope's "source" in the JSON primer.
const (
	primeSourceFlag     = "flag"
	primeSourceEnv      = "env"
	primeSourceOrigin   = "git_origin_remote"
	primeSourceDirName  = "repo_directory_name"
	primeSourceWorktree = "linked_worktree"
)

// primeSourceText is how the text primer names each source.
var primeSourceText = map[string]string{
	primeSourceFlag:     "--scope",
	primeSourceEnv:      "ENGRAM_SCOPE",
	primeSourceOrigin:   "git origin remote",
	primeSourceDirName:  "repository directory name (no origin remote; probably not a scope on the server)",
	primeSourceWorktree: "linked git worktree",
}

// primeCmd writes a session primer for an agent. Its main reader is the
// plugin's session-start hook, which pipes stdout into agent context, so
// it writes text whether or not stdout is a terminal (design D4).
var primeCmd = &cobra.Command{
	Use:   "prime",
	Short: "Print a session primer for an agent: memory scope, rules index and recent memories",
	Long: "Print a session primer for an agent: the memory scope and where it came from, the rules index " +
		"for that scope, the most recent memories in the spine and the workspace overlay, and the command " +
		"that prints the machine-readable catalog. Without --scope or ENGRAM_SCOPE the scope is derived " +
		"from local git. Outside a git repository it says so, calls no server and exits 0. It only reads: " +
		"it never writes, prompts, starts a login or reads stdin.",
	Args: noPositionalArgs,
	RunE: runPrime,
}

func init() {
	addConnectionFlags(primeCmd)
	f := primeCmd.Flags()
	// prime's deadline covers the whole command, not each request.
	f.Lookup("timeout").Usage = "deadline for the whole command: git probes, the credential and every request " +
		"together (must be > 0, e.g. 3s, 30s; a value of 0 is rejected)"
	f.String("output", "text",
		`output format: "text" or "json"; text whether or not stdout is a terminal`)
	f.String("scope", config.FlagDefault("scope"),
		"memory scope to read, used exactly as given with no workspace overlay "+
			"(default: ENGRAM_SCOPE, then the scope derived from local git)")
	f.String("client", config.FlagDefault("client"),
		"client that shows the primer, one of: "+primeClientIDs()+
			"; the primer then says whether that client enforces rules (default: ENGRAM_CLIENT, then no client)")
	rootCmd.AddCommand(primeCmd)
}

// primeScope is one scope the primer reads and where it came from.
type primeScope struct {
	Scope  string `json:"scope"`
	Source string `json:"source"`
}

// primeScopes is the scope header: no spine means no scope was derived.
type primeScopes struct {
	spine      *primeScope
	overlay    *primeScope
	ruleScopes []string
}

// primeEnforcement says whether the client that shows the primer enforces
// the rules in it. line is empty for a client that does.
type primeEnforcement struct {
	client string
	level  surfaces.Level
	line   string
}

func primeClientIDs() string {
	clients := surfaces.Clients()
	ids := make([]string, len(clients))
	for i, c := range clients {
		ids[i] = c.ID
	}
	return strings.Join(ids, ", ")
}

// resolvePrimeEnforcement looks up the named client. An empty value from
// the environment means no client; an explicitly empty --client is
// rejected like any other undeclared ID.
func resolvePrimeEnforcement(client string, fromFlag bool) (primeEnforcement, error) {
	e := primeEnforcement{client: client, level: surfaces.LevelUnknown, line: surfaces.RuleEnforcementLine(client)}
	if client == "" && !fromFlag {
		return e, nil
	}
	if _, ok := surfaces.ClientByID(client); !ok {
		name := "ENGRAM_CLIENT"
		if fromFlag {
			name = "--client"
		}
		return e, usageErrorf("field=client hint=enum: %s %q: must be one of: %s", name, client, primeClientIDs())
	}
	if d, ok := surfaces.DeclarationFor(client, surfaces.CapRuleJudge); ok {
		e.level = d.Level
	}
	return e, nil
}

// primeRecall is what the server returned for the primer's scopes.
type primeRecall struct {
	rules       []*engramv1.Memory
	spine       []*engramv1.Memory
	overlay     []*engramv1.Memory
	user        []*engramv1.Memory
	spineFull   bool
	overlayFull bool
	userFull    bool
	// noUserRules is set when the server predates the user tier and
	// rejected rule:user. Such a server does not keep the user scope
	// owner-only, so the primer then shows no user-wide group either.
	noUserRules bool
	due         primeDue
	handoffs    primeHandoffs
	moved       primeMoved
}

// primeHandoffs counts the handoff records that recall shows the caller in
// the spine scope. Newest is the handle of the newest one, and empty
// exactly when Count is 0.
type primeHandoffs struct {
	Count  uint64 `json:"count"`
	Newest string `json:"newest,omitempty"`
}

// newPrimeHandoffs reads one answer of the handoff read: page holds the
// newest handoff, and total is the server's exact count of them.
func newPrimeHandoffs(page []*engramv1.Memory, total uint64) primeHandoffs {
	if len(page) == 0 {
		return primeHandoffs{}
	}
	return primeHandoffs{Count: max(total, 1), Newest: cmp.Or(page[0].GetShortId(), page[0].GetId())}
}

// primeDue counts the caller's due records outside the spine and overlay
// scopes. scopes holds each such scope once, most records first. Error
// names the Connect code of a failed due read, and the count is then
// unknown.
type primeDue struct {
	Count   int      `json:"count"`
	Scopes  []string `json:"scopes"`
	AtLeast bool     `json:"at_least"`
	Error   string   `json:"error,omitempty"`
}

// primeMoved names where the records of the spine's repository are now.
// Scopes holds repo:<id> once for each other repository id that holds a
// record that left a scope of this repository, newest record first. Error
// names the Connect code of a failed moved read, and Scopes is then empty.
type primeMoved struct {
	Scopes []string `json:"scopes"`
	Error  string   `json:"error,omitempty"`
}

func runPrime(cmd *cobra.Command, _ []string) error {
	output, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}
	if output != "text" && output != "json" {
		return usageErrorf(`--output %q: must be "text" or "json"`, output)
	}
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return usageErrorf("load client configuration: %w", err)
	}
	if err := config.ValidatePrimeScope(cfg.Prime.Scope, cmd.Flags().Changed("scope")); err != nil {
		return usageErrorf("%w", err)
	}
	enforcement, err := resolvePrimeEnforcement(cfg.Prime.Client, cmd.Flags().Changed("client"))
	if err != nil {
		return err
	}
	if err := config.ValidateClient(cfg.Client); err != nil {
		return usageErrorf("%w", err)
	}
	// ValidateClient has already confirmed the timeout is a positive
	// duration. It bounds the whole command: git probes, the credential
	// and the RPCs together (design D7).
	timeout, err := time.ParseDuration(cfg.Client.Timeout)
	if err != nil {
		return usageErrorf("ENGRAM_TIMEOUT %q: must be a Go duration: %w", cfg.Client.Timeout, err)
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
	defer cancel()

	scopes, err := resolvePrimeScopes(ctx, cfg.Prime, cmd.Flags().Changed("scope"))
	if err != nil {
		return err
	}
	var recall primeRecall
	if scopes.spine != nil {
		client, err := primeClient(ctx, cmd)
		if err != nil {
			return err
		}
		if recall, err = fetchPrimeRecall(ctx, client, scopes); err != nil {
			return wrapRPCError(err)
		}
		if recall.noUserRules {
			scopes.ruleScopes = slices.DeleteFunc(scopes.ruleScopes, func(sc string) bool { return sc == scope.RuleUser })
		}
	}
	if output == "json" {
		return renderPrimeJSON(cmd.OutOrStdout(), scopes, recall, enforcement)
	}
	return renderPrimeText(cmd.OutOrStdout(), scopes, recall, enforcement)
}

// resolvePrimeScopes picks the spine from --scope, then ENGRAM_SCOPE, then
// local git (design D2). An override is used exactly as given, with no
// overlay. Outside a repository it returns no spine and a nil error.
func resolvePrimeScopes(ctx context.Context, p config.PrimeConfig, fromFlag bool) (primeScopes, error) {
	var out primeScopes
	if p.Scope != "" {
		source := primeSourceEnv
		if fromFlag {
			source = primeSourceFlag
		}
		out.spine = &primeScope{Scope: p.Scope, Source: source}
	} else {
		wd, err := os.Getwd()
		if err != nil {
			return out, fmt.Errorf("read the working directory: %w", err)
		}
		s, err := scope.Derive(ctx, wd)
		if err != nil {
			return out, primeDeadlineErr("derive the memory scope from git", err)
		}
		if s.RepoID == "" {
			return out, nil
		}
		source := primeSourceDirName
		if s.FromOrigin {
			source = primeSourceOrigin
		}
		out.spine = &primeScope{Scope: s.Spine(), Source: source}
		if overlay := s.Overlay(); overlay != "" {
			out.overlay = &primeScope{Scope: overlay, Source: primeSourceWorktree}
		}
	}
	out.ruleScopes = primeRuleScopes(out.spine.Scope, p.Project)
	return out, nil
}

// primeRuleScopes returns rule:repo:<repo-id> when the memory scope is a
// spine or an overlay of a repository, plus rule:project:<project> when
// ENGRAM_PROJECT is set, plus rule:user, as the session-start hook builds
// them.
func primeRuleScopes(memoryScope, project string) []string {
	var scopes []string
	if r, ok := scope.ParseRepoScope(memoryScope); ok && (r.Family == scope.RepoSpine || r.Family == scope.RepoOverlay) {
		scopes = append(scopes, scope.RepoScope{Family: scope.RepoRule, ID: r.ID}.String())
	}
	if project = strings.TrimSpace(project); project != "" {
		scopes = append(scopes, "rule:project:"+project)
	}
	return append(scopes, scope.RuleUser)
}

// primeClient builds the client under ctx, so a slow token refresh at the
// issuer counts against prime's one deadline.
func primeClient(ctx context.Context, cmd *cobra.Command) (engramv1connect.EngramServiceClient, error) {
	type built struct {
		client engramv1connect.EngramServiceClient
		err    error
	}
	ch := make(chan built, 1)
	go func() {
		client, _, _, err := clientFromFlags(cmd)
		ch <- built{client, err}
	}()
	select {
	case b := <-ch:
		return b.client, b.err
	case <-ctx.Done():
		return nil, primeDeadlineErr("resolve the server and credential", ctx.Err())
	}
}

// primeDeadlineErr classifies a context error the way exitCodeForConnectErr
// classifies its Connect equivalent: a deadline is a timeout (6), a
// cancellation is unavailable (5). Any other error passes through.
func primeDeadlineErr(what string, err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return &cliError{code: exitTimeout, err: fmt.Errorf("%s: %w", what, err)}
	case errors.Is(err, context.Canceled):
		return &cliError{code: exitUnavailable, err: fmt.Errorf("%s: %w", what, err)}
	}
	return err
}

// fetchPrimeRecall makes the primer's RPCs at once under ctx: the rules
// index, the most recent records in the spine, the overlay and the user
// tier, and the handoffs of the spine, all compact and recall-gated, the
// due read and the moved read. It fails if any call but the due read and
// the moved read fails, so the caller writes nothing on a failure. The one
// exception is an older server that rejects rule:user: the primer then
// goes on without the user-tier rules.
func fetchPrimeRecall(ctx context.Context, client engramv1connect.EngramServiceClient, s primeScopes) (primeRecall, error) {
	var (
		wg                                                                sync.WaitGroup
		r                                                                 primeRecall
		userRules                                                         []*engramv1.Memory
		rulesErr, userRulesErr, spineErr, overlayErr, userErr, handoffErr error
	)
	list := func(memoryScope string, limit uint64, tags ...string) (*engramv1.ListMemoriesResponse, error) {
		resp, err := client.ListMemories(ctx, connect.NewRequest(&engramv1.ListMemoriesRequest{
			Scope: memoryScope,
			Limit: limit,
			Tags:  tags,
		}))
		if err != nil {
			return nil, err
		}
		return resp.Msg, nil
	}
	listRecent := func(memoryScope string) ([]*engramv1.Memory, error) {
		resp, err := list(memoryScope, primeDigestPage)
		return resp.GetMemories(), err
	}
	listHandoffs := func() (primeHandoffs, error) {
		resp, err := list(s.spine.Scope, 1, primeHandoffTag)
		return newPrimeHandoffs(resp.GetMemories(), resp.GetTotal()), err
	}
	listRules := func(scopes []string) ([]*engramv1.Memory, error) {
		resp, err := client.ListRules(ctx, connect.NewRequest(&engramv1.ListRulesRequest{Scopes: scopes}))
		if err != nil {
			return nil, err
		}
		return resp.Msg.GetRules(), nil
	}
	// rule:user is read in its own call, so an older server's rejection
	// of it leaves the other rule scopes intact.
	tierRules := slices.DeleteFunc(slices.Clone(s.ruleScopes), func(sc string) bool { return sc == scope.RuleUser })
	if len(tierRules) > 0 {
		wg.Go(func() { r.rules, rulesErr = listRules(tierRules) })
	}
	if slices.Contains(s.ruleScopes, scope.RuleUser) {
		wg.Go(func() { userRules, userRulesErr = listRules([]string{scope.RuleUser}) })
	}
	wg.Go(func() { r.spine, spineErr = listRecent(s.spine.Scope) })
	if s.overlay != nil {
		wg.Go(func() { r.overlay, overlayErr = listRecent(s.overlay.Scope) })
	}
	wg.Go(func() { r.handoffs, handoffErr = listHandoffs() })
	wg.Go(func() { r.due = fetchPrimeDue(ctx, client, s) })
	wg.Go(func() { r.moved = fetchPrimeMoved(ctx, client, s) })
	if s.spine.Scope != scope.User {
		wg.Go(func() { r.user, userErr = listRecent(scope.User) })
	}
	wg.Wait()
	if userRulesErr != nil && predatesUserTier(userRulesErr) {
		r.noUserRules, userRulesErr = true, nil
		r.user, userErr = nil, nil
	}
	if err := cmp.Or(rulesErr, userRulesErr, spineErr, overlayErr, userErr, handoffErr); err != nil {
		return primeRecall{}, err
	}
	r.rules = append(r.rules, userRules...)
	r.spine, r.spineFull = primeDigest(r.spine)
	r.overlay, r.overlayFull = primeDigest(r.overlay)
	r.user, r.userFull = primeDigest(r.user)
	// A record in more than one group is shown once, in the first of them.
	seen := make(map[string]bool, len(r.spine)+len(r.overlay)+len(r.user))
	keepUnseen := func(mems []*engramv1.Memory) []*engramv1.Memory {
		out := mems[:0:0]
		for _, m := range mems {
			if !seen[m.GetId()] {
				seen[m.GetId()] = true
				out = append(out, m)
			}
		}
		return out
	}
	r.spine = keepUnseen(r.spine)
	r.overlay = keepUnseen(r.overlay)
	r.user = keepUnseen(r.user)
	return r, nil
}

// primeDigest keeps the newest primeDigestLimit records of one page that
// are no handoff. full says that older records can exist: it kept that
// many, or the page was full.
func primeDigest(page []*engramv1.Memory) (kept []*engramv1.Memory, full bool) {
	for _, m := range page {
		if len(kept) == primeDigestLimit {
			break
		}
		if !slices.Contains(m.GetTags(), primeHandoffTag) {
			kept = append(kept, m)
		}
	}
	return kept, len(kept) == primeDigestLimit || len(page) >= primeDigestPage
}

// fetchPrimeDue reads one page of the caller's due records across every
// scope they own, leaving out acknowledged ones, and counts those outside
// the spine and overlay scopes. An older server that does not implement
// the due read gives no due line. Any other failure gives an unknown count
// and never fails the primer, because the due line is advice.
func fetchPrimeDue(ctx context.Context, client engramv1connect.EngramServiceClient, s primeScopes) primeDue {
	resp, err := client.ListDue(ctx, connect.NewRequest(&engramv1.ListDueRequest{Limit: primeDueLimit}))
	if connect.CodeOf(err) == connect.CodeUnimplemented {
		return primeDue{}
	}
	if err != nil {
		return primeDue{Error: connect.CodeOf(err).String()}
	}
	perScope := map[string]int{}
	d := primeDue{AtLeast: len(resp.Msg.GetRecords()) >= primeDueLimit}
	for _, rec := range resp.Msg.GetRecords() {
		sc := rec.GetMemory().GetScope()
		if sc == s.spine.Scope || (s.overlay != nil && sc == s.overlay.Scope) {
			continue
		}
		if perScope[sc] == 0 {
			d.Scopes = append(d.Scopes, sc)
		}
		perScope[sc]++
		d.Count++
	}
	slices.SortStableFunc(d.Scopes, func(a, b string) int {
		return cmp.Or(cmp.Compare(perScope[b], perScope[a]), cmp.Compare(a, b))
	})
	return d
}

// primeFormerScopes returns the repository id of the spine and the scopes
// of that repository that a record can have left: the spine, the overlay of
// this clone when it has one, the rule scope and the discovery scope. A
// spine that is no repo:<id> scope gives no scope.
func primeFormerScopes(s primeScopes) (id string, scopes []string) {
	r, ok := scope.ParseRepoScope(s.spine.Scope)
	if !ok || r.Family != scope.RepoSpine {
		return "", nil
	}
	scopes = []string{s.spine.Scope}
	if s.overlay != nil {
		scopes = append(scopes, s.overlay.Scope)
	}
	return r.ID, append(scopes,
		scope.RepoScope{Family: scope.RepoRule, ID: r.ID}.String(),
		scope.RepoScope{Family: scope.RepoDiscovery, ID: r.ID}.String(),
	)
}

// fetchPrimeMoved reads the newest records that recall shows the caller
// and that left a scope of the spine's repository, and returns the scopes
// of the other repositories that hold them now. A failure never fails the
// primer, because the read spans every scope and says nothing about the
// reads of the scope in use.
func fetchPrimeMoved(ctx context.Context, client engramv1connect.EngramServiceClient, s primeScopes) primeMoved {
	id, former := primeFormerScopes(s)
	if len(former) == 0 {
		return primeMoved{}
	}
	resp, err := client.ListMemories(ctx, connect.NewRequest(&engramv1.ListMemoriesRequest{
		CrossSpine:   true,
		Limit:        primeMovedLimit,
		FormerScopes: former,
	}))
	if err != nil {
		return primeMoved{Error: connect.CodeOf(err).String()}
	}
	return primeMoved{Scopes: primeMovedScopes(resp.Msg.GetMemories(), id, former)}
}

// primeMovedScopes returns repo:<id> once for each repository id other
// than id that holds one of mems now, in the order of mems. It counts a
// record only when its former scopes hold one of former: a server that
// does not know the former-scope filter answers with records of any scope.
func primeMovedScopes(mems []*engramv1.Memory, id string, former []string) []string {
	var out []string
	for _, m := range mems {
		left := slices.ContainsFunc(m.GetFormerScopes(), func(sc string) bool { return slices.Contains(former, sc) })
		now, ok := scope.ParseRepoScope(m.GetScope())
		if !left || !ok || now.ID == id {
			continue
		}
		if sc := (scope.RepoScope{Family: scope.RepoSpine, ID: now.ID}).String(); !slices.Contains(out, sc) {
			out = append(out, sc)
		}
	}
	return out
}

// primeScopeList names the first primeDueScopesShown of scopes and counts
// the rest.
func primeScopeList(scopes []string) string {
	shown := scopes[:min(len(scopes), primeDueScopesShown)]
	list := consoleText(strings.Join(shown, ", "), false)
	if rest := len(scopes) - len(shown); rest > 0 {
		list += fmt.Sprintf(", and %d more scopes", rest)
	}
	return list
}

// writePrimeMoved writes the moved line, or nothing when no record of the
// spine's repository is in a scope of another repository.
func writePrimeMoved(b *strings.Builder, s primeScopes, m primeMoved) {
	if len(m.Scopes) == 0 {
		return
	}
	action := "Pass the new scope to engram."
	if s.spine.Source == primeSourceOrigin {
		action = "Update the origin remote of this clone."
	}
	fmt.Fprintf(b, "Scope moved: records of %s are now in %s. %s\n", consoleText(s.spine.Scope, false), primeScopeList(m.Scopes), action)
}

// writePrimeDue writes the due line, or nothing when no record is due in
// another scope. A full page with no record of another scope gives an
// unknown count, because older records of other scopes can be past it.
func writePrimeDue(b *strings.Builder, d primeDue) {
	if d.Error != "" {
		fmt.Fprintf(b, "\nDue in other scopes: unknown, because the due read failed (%s). List them with: %s\n", d.Error, dueCmd.CommandPath())
		return
	}
	if d.Count == 0 && d.AtLeast {
		fmt.Fprintf(b, "\nDue in other scopes: unknown, because the newest %d due records are all in this repository's scopes. List them with: %s\n", primeDueLimit, dueCmd.CommandPath())
		return
	}
	if d.Count == 0 {
		return
	}
	count := strconv.Itoa(d.Count)
	if d.AtLeast {
		count = "at least " + count
	}
	fmt.Fprintf(b, "\nDue in other scopes: %s due records in %s. List them with: %s\n", count, primeScopeList(d.Scopes), dueCmd.CommandPath())
}

// writePrimeHandoffs writes the handoff line, or nothing when recall shows
// no handoff in the spine scope.
func writePrimeHandoffs(b *strings.Builder, h primeHandoffs) {
	if h.Count == 0 {
		return
	}
	fmt.Fprintf(b, "\nHandoffs: %d live in this repository, newest %s.\n", h.Count, consoleText(h.Newest, false))
}

// predatesUserTier reports whether err is an older server's rejection of
// the rule:user scope: invalid_argument with field=scopes hint=prefix.
func predatesUserTier(err error) bool {
	return connect.CodeOf(err) == connect.CodeInvalidArgument && strings.Contains(err.Error(), "field=scopes hint=prefix")
}

// primeCatalogCommand is the command that prints the machine-readable
// catalog, read from the live command tree.
func primeCatalogCommand() string {
	return catalogCmd.CommandPath()
}

// primeHandle is a record's full short_id, or its UUID when it has none.
func primeHandle(m *engramv1.Memory) string {
	return consoleText(cmp.Or(m.GetShortId(), m.GetId()), false)
}

// renderPrimeText writes the text primer (design D5). Every server value
// passes through consoleText: another actor's shared record is untrusted,
// and a control rune or a line break must not reach a terminal or forge a
// line of the primer.
func renderPrimeText(w io.Writer, s primeScopes, r primeRecall, e primeEnforcement) error {
	var b strings.Builder
	b.WriteString("# engram session primer\n\n")
	if s.spine == nil {
		b.WriteString("No memory scope was derived: this directory is not inside a git repository, or git could not run.\n")
		b.WriteString("Pass --scope (or set ENGRAM_SCOPE) to choose one, for example: engram prime --scope repo:<host>/<org>/<repo>\n")
	} else {
		fmt.Fprintf(&b, "Memory spine scope: %s\n", consoleText(s.spine.Scope, false))
		fmt.Fprintf(&b, "Spine scope source: %s\n", primeSourceText[s.spine.Source])
		if s.overlay != nil {
			fmt.Fprintf(&b, "Memory workspace scope: %s\n", consoleText(s.overlay.Scope, false))
			fmt.Fprintf(&b, "Workspace scope source: %s\n", primeSourceText[s.overlay.Source])
		}
		ruleScopes := "none"
		if len(s.ruleScopes) > 0 {
			ruleScopes = consoleText(strings.Join(s.ruleScopes, ", "), false)
		}
		fmt.Fprintf(&b, "Rule scopes: %s\n", ruleScopes)
		writePrimeMoved(&b, s, r.moved)
		if len(r.rules) > 0 {
			b.WriteString("\n## Rules\n\n")
			if e.line != "" {
				b.WriteString(e.line + "\n\n")
			}
			for _, rule := range r.rules {
				fmt.Fprintf(&b, "- %s — %s", primeHandle(rule), consoleText(rule.GetSummary(), false))
				if tags := rule.GetTags(); len(tags) > 0 {
					fmt.Fprintf(&b, " [%s]", consoleText(strings.Join(tags, ", "), false))
				}
				b.WriteString("\n")
			}
		}
		writePrimeGroup(&b, "Repo-wide memories", r.spine, r.spineFull)
		writePrimeGroup(&b, "This workspace's memories", r.overlay, r.overlayFull)
		writePrimeGroup(&b, "User-wide memories", r.user, r.userFull)
		writePrimeHandoffs(&b, r.handoffs)
		writePrimeDue(&b, r.due)
	}
	fmt.Fprintf(&b, "\nMachine-readable command catalog: %s\n", primeCatalogCommand())
	_, err := io.WriteString(w, b.String())
	return err
}

// writePrimeGroup writes one digest group, or nothing when it is empty.
func writePrimeGroup(b *strings.Builder, heading string, mems []*engramv1.Memory, full bool) {
	if len(mems) == 0 {
		return
	}
	fmt.Fprintf(b, "\n## %s\n\n", heading)
	for _, m := range mems {
		if n := m.GetNotice(); n != "" {
			fmt.Fprintf(b, "- notice %s: %s\n", primeHandle(m), consoleText(n, false))
		}
		summary := cmp.Or(m.GetSummary(), "(no summary yet)")
		fmt.Fprintf(b, "- %s — %s\n", primeHandle(m), consoleText(summary, false))
	}
	if full {
		fmt.Fprintf(b, "- (%d shown; older memories are reachable with search_memory or a higher list_memory limit)\n", len(mems))
	}
}

// primeDoc is the --output json primer (design D4). Records keep the
// compact shape `engram list` writes, so no new record shape exists.
type primeDoc struct {
	Client string `json:"client"`
	// RuleEnforcement is null when the primer lists no rule.
	RuleEnforcement *primeEnforcementDoc `json:"rule_enforcement"`

	Spine          *primeScope       `json:"spine"`
	Overlay        *primeScope       `json:"overlay"`
	RuleScopes     []string          `json:"rule_scopes"`
	Moved          primeMoved        `json:"moved"`
	Rules          []json.RawMessage `json:"rules"`
	Memories       primeMemoriesDoc  `json:"memories"`
	Handoffs       primeHandoffs     `json:"handoffs"`
	Due            primeDue          `json:"due"`
	MemoriesFull   primeFullDoc      `json:"memories_full"`
	CatalogCommand string            `json:"catalog_command"`
}

type primeEnforcementDoc struct {
	Level surfaces.Level `json:"level"`
	Line  string         `json:"line"`
}

// primeFullDoc is the JSON form of the text primer's full-group note: true
// when a digest group holds the digest limit or its page was full, so older
// records can exist.
type primeFullDoc struct {
	Spine   bool `json:"spine"`
	Overlay bool `json:"overlay"`
	User    bool `json:"user"`
}

type primeMemoriesDoc struct {
	Spine   []json.RawMessage `json:"spine"`
	Overlay []json.RawMessage `json:"overlay"`
	User    []json.RawMessage `json:"user"`
}

func renderPrimeJSON(w io.Writer, s primeScopes, r primeRecall, e primeEnforcement) error {
	doc := primeDoc{
		Client:         e.client,
		Spine:          s.spine,
		Overlay:        s.overlay,
		RuleScopes:     append([]string{}, s.ruleScopes...),
		Moved:          r.moved,
		Handoffs:       r.handoffs,
		Due:            r.due,
		MemoriesFull:   primeFullDoc{Spine: r.spineFull, Overlay: r.overlayFull, User: r.userFull},
		CatalogCommand: primeCatalogCommand(),
	}
	doc.Due.Scopes = append([]string{}, doc.Due.Scopes...)
	doc.Moved.Scopes = append([]string{}, doc.Moved.Scopes...)
	if len(r.rules) > 0 {
		doc.RuleEnforcement = &primeEnforcementDoc{Level: e.level, Line: e.line}
	}
	var err error
	if doc.Rules, err = primeJSONRecords(r.rules); err != nil {
		return err
	}
	if doc.Memories.Spine, err = primeJSONRecords(r.spine); err != nil {
		return err
	}
	if doc.Memories.Overlay, err = primeJSONRecords(r.overlay); err != nil {
		return err
	}
	if doc.Memories.User, err = primeJSONRecords(r.user); err != nil {
		return err
	}
	b, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

// primeJSONRecords marshals each record with renderJSON's options.
func primeJSONRecords(mems []*engramv1.Memory) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, 0, len(mems))
	opts := protojson.MarshalOptions{UseProtoNames: true, EmitDefaultValues: true}
	for _, m := range mems {
		b, err := opts.Marshal(m)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}
