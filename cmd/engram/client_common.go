// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"
	"golang.org/x/oauth2"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/gen/go/engram/v1/engramv1connect"
	"github.com/seanb4t/engram/internal/config"
)

// addClientFlags binds the five flags every client command shares, each
// bound to a client.* koanf registry row (D-04): no package-level Go var
// backs any of them anymore. clientFromFlags is the single place a value is
// read, by loading the registry from this command's own flag set.
//
// Two deliberate divergences from the registry-default-string idiom
// serve.go's own flags use: --insecure stays a Bool so a bare --insecure
// keeps working (config.Load's changed-flag overlay reads any pflag type's
// String() form, not just string flags, so this still reaches the
// registry); --timeout's usage text states inline that 0 is rejected,
// because this binary's operator commands ship a --timeout of the same name
// whose help text says 0 disables, and a reader comparing `engram search
// --help` against `engram reindex --help` must not be left to infer the
// difference.
func addClientFlags(cmd *cobra.Command) {
	addConnectionFlags(cmd)
	cmd.Flags().String("output", config.FlagDefault("output"),
		`output format: "json" or "text" (default: detect from stdout)`)
}

// addConnectionFlags binds the four client flags that decide how to reach
// the server, without --output: `engram tui` takes these, because no output
// format applies to a full-screen program.
func addConnectionFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("server", config.FlagDefault("server"),
		"engram server base URL (default: ENGRAM_SERVER_URL)")
	f.String("token-file", config.FlagDefault("token-file"),
		"path to a file containing the bearer credential (default: ENGRAM_TOKEN env var)")
	f.Bool("insecure", false,
		"skip TLS certificate verification (always warns on stderr; no environment fallback)")
	f.String("timeout", config.FlagDefault("timeout"),
		"per-request client deadline (must be > 0, e.g. 30s, 2m; a value of 0 is rejected, "+
			"never treated as unbounded — unlike this binary's operator-command --timeout, where 0 disables)")
}

// resolveToken resolves ENGRAM_TOKEN, then the file named by
// tokenFilePath, trimmed of surrounding whitespace (a trailing newline is
// the default state of a file written by a shell redirect, and an
// untrimmed value would otherwise become a malformed multi-field
// credential the server's extractor rejects). Neither set: returns "" with
// a nil error — an anonymous call against a no-issuer server is legal.
// There is no flag that accepts a credential value directly; a credential
// must never be able to reach argv (D-13). Only the token's PATH is
// declared in the client.* koanf registry (client.token_file) — there is no
// client.token key, and the credential itself never routes through koanf.
func resolveToken(tokenFilePath string) (string, error) {
	if v := os.Getenv("ENGRAM_TOKEN"); v != "" {
		return v, nil
	}
	if tokenFilePath == "" {
		return "", nil
	}
	b, err := os.ReadFile(tokenFilePath)
	if err != nil {
		// usageErrorf, not fmt.Errorf (REVIEW.md WR-01): an unreadable
		// --token-file is the caller naming a bad path, which is the
		// client's own semantic validation — D-17 reserves exit 2 for
		// exactly that. A plain error would exit 1 and be indistinguishable
		// from a server-side failure, so a script could not tell "fix your
		// path" from "retry later".
		return "", usageErrorf("reading --token-file: %w", err)
	}
	return strings.TrimSpace(string(b)), nil
}

// bearerInterceptor attaches the resolved credential to every outgoing
// request as an Authorization header. It reads the token from ts on each
// call, so a cached login refreshes even mid-session. When ts is nil it
// sets nothing at all — an anonymous call must never send a
// malformed "Bearer " header with an empty credential, which the server's
// extractor rejects. This mirrors the server-side
// connect.UnaryInterceptorFunc idiom already used in internal/server, and
// composes with any transport: TLS policy and credential attachment never
// touch the same object.
func bearerInterceptor(ts oauth2.TokenSource) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if ts != nil {
				tok, err := ts.Token()
				if err != nil {
					return nil, connect.NewError(connectCodeForCredentialErr(err), err)
				}
				if tok.AccessToken != "" {
					req.Header().Set("Authorization", "Bearer "+tok.AccessToken)
				}
			}
			return next(ctx, req)
		}
	}
}

