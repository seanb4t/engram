// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// This file implements the consent gate for four MCP tools: archive_memory,
// restore_memory, delete_memory and delete_all. It applies only to a client
// that declares form elicitation. Other tools, the Connect API and the CLI are
// not gated here.

package server

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/webauth"
)

const (
	// consentStateTTL is how long an issued consent request accepts an answer.
	consentStateTTL = 10 * time.Minute
	// consentKeyLabel separates the request-state key from every other key
	// derived from ui.cookie_key.
	consentKeyLabel = "engram-consent-v1"
)

// consentSigner issues and verifies the request state that binds a consent
// answer to one tool, caller, argument set and set of records to change.
type consentSigner struct {
	key []byte
	now func() time.Time
}

// newConsentSigner derives the signing key from cookieKey, so replicas that
// share it accept each other's states. Without one it uses a random per-process
// key. A nil now means time.Now.
func newConsentSigner(cookieKey []byte, now func() time.Time) (*consentSigner, error) {
	if len(cookieKey) == 0 {
		cookieKey = make([]byte, 32)
		if _, err := rand.Read(cookieKey); err != nil {
			return nil, fmt.Errorf("generate consent key: %w", err)
		}
	}
	key, err := webauth.DeriveKey(cookieKey, consentKeyLabel)
	if err != nil {
		return nil, err
	}
	if now == nil {
		now = time.Now
	}
	return &consentSigner{key: key, now: now}, nil
}

// consentBinding is what a consent answer is valid for.
type consentBinding struct {
	Tool     string `json:"tool"`
	Owner    string `json:"owner"`
	ArgsHash string `json:"args"`
	// Targets hashes the ids the call would change when the form was built.
	Targets string `json:"targets"`
}

type consentState struct {
	consentBinding
	Request string `json:"request"`
	Expires int64  `json:"expires"`
}

// consentVerdict is the outcome of verifying a request state.
type consentVerdict int

const (
	// consentStateInvalid is a forged or mutated state, or one issued for a
	// different call or record set.
	consentStateInvalid consentVerdict = iota
	// consentStateExpired is a genuine state for this call that ran out.
	consentStateExpired
	// consentStateValid is a genuine, current state for this call.
	consentStateValid
)

// consentHash hashes a typed argument struct or an id list. json.Marshal has a
// fixed field order, which makes the encoding canonical.
func consentHash(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("hash consent binding: %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func (s *consentSigner) tag(payload []byte) []byte {
	mac := hmac.New(sha256.New, s.key)
	mac.Write(payload)
	return mac.Sum(nil)
}

// issue returns a fresh input request id and the signed state that names it.
func (s *consentSigner) issue(b consentBinding) (requestID, state string, err error) {
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", "", fmt.Errorf("generate consent request id: %w", err)
	}
	requestID = "consent-" + hex.EncodeToString(nonce[:])
	payload, err := json.Marshal(consentState{
		consentBinding: b,
		Request:        requestID,
		Expires:        s.now().Add(consentStateTTL).UnixNano(),
	})
	if err != nil {
		return "", "", fmt.Errorf("encode consent state: %w", err)
	}
	return requestID, base64.RawURLEncoding.EncodeToString(append(payload, s.tag(payload)...)), nil
}