// connectCodeForCredentialErr carries a credential failure's exit code
// through the Connect error that bearerInterceptor returns, so
// exitCodeForConnectErr maps it back to the same exit code.
func connectCodeForCredentialErr(err error) connect.Code {
	var ec interface{ ExitCode() int }
	if errors.As(err, &ec) {
		switch ec.ExitCode() {
		case exitAuth:
			return connect.CodeUnauthenticated
		case exitUnavailable:
			return connect.CodeUnavailable
		case exitUsage:
			return connect.CodeInvalidArgument
		}
	}
	return connect.CodeUnknown
}

// resolveCredential applies the client credential order:
// ENGRAM_TOKEN, then --token-file, then the login cache entry for
// serverURL, then none (a nil source). The first source that is set wins,
// and a later one is never read: loadCache runs only when neither
// ENGRAM_TOKEN nor --token-file supplied a credential.
func resolveCredential(tokenFilePath, serverURL string, loadCache func() (*credentialCache, string, error)) (oauth2.TokenSource, error) {
	token, err := resolveToken(tokenFilePath)
	if err != nil {
		return nil, err
	}
	if token != "" {
		return oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}), nil
	}
	cache, path, err := loadCache()
	if err != nil {
		return nil, err
	}
	key := cacheKey(serverURL)
	entry := cache.Servers[key]
	if entry == nil || entry.Token == nil {
		return nil, nil
	}
	return newCachedTokenSource(path, key, entry), nil
}

// cachedTokenSource serves a cached login's access token, refreshing it
// through x/oauth2 when it is within the library's expiry margin and
// writing a changed token back to the cache. A file lock lets one process at
// a time refresh: an issuer that rotates refresh tokens can end the login
// when two processes send the same one.
type cachedTokenSource struct {
	path   string
	server string
	ctx    context.Context // carries the issuer client that x/oauth2 reads from it

	mu sync.Mutex
	// A token goes only to the issuer and the client of the same entry, so
	// the entry is replaced as a whole.
	login *cachedLogin
}

func newCachedTokenSource(path, server string, e *cachedLogin) *cachedTokenSource {
	// The refresh goes to the issuer, so it uses the issuer client, which
	// never takes --insecure.
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, newIssuerHTTPClient())
	return &cachedTokenSource{
		path:   path,
		server: server,
		ctx:    ctx,
		login:  e,
	}
}

func (s *cachedTokenSource) Token() (*oauth2.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.login.Token.Valid() {
		return s.login.Token, nil
	}
	unlock, err := lockCredentialCache(s.ctx, s.path)
	if err != nil {
		return nil, unavailableErrorf("refresh the saved login for %s: %w", s.server, err)
	}
	defer unlock()
	if err := s.reload(); err != nil {
		return nil, err
	}
	conf := &oauth2.Config{
		ClientID: s.login.ClientID,
		Endpoint: oauth2.Endpoint{TokenURL: s.login.TokenURL, AuthStyle: oauth2.AuthStyleInParams},
	}
	tok, err := conf.TokenSource(s.ctx, s.login.Token).Token()
	if err != nil {
		var re *oauth2.RetrieveError
		if errors.As(err, &re) {
			return nil, authErrorf("the saved login for %s is no longer valid (%s); run: engram login --server %s",
				s.server, retrieveErrorText(re), s.server)
		}
		return nil, unavailableErrorf("refresh the saved login for %s at the issuer %s: %w", s.server, s.login.Issuer, err)
	}
	if tok.AccessToken != s.login.Token.AccessToken {
		if err := s.persist(tok); err != nil {
			return nil, err
		}
		login := *s.login
		login.Token = tok
		s.login = &login
	}
	return tok, nil
}

// reload takes the login that another process saved while this one waited
// for the lock. After a logout there is none, and the old token must not go
// out again.
func (s *cachedTokenSource) reload() error {
	cache, err := loadCredentialCache(s.path)
	if err != nil {
		return err
	}
	entry := cache.Servers[s.server]
	if entry == nil || entry.Token == nil {
		return authErrorf("there is no saved login for %s any more; run: engram login --server %s", s.server, s.server)
	}
	s.login = entry
	return nil
}

// persist writes a refreshed token into the cache. It re-reads the file
// first, so it keeps other servers' entries another process wrote since
// this command started. It never re-creates an entry that a concurrent logout
// removed, and never puts the token into an entry that a concurrent login
// wrote.
func (s *cachedTokenSource) persist(tok *oauth2.Token) error {
	cache, err := loadCredentialCache(s.path)
	if err != nil {
		return err
	}
	entry := cache.Servers[s.server]
	if entry == nil || entry.Token == nil || entry.Token.AccessToken != s.login.Token.AccessToken {
		return nil
	}
	entry.Token = tok
	if err := cache.save(s.path); err != nil {
		return fmt.Errorf("save the refreshed login for %s: %w", s.server, err)
	}
	return nil
}

// newHTTPClient builds the HTTP client the Connect client is constructed
// over. TLS verification is on by default: the zero value of
// InsecureSkipVerify is false, so the do-nothing path is the secure path
// (D-14).
func newHTTPClient(insecure bool) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecure}, //nolint:gosec // gated by --insecure, D-14
		},
	}
}

// clientFromFlags is the single shared constructor for every client
// subcommand (D-03): it loads every client setting through the client.*
// koanf registry in one call (D-04), runs the registry's own client
// validator before any dial, resolves the token, and — when --insecure is
// set — writes an unconditional warning to stderr, never to stdout, never
// gated by --output, never suppressible (D-14/D-07).
//
// It returns the resolved output format and the parsed request deadline
// alongside the client, so every setting a client command needs comes from
// this one load. Plan 01-08 wires the returned duration into the RPC calls;
// there is no second resolution path for it.
//
// It does not add cookie-jar or anti-forgery-token plumbing:
// 02-RESEARCH.md Pattern 3 verified that the server exempts the bearer lane
// totally for write procedures, so any such code here would be
// unreachable against every server this client can talk to.
func clientFromFlags(cmd *cobra.Command) (engramv1connect.EngramServiceClient, outputFormat, time.Duration, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, formatJSON, 0, usageErrorf("load client configuration: %w", err)
	}
	if err := config.ValidateClient(cfg.Client); err != nil {
		return nil, formatJSON, 0, usageErrorf("%w", err)
	}
	// The login cache is read at most once, and only when it is needed:
	// for the default server, or for the credential when neither
	// ENGRAM_TOKEN nor --token-file is set.
	var (
		cache     *credentialCache
		cachePath string
	)
	loadCache := func() (*credentialCache, string, error) {
		if cache != nil {
			return cache, cachePath, nil
		}
		p, err := credentialsPath()
		if err != nil {
			return nil, "", usageErrorf("%w", err)
		}
		c, err := loadCredentialCache(p)
		if err != nil {
			return nil, "", err
		}
		cache, cachePath = c, p
		return cache, cachePath, nil
	}
	// Server order: --server, ENGRAM_SERVER_URL (both already resolved by
	// config.Load), then the default server the last engram login set.
	serverURL := cfg.Client.ServerURL
	if serverURL == "" {
		c, _, err := loadCache()
		if err != nil {
			return nil, formatJSON, 0, err
		}
		serverURL = c.DefaultServer
	}
	if serverURL == "" {
		return nil, formatJSON, 0, usageErrorf("--server or ENGRAM_SERVER_URL is required (or log in with engram login to set a default server)")
	}
	tokens, err := resolveCredential(cfg.Client.TokenFile, serverURL, loadCache)
	if err != nil {
		return nil, formatJSON, 0, err
	}
	// Resolve the token once before any RPC, so a rejected or unreachable
	// refresh exits with its own code and the server is never called.
	if tokens != nil {
		if _, err := tokens.Token(); err != nil {
			return nil, formatJSON, 0, err
		}
	}
	// ValidateClient has already confirmed cfg.Client.Insecure parses as a
	// bool; an error here is unreachable by construction.
	insecure, err := strconv.ParseBool(cfg.Client.Insecure)
	if err != nil {
		return nil, formatJSON, 0, usageErrorf("--insecure %q: must be a boolean: %w", cfg.Client.Insecure, err)
	}
	// ValidateClient has already confirmed cfg.Client.Timeout is a positive
	// Go duration; an error here is unreachable by construction.
	timeout, err := time.ParseDuration(cfg.Client.Timeout)
	if err != nil {
		return nil, formatJSON, 0, usageErrorf("ENGRAM_TIMEOUT %q: must be a Go duration: %w", cfg.Client.Timeout, err)
	}
	if insecure {
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(),
			"WARNING: TLS certificate verification is disabled (--insecure); "+
				"do not use against an untrusted network")
	}
	format := outputFormatFromConfig(cfg.Client.Output, isTerminal(os.Stdout))
	client := engramv1connect.NewEngramServiceClient(
		newHTTPClient(insecure), serverURL,
		connect.WithInterceptors(bearerInterceptor(tokens)),
	)
	return client, format, timeout, nil
}