// verify checks state against the current call and returns the input request id
// it was issued for. The id is empty when the verdict is consentStateInvalid.
func (s *consentSigner) verify(state string, b consentBinding) (string, consentVerdict) {
	// The base64 decoder skips CR and LF even in strict mode, and strict mode
	// is what rejects a flipped unused trailing bit: without both checks a
	// mutated string decodes to the signed bytes.
	if strings.ContainsAny(state, "\r\n") {
		return "", consentStateInvalid
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(state)
	if err != nil || len(raw) <= sha256.Size {
		return "", consentStateInvalid
	}
	payload, tag := raw[:len(raw)-sha256.Size], raw[len(raw)-sha256.Size:]
	if !hmac.Equal(tag, s.tag(payload)) {
		return "", consentStateInvalid
	}
	var st consentState
	if err := json.Unmarshal(payload, &st); err != nil || st.consentBinding != b {
		return "", consentStateInvalid
	}
	if s.now().UnixNano() >= st.Expires {
		return st.Request, consentStateExpired
	}
	return st.Request, consentStateValid
}

// multiRoundTripVersion is the first protocol version whose requests carry
// input responses themselves. For an older session go-sdk elicits during the
// call and runs the handler again.
const multiRoundTripVersion = "2026-07-28"

// consentFormMaxRecords bounds the record lines one consent form lists.
const consentFormMaxRecords = 20

// supportsFormElicitation reports whether the client can show a form. An empty
// elicitation object declares form mode, so only a URL-only object does not.
func supportsFormElicitation(caps *mcp.ClientCapabilities) bool {
	if caps == nil || caps.Elicitation == nil {
		return false
	}
	return caps.Elicitation.Form != nil || caps.Elicitation.URL == nil
}

// legacySession reports whether go-sdk answers input requests for this call
// itself. Only a request of 2026-07-28 or later names its protocol version in
// _meta. The version a client asked for in initialize does not tell: go-sdk
// negotiates it down.
func legacySession(req *mcp.CallToolRequest) bool {
	version, _ := req.Params.GetMeta()[mcp.MetaKeyProtocolVersion].(string)
	return version < multiRoundTripVersion
}

// refusedAnswer is the refusal a call carries, if any. A decline or cancel
// stops the call whatever the state, the capabilities or the records now say:
// it can only prevent a write, so it needs no verification.
func refusedAnswer(req *mcp.CallToolRequest, field string) error {
	for _, response := range req.Params.InputResponses {
		answer, ok := response.(*mcp.ElicitResult)
		switch {
		case !ok:
		case answer.Action == "decline":
			return consentRefusal(field, "the user declined the request")
		case answer.Action == "cancel":
			return consentRefusal(field, "the user cancelled the request")
		}
	}
	return nil
}

// consentCall describes one consent-gated tool call: field names the argument a
// refusal attributes, args and targets (the ids the call would change) are what
// the answer is bound to.
type consentCall struct {
	tool, field, owner string
	args               any
	targets            []string
}

func (c consentCall) binding() (consentBinding, error) {
	args, err := consentHash(c.args)
	if err != nil {
		return consentBinding{}, err
	}
	targets := slices.Clone(c.targets)
	slices.Sort(targets)
	set, err := consentHash(targets)
	if err != nil {
		return consentBinding{}, err
	}
	return consentBinding{Tool: c.tool, Owner: c.owner, ArgsHash: args, Targets: set}, nil
}

// ask runs the consent step for a call that carries no refusal. A nil result
// with a nil error means the user accepted: an accepting answer to a current
// state issued for this exact call and record set. Anything else gets a fresh
// form, except on a legacy session, where it is refused so that one call shows
// at most one form.
func (s *consentSigner) ask(ctx context.Context, req *mcp.CallToolRequest, call consentCall, message string) (*mcp.CallToolResult, error) {
	binding, err := call.binding()
	if err != nil {
		return nil, err
	}
	if state := req.Params.RequestState; state != "" {
		requestID, verdict := s.verify(state, binding)
		why := "the answer does not match the records this call would change"
		switch verdict {
		case consentStateValid:
			if answer, ok := req.Params.InputResponses[requestID].(*mcp.ElicitResult); ok && answer.Action == "accept" {
				return nil, nil
			}
			why = "the client sent no decision"
		case consentStateExpired:
			why = "the consent request expired before the user answered"
		case consentStateInvalid:
		}
		// The state itself is never logged: it is what a replay needs.
		slog.WarnContext(ctx, "consent answer not accepted", "tool", call.tool, "reason", why)
		if legacySession(req) {
			return nil, consentRefusal(call.field, why)
		}
	}
	requestID, state, err := s.issue(binding)
	if err != nil {
		return nil, err
	}
	return &mcp.CallToolResult{
		InputRequests: mcp.InputRequestMap{requestID: &mcp.ElicitParams{
			Mode:    "form",
			Message: message,
			// No properties: accepting the form is the consent.
			RequestedSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		}},
		RequestState: state,
	}, nil
}

func consentRefusal(field, why string) error {
	return argErrf(classPrecondition, HintConsentDeclined, field, "%s; nothing changed", why)
}

// consentCheckFailed marks a read failure before the form, so the caller knows
// that no write ran.
func consentCheckFailed(err error) error {
	return fmt.Errorf("consent check failed, nothing changed: %w", err)
}

// consentText holds caller text to one line without control or format runes,
// so it cannot add lines to a form or reorder what it shows.
func consentText(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, strings.Join(strings.Fields(text), " "))
}

// consentRecordLine names one record in a form.
func (d *deps) consentRecordLine(m store.Memory) string {
	id := m.ShortID
	if id == "" {
		id = m.ID
	}
	summary, _ := summaryOrTruncation(m, d.summaryMaxChars)
	return "- " + id + ": " + consentText(summary)
}

func consentFormMessage(head string, lines []string) string {
	if extra := len(lines) - consentFormMaxRecords; extra > 0 {
		lines = append(lines[:consentFormMaxRecords:consentFormMaxRecords], fmt.Sprintf("and %d more", extra))
	}
	return head + "\n" + strings.Join(lines, "\n")
}

// archivePreview is the shape of Store.PreviewArchive and PreviewRestore.
type archivePreview func(context.Context, string, store.Subject) (store.ArchiveResult, store.Memory, error)

// gateReply is what a gate returns in place of the core method: a form to
// answer, or the result of a call that changes nothing.
type gateReply struct {
	result *mcp.CallToolResult
	output any
}