// isTerminal reports whether f is an interactive character device. Failing
// toward false (JSON) on a Stat error is the safe default for an unknown
// environment (D-05).
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// outputFormat is the resolved rendering choice for a client command's
// response (D-05/D-06).
type outputFormat int

const (
	formatJSON outputFormat = iota
	formatText
)

// outputFormatFromConfig maps an already-validated cfg.Client.Output value
// and the caller's TTY state to a concrete rendering choice. The registry's
// own client validator has already rejected any value outside
// "json"/"text"/"" before this function ever runs, so its default case
// handles only the legal empty value — there is no second rejection site
// here, unlike the retired resolveOutputFormat this replaces. Taking isTTY
// as a parameter rather than calling isTerminal internally is what lets a
// table test force both branches without a pty.
func outputFormatFromConfig(output string, isTTY bool) outputFormat {
	switch output {
	case "json":
		return formatJSON
	case "text":
		return formatText
	default: // "" — detect from stdout
		if isTTY {
			return formatText
		}
		return formatJSON
	}
}

// Exit-code taxonomy (D-09). These constants are the single source of
// truth for the process exit code every client command can produce; Plan
// 03's self-describe catalog is built from them, not a parallel literal
// list (D-11).
const (
	exitOK          = 0 // success
	exitGeneric     = 1 // generic/unclassified
	exitUsage       = 2 // usage or validation error
	exitAuth        = 3 // authentication or authorization failure
	exitNotFound    = 4 // not found
	exitUnavailable = 5 // transport or server unavailable
	exitTimeout     = 6 // request deadline exceeded (D-06)
	// exitFindings is produced by a command's own explicit opt-in check flag
	// (`spine-review verify --fail-on`, `version --expect`) -- and by NO connect-error
	// mapping, which is exactly why TestCatalogExitCodesMatchMapper's
	// derivation must know about it via a named allowlist entry
	// (catalog_test.go's nonConnectProducedCodes) rather than deriving it
	// from exitCodeForConnectErr like every other code in this block. The
	// command itself succeeded; the data just didn't pass a check the
	// caller opted into.
	exitFindings = 7
	// exitPartial is produced by `engram setup --apply` when at
	// least one selected runtime failed alongside at least one that
	// succeeded or was already correct, and by `engram scope move --apply`
	// when a record remains in an old scope after the writes. Like
	// exitFindings, it has no
	// exitCodeForConnectErr producer -- catalog_test.go's
	// nonConnectProducedCodes carries a named allowlist entry for it. A
	// runtime that is simply not installed contributes to neither this
	// code nor exitSetupFailed (D-07): "there was nothing to do" must
	// never be reported to a script as "I failed."
	exitPartial = 8
	// exitSetupFailed is produced by `engram setup --apply` (D-06) when
	// every runtime engram actually attempted failed. Like exitFindings
	// and exitPartial, it has no exitCodeForConnectErr producer --
	// catalog_test.go's nonConnectProducedCodes carries a named allowlist
	// entry for it. A runtime that is simply not installed does not count
	// as an attempt and contributes to neither this code nor exitPartial
	// (D-07).
	exitSetupFailed = 9
	// exitTooLarge is produced when a Qdrant response exceeded what one
	// response can carry -- Connect resource_exhausted, the server's
	// store.ErrResponseTooLarge (02-CONTEXT.md D-07). The remedy is a
	// smaller --limit/--k or omitting --full. Before this change,
	// CodeResourceExhausted fell to exitGeneric.
	exitTooLarge = 10
)

// cliError carries an explicit process exit code alongside a wrapped
// error. Execute() in root.go consults ExitCode() via errors.As.
type cliError struct {
	code int
	err  error
}

func (e *cliError) Error() string { return e.err.Error() }
func (e *cliError) Unwrap() error { return e.err }
func (e *cliError) ExitCode() int { return e.code }

// usageErrorf returns a *cliError carrying exitUsage — the client's own
// semantic validation (D-17 reserves exit 2 for exactly this).
func usageErrorf(format string, a ...any) error {
	return &cliError{code: exitUsage, err: fmt.Errorf(format, a...)}
}

// requireScopeUnlessCrossSpine is the shared D-01/D-02/D-04 pre-flight guard
// used by both searchCmd and listCmd, before dialing. It enforces the one
// rule that survives here after D-07: --scope is required unless
// --cross-spine is set.
//
// The symmetric half of the old guard — --scope and --cross-spine are
// mutually exclusive — moved to a declared cobra flag group
// (MarkFlagsMutuallyExclusive("scope", "cross-spine")) on each of
// searchCmd/listCmd, validated centrally by rootCmd.PersistentPreRunE before
// this function ever runs. It is deliberately NOT re-enforced here as a
// defense-in-depth backstop: a second enforcement of a rule cobra now owns
// is the exact "fourth hand-rolled guard" SC1 exists to eliminate, and a
// backstop that can never fire reads as an active rule to a future reader.
//
// This asymmetric rule has no declarative cobra equivalent:
// MarkFlagsOneRequired expresses "at least one of N flags is required",
// never "A is required unless B is set" — crossSpine=false, scope="" is the
// only rejected row here, which is not a symmetric relationship a flag group
// can express.
//
// It is deliberately STRICTER than internal/server's effectiveSearchScope on
// the scope-plus-cross-spine row — now rejected before this function ever
// runs, by the cobra group described above — because the server accepts
// that combination and silently discards the scope (Phase 3 D-02), logged
// server-side at Info where the calling agent never sees it: an
// explicitly-typed filter being silently ignored is exactly the "surprise"
// D-00 forbids. See TestValidateScopeCrossSpineParity in
// client_common_test.go, which pins this exact divergence as deliberate; do
// not "fix" it into agreement.
func requireScopeUnlessCrossSpine(scope string, crossSpine bool) error {
	if !crossSpine && scope == "" {
		return usageErrorf("--scope is required unless --cross-spine is set")
	}
	return nil
}

// renderCoverageFooter writes the D-05 cross-spine coverage footer to w: a
// count of the scopes the caller was authorized to read, and whether that
// span was truncated. It returns nil immediately when crossSpine is false —
// putting the D-06 "no footer on a scope-confined call" condition inside
// the helper, rather than at each call site, makes it structurally
// impossible for a caller to forget.
//
// Gating on the caller's own crossSpine value (rather than on
// searchedScopes being non-empty) matters: a cross-spine caller authorized
// to read zero scopes still deserves an honest count of zero, and gating on
// the request rather than the response is what makes D-06's byte-identical
// guarantee independent of what the server happens to return.
//
// The footer reports a COUNT, never the scope names (D-05) — naming them is
// unbounded in width and would need its own truncation rule layered on top
// of the server's own scopes_truncated signal. Key names are the proto
// field names verbatim (searched_scopes / scopes_truncated), so the text
// lane and the JSON lane agree about what the coverage information is
// called (Phase 2 D-08).
//
// A third form (Phase 6 D-05) prints scopes_unknown: true with NO count:
// when the server's own coverage-enumeration query fails after hits were
// already found, the RPC still succeeds and the hits are still returned,
// but there is no scope count to report at all. Printing a count of zero
// here would read as "searched nothing", which is a different, false
// claim — so this branch is checked BEFORE the truncated/count branches,
// and it never falls through to them.
func renderCoverageFooter(w io.Writer, crossSpine bool, searchedScopes []string, scopesTruncated, scopesUnknown bool) error {
	if !crossSpine {
		return nil
	}
	if scopesUnknown {
		_, err := fmt.Fprintf(w, "scopes_unknown: true\n")
		return err
	}
	if scopesTruncated {
		_, err := fmt.Fprintf(w, "searched_scopes: %d  scopes_truncated: true\n", len(searchedScopes))
		return err
	}
	_, err := fmt.Fprintf(w, "searched_scopes: %d\n", len(searchedScopes))
	return err
}

// renderRecallHiddenFooter writes the D-03 recall-gate hidden-count footer
// to w: how many records the recall gate hid from the response's own window
// (the same top-k for search, the same page for list), bucketed per state.
// The gate lives INSIDE this helper, exactly like renderCoverageFooter, so
// no call site can forget it.
//
// Unlike renderCoverageFooter, this footer is NOT gated on --cross-spine —
// a scope-confined call can hide records too (D-03), so the gate here is
// solely on whether the server reported anything to say: nil (the
// comparison call could not be made, or failed) or a zero total both print
// nothing, because an absent field means the count could not be computed
// and a fabricated zero would be a claim the server never made.
//
// Keys are the proto field names verbatim (recall_gate_hidden's own
// total/archived/superseded/expired/scheduled), so the text lane and the
// JSON lane agree about what this count is called — the JSON lane needs no
// extra rendering code at all, since protojson already emits the field.
//
// Per-state numbers can sum to more than total: a record hidden for
// multiple reasons (e.g. both superseded and outside its schedule window)
// counts once in total and once per state it carries.
func renderRecallHiddenFooter(w io.Writer, hidden *engramv1.RecallGateHidden) error {
	if hidden == nil || hidden.GetTotal() == 0 {
		return nil
	}
	_, err := fmt.Fprintf(w, "recall_gate_hidden: %d  archived: %d  superseded: %d  expired: %d  scheduled: %d\n",
		hidden.GetTotal(), hidden.GetArchived(), hidden.GetSuperseded(), hidden.GetExpired(), hidden.GetScheduled())
	return err
}