func (r *gateReply) parts() (*mcp.CallToolResult, any) {
	if r == nil {
		return nil, nil
	}
	return r.result, r.output
}

// askReply runs the consent step and wraps a pending form.
func (d *deps) askReply(ctx context.Context, req *mcp.CallToolRequest, call consentCall, message string) (*gateReply, error) {
	form, err := d.consent.ask(ctx, req, call, message)
	if form == nil || err != nil {
		return nil, err
	}
	return &gateReply{result: form}, nil
}

// The gates below run before a core method. (nil, nil) lets the handler call
// it: the client cannot show a form, the call is invalid (the core rejects
// it), or the user accepted. A call that would change nothing is answered here
// and never reaches a write, so a record that arrives meanwhile is not changed
// without a form. A read failure other than not-found stops the call.

func (d *deps) archiveConsent(ctx context.Context, req *mcp.CallToolRequest, c caller, tool, verb, already string, a archiveArgs, preview archivePreview) (*gateReply, error) {
	if err := refusedAnswer(req, "ids"); err != nil {
		return nil, err
	}
	if !supportsFormElicitation(req.ClientCapabilities()) || validateArchiveIDs(a.IDs) != nil {
		return nil, nil
	}
	var lines, targets []string
	var unchanged []archiveResult
	seen := map[string]bool{}
	for _, token := range a.IDs {
		id, err := d.st.ResolvePointID(ctx, token)
		if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrAmbiguousShortID) {
			unchanged = append(unchanged, archiveResult{Requested: token, Outcome: outcomeNotFound})
			continue
		}
		if err != nil {
			return nil, consentCheckFailed(err)
		}
		res, m, err := preview(ctx, id, c.Subj)
		if errors.Is(err, store.ErrNotFound) {
			unchanged = append(unchanged, archiveResult{Requested: token, Outcome: outcomeNotFound})
			continue
		}
		if err != nil {
			return nil, consentCheckFailed(err)
		}
		if res.Outcome != store.ArchiveOutcomeChanged {
			unchanged = append(unchanged, archiveResult{Requested: token, ID: id, Outcome: already})
			continue
		}
		if !seen[id] {
			seen[id] = true
			targets = append(targets, id)
			lines = append(lines, d.consentRecordLine(m))
		}
	}
	if len(targets) == 0 {
		return &gateReply{result: textResult(archiveSummaryText(unchanged)), output: map[string]any{"results": unchanged}}, nil
	}
	head := fmt.Sprintf("%s will %s these memories (%d):", tool, verb, len(lines))
	return d.askReply(ctx, req, consentCall{tool: tool, field: "ids", owner: c.Subj.Owner(), args: a, targets: targets}, consentFormMessage(head, lines))
}

func (d *deps) deleteConsent(ctx context.Context, req *mcp.CallToolRequest, c caller, a idArgs) (*gateReply, error) {
	if err := refusedAnswer(req, "id"); err != nil {
		return nil, err
	}
	if !supportsFormElicitation(req.ClientCapabilities()) || requireID(a.ID) != nil {
		return nil, nil
	}
	// The two not-found errors are the ones deleteMemory returns.
	id, err := d.st.ResolvePointID(ctx, a.ID)
	if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrAmbiguousShortID) {
		return nil, err
	}
	if err != nil {
		return nil, consentCheckFailed(err)
	}
	m, err := d.st.PreviewDelete(ctx, id, c.Subj)
	if errors.Is(err, store.ErrNotFound) {
		return nil, fmt.Errorf("%w: %s", store.ErrNotFound, a.ID)
	}
	if err != nil {
		return nil, consentCheckFailed(err)
	}
	message := consentFormMessage("delete_memory will permanently delete this memory:", []string{d.consentRecordLine(m)})
	return d.askReply(ctx, req, consentCall{tool: "delete_memory", field: "id", owner: c.Subj.Owner(), args: a, targets: []string{id}}, message)
}

func (d *deps) deleteAllConsent(ctx context.Context, req *mcp.CallToolRequest, c caller, a scopeArgs) (*gateReply, error) {
	if err := refusedAnswer(req, "scope"); err != nil {
		return nil, err
	}
	if !supportsFormElicitation(req.ClientCapabilities()) || a.Scope == "" {
		return nil, nil
	}
	targets, err := d.st.PreviewDeleteAll(ctx, a.Scope, c.Subj)
	if err != nil {
		return nil, consentCheckFailed(err)
	}
	if len(targets) == 0 {
		return &gateReply{result: textResult("scope cleared")}, nil
	}
	message := fmt.Sprintf("delete_all will permanently delete the %d memories you own in scope %s.", len(targets), consentText(a.Scope))
	return d.askReply(ctx, req, consentCall{tool: "delete_all", field: "scope", owner: c.Subj.Owner(), args: a, targets: targets}, message)
}