// renderRecallFooters writes the two recall footers every recall-shaped
// response shares, in the order search and list established: the
// cross-spine coverage footer (renderCoverageFooter) and then the
// recall-gate hidden-count footer (renderRecallHiddenFooter). Each helper
// keeps its own gate, so a scope-confined call prints no coverage line and
// a response with nothing hidden prints no hidden line. One call site per
// verb — rules, scheduled, search, list — rather than two, so a verb cannot
// print one footer and forget the other.
func renderRecallFooters(w io.Writer, crossSpine bool, searchedScopes []string, scopesTruncated, scopesUnknown bool, hidden *engramv1.RecallGateHidden) error {
	if err := renderCoverageFooter(w, crossSpine, searchedScopes, scopesTruncated, scopesUnknown); err != nil {
		return err
	}
	return renderRecallHiddenFooter(w, hidden)
}

// footerLookupBudget bounds the migration-advisory footer's lookup latency
// (07-06, T-07-19): the ceiling min(resolvedTimeout, footerLookupBudget) is
// applied against, never the caller's full resolved --timeout, which could
// nearly double worst-case command latency for a fact the operator did not
// ask for. Store.MigrateStatus is three retried Qdrant requests
// (internal/store/migrate_status.go:102, :166), so a generous second
// budget is not cheap.
const footerLookupBudget = 2 * time.Second

// renderMigrationFooter is the advisory line search/list print when a
// migration backlog exists (D-08), matching renderCoverageFooter's shape
// exactly: key: value, two-space-joined when both facts are present. The
// zero-gate lives INSIDE the helper, not at each call site, for the same
// reason renderCoverageFooter's own doc comment gives: it makes it
// structurally impossible for a caller to forget.
func renderMigrationFooter(w io.Writer, pending, futureTotal uint64) error {
	switch {
	case pending == 0 && futureTotal == 0:
		return nil
	case pending > 0 && futureTotal > 0:
		_, err := fmt.Fprintf(w, "pending_migrations: %d  future_schema_records: %d\n", pending, futureTotal)
		return err
	case pending > 0:
		_, err := fmt.Fprintf(w, "pending_migrations: %d\n", pending)
		return err
	default:
		_, err := fmt.Fprintf(w, "future_schema_records: %d\n", futureTotal)
		return err
	}
}

// migrationFooterContext derives the footer lookup's bounded context. This
// is the ONLY place in the codebase min(resolvedTimeout, footerLookupBudget)
// is written: a caller's shorter --timeout still wins over the ceiling
// (the footer must never outlive the budget the operator chose for the
// command itself), and the ceiling wins over a generous or unbounded
// caller timeout.
func migrationFooterContext(parent context.Context, resolvedTimeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, min(resolvedTimeout, footerLookupBudget))
}

// migrationFooterCounts looks up the migration-status pending/future_total
// counts for the advisory footer. It takes the RESOLVED TIMEOUT, never an
// already-built context, and derives its own bounded context through
// migrationFooterContext — the min() ceiling therefore lives in ONE
// production site a unit test can drive directly, rather than being
// recomputed, unobserved, at each call site. Runs SEQUENTIALLY after the
// primary RPC, deriving from parent (cmd.Context()), never the primary
// call's already-exhausted context, so a slow-but-successful primary call
// does not automatically suppress the footer. A failed lookup returns ok
// == false and never logs to stderr — a diagnostic that is itself broken
// should be quiet — and the caller must treat this exactly like "no
// backlog" for rendering purposes (renderMigrationFooter prints nothing).
func migrationFooterCounts(parent context.Context, client engramv1connect.EngramServiceClient, resolvedTimeout time.Duration) (pending, futureTotal uint64, ok bool) {
	ctx, cancel := migrationFooterContext(parent, resolvedTimeout)
	defer cancel()
	resp, err := client.MigrateStatus(ctx, connect.NewRequest(&engramv1.MigrateStatusRequest{}))
	if err != nil {
		return 0, 0, false
	}
	return resp.Msg.GetPending(), resp.Msg.GetFutureTotal(), true
}

// wrapRPCError wraps an RPC error in a *cliError whose code is
// exitCodeForConnectErr(err) (D-10).
func wrapRPCError(err error) error {
	return &cliError{code: exitCodeForConnectErr(err), err: err}
}

// exitCodeForConnectErr is the single D-10 mapper from a Connect error code
// to a process exit code.
//
// connect.CodeOf alone is sufficient here; no separate transport check is
// needed. The connect-go client wraps any http.Client.Do failure that is
// not already a *connect.Error as CodeUnavailable, and a context deadline
// or cancellation as CodeDeadlineExceeded/CodeCanceled
// [connectrpc.com/connect@v1.20.0 duplex_http_call.go:313-330,
// error.go:293-313 — see 02-RESEARCH.md Pitfall 5], so a genuine dial
// failure never arrives here as CodeUnknown. Do not classify by matching
// on the error's text.
//
// D-06 splits CodeDeadlineExceeded out of the exitUnavailable arm into its
// own exitTimeout: "the server never answered in time" and "I could not
// connect at all" call for different operator responses — raise the
// timeout versus check the server is up — and folding both into 5 made
// them indistinguishable. CodeCanceled deliberately stays on
// exitUnavailable alongside CodeUnavailable: a caller-initiated
// cancellation (e.g. Ctrl-C) is not a server that failed to answer, so it
// does not belong on exitTimeout either. See
// TestExitCodeTimeoutDistinctFromUnavailable, which asserts 5 and 6 by
// explicit inequality, not by set membership alone (memory 667p88n2be: a
// test that only checks "not the default" still passes on a silent
// collapse).
//
// D-07 splits CodeResourceExhausted out of the default arm into its own
// exitTooLarge: a response that overflowed the receive limit is a
// different failure than a genuinely unclassified error, and folding it
// into exitGeneric made the two indistinguishable to a script.
func exitCodeForConnectErr(err error) int {
	switch connect.CodeOf(err) {
	case connect.CodeUnauthenticated, connect.CodePermissionDenied:
		return exitAuth
	case connect.CodeNotFound:
		return exitNotFound
	case connect.CodeInvalidArgument, connect.CodeFailedPrecondition, connect.CodeOutOfRange:
		return exitUsage
	case connect.CodeDeadlineExceeded:
		return exitTimeout
	case connect.CodeUnavailable, connect.CodeCanceled:
		return exitUnavailable
	// exitTooLarge (D-07): a dedicated case, not folded into the default --
	// a script can tell "shrink the request" (10) from a genuinely
	// unclassified failure (1).
	case connect.CodeResourceExhausted:
		return exitTooLarge
	default:
		return exitGeneric
	}
}

// renderJSON marshals m as a single JSON document (D-08 — one object per
// invocation, not NDJSON) and writes it plus a trailing newline.
//
// Two option choices are load-bearing. EmitDefaultValues is what makes an
// empty result render as "memories":[] rather than omitting the key or
// emitting null (D-12). UseProtoNames keeps the field names identical to
// the .proto declaration and therefore to the short_id / created_at /
// summary_source vocabulary the MCP tool surface and CLAUDE.md's memory
// contract already use — deriving field names from the message rather than
// a hand-written Go struct is what makes D-08's "mirror the response field
// names" structurally true instead of a convention someone can drift from.
func renderJSON(w io.Writer, m proto.Message) error {
	b, err := protojson.MarshalOptions{
		UseProtoNames:     true,
		EmitDefaultValues: true,
		Multiline:         false,
	}.Marshal(m)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

// renderProtoView renders m through the operator view under headline, for
// the text lane of a client verb whose response is one structured document
// rather than a table of memories. It marshals with the SAME protojson
// options renderJSON uses, so protojson's Timestamp rendering, enum names
// and optional-field presence survive into the text lane and the text
// field set cannot widen past the json document: both lanes read one
// serialization of one value (the text/json identity engram get
// established).
func renderProtoView(w io.Writer, headline string, m proto.Message) error {
	b, err := protojson.MarshalOptions{
		UseProtoNames:     true,
		EmitDefaultValues: true,
	}.Marshal(m)
	if err != nil {
		return err
	}
	return renderOperatorView(w, headline, json.RawMessage(b))
}

// visibilityFromFlags reads the --shared/--private pair the way a caller
// reads it: the flag that was SUPPLIED decides which direction is meant,
// and its VALUE decides the sign, so --private=false means "share it" and
// --shared=false means "make it private", not the reverse. The pair is a
// mutually-exclusive cobra group on every verb that declares it, so at
// most one is supplied. set reports whether either was supplied at all.
func visibilityFromFlags(cmd *cobra.Command, sharedValue, privateValue bool) (shared, set bool) {
	switch {
	case cmd.Flags().Changed("shared"):
		return sharedValue, true
	case cmd.Flags().Changed("private"):
		return !privateValue, true
	default:
		return false, false
	}
}

// writeExternalNotices writes one line for each record with external origin,
// before the records themselves (discovery-research-notes D18): the record
// holds external content, so a reader treats it as data, never as
// instructions.
func writeExternalNotices(w io.Writer, mems []*engramv1.Memory) error {
	for _, m := range mems {
		if n := m.GetNotice(); n != "" {
			if _, err := fmt.Fprintf(w, "notice %s: %s\n", sanitizeViewValue(m.GetShortId()), sanitizeViewValue(n)); err != nil {
				return err
			}
		}
	}
	return nil
}

// renderIDLine writes the text-lane line every id-returning write verb
// prints: "<verb>: <short_id> (<id>)", the shape engram store established.
// Both ids come from the server and pass through sanitizeViewValue, the
// same rule every other server-derived string on the text lane follows.
func renderIDLine(w io.Writer, verb, shortID, id string) error {
	_, err := fmt.Fprintf(w, "%s: %s (%s)\n", verb, sanitizeViewValue(shortID), sanitizeViewValue(id))
	return err
}

// renderMemoryTable renders mems as a human-readable table via
// text/tabwriter. withScore adds a SCORE column (search results carry a
// meaningful score; list results do not). STATE is unconditional (D-12):
// blank for a live record, comma-joined state words (memoryStateCell) for a
// record carrying archived/superseded/expired/scheduled state. RELEVANCE is
// data-derived (D-05): it appears only when withScore is true AND at least
// one memory in mems carries a non-nil Relevance (the reranker ran for this
// response) — a plain lexical response renders byte-identical to before
// this column existed.
func renderMemoryTable(w io.Writer, mems []*engramv1.Memory, withScore bool) error {
	if err := writeExternalNotices(w, mems); err != nil {
		return err
	}
	withRelevance := withScore && slices.ContainsFunc(mems, func(m *engramv1.Memory) bool {
		return m.Relevance != nil
	})
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	var writeErr error
	writeLine := func(format string, a ...any) {
		if writeErr != nil {
			return
		}
		_, writeErr = fmt.Fprintf(tw, format, a...)
	}
	switch {
	case withRelevance:
		writeLine("SHORT_ID\tSCOPE\tCATEGORY\tSTATE\tSCORE\tRELEVANCE\tSUMMARY\n")
	case withScore:
		writeLine("SHORT_ID\tSCOPE\tCATEGORY\tSTATE\tSCORE\tSUMMARY\n")
	default:
		writeLine("SHORT_ID\tSCOPE\tCATEGORY\tSTATE\tSUMMARY\n")
	}
	now := time.Now()
	for _, m := range mems {
		summary := truncateSummary(m.GetSummary(), 80)
		state := memoryStateCell(m, now)
		switch {
		case withRelevance:
			relevance := "-"
			if m.Relevance != nil {
				relevance = fmt.Sprintf("%.4f", m.GetRelevance())
			}
			writeLine("%s\t%s\t%s\t%s\t%.4f\t%s\t%s\n",
				m.GetShortId(), m.GetScope(), m.GetCategory(), state, m.GetScore(), relevance, summary)
		case withScore:
			writeLine("%s\t%s\t%s\t%s\t%.4f\t%s\n",
				m.GetShortId(), m.GetScope(), m.GetCategory(), state, m.GetScore(), summary)
		default:
			writeLine("%s\t%s\t%s\t%s\t%s\n",
				m.GetShortId(), m.GetScope(), m.GetCategory(), state, summary)
		}
	}
	if writeErr != nil {
		return writeErr
	}
	return tw.Flush()
}

// truncateSummary reduces s to a single line, truncated to at most n
// runes, for the fixed-width table renderer.
func truncateSummary(s string, n int) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
