// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// This file implements the server-side consent gate for the destructive and
// state-changing MCP tools (archive_memory, restore_memory, delete_memory,
// delete_all). The gate lives only in the MCP tool layer: the Connect and CLI
// lanes keep their own confirmation.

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
	"strings"
	"time"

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
// answer to one tool, caller and argument set.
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
}

type consentState struct {
	consentBinding
	Request string `json:"request"`
	Expires int64  `json:"expires"`
}

// consentVerdict is the outcome of verifying a request state.
type consentVerdict int

const (
	// consentStateInvalid is a forged, mutated or foreign state.
	consentStateInvalid consentVerdict = iota
	// consentStateExpired is a genuine state for this call that ran out.
	consentStateExpired
	// consentStateValid is a genuine, current state for this call.
	consentStateValid
)

// consentArgsHash hashes the tool arguments. json.Marshal of a typed argument
// struct has a fixed field order, which makes the encoding canonical.
func consentArgsHash(args any) (string, error) {
	b, err := json.Marshal(args)
	if err != nil {
		return "", fmt.Errorf("hash tool arguments: %w", err)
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

// multiRoundTripVersion is the first protocol version whose clients carry input
// requests themselves. go-sdk fulfils them for older sessions by eliciting and
// calling the handler once more.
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

func legacySession(req *mcp.CallToolRequest) bool {
	if req.Session == nil {
		return false
	}
	p := req.Session.InitializeParams()
	return p != nil && p.ProtocolVersion < multiRoundTripVersion
}

// consentCall describes one consent-gated tool call: field names the argument a
// refusal attributes, args is what the answer is bound to.
type consentCall struct {
	tool, field, owner string
	args               any
}

// ask runs the consent step. A nil result with a nil error means the user
// accepted. A non-nil result is the form the client must answer. A refusal is
// an error. Only an accepting answer to a current state issued for this exact
// call passes; anything else gets a fresh form.
func (s *consentSigner) ask(req *mcp.CallToolRequest, call consentCall, message string) (*mcp.CallToolResult, error) {
	hash, err := consentArgsHash(call.args)
	if err != nil {
		return nil, err
	}
	binding := consentBinding{Tool: call.tool, Owner: call.owner, ArgsHash: hash}
	if state := req.Params.RequestState; state != "" {
		requestID, verdict := s.verify(state, binding)
		switch verdict {
		case consentStateValid:
			if answer, ok := req.Params.InputResponses[requestID].(*mcp.ElicitResult); ok {
				switch answer.Action {
				case "accept":
					return nil, nil
				case "decline":
					return nil, consentRefusal(call.field, "the user declined the request")
				case "cancel":
					return nil, consentRefusal(call.field, "the user cancelled the request")
				}
			}
		case consentStateExpired:
			// A legacy session cannot be asked again within this call: a
			// second form would reach the client as an empty success.
			if legacySession(req) {
				return nil, consentRefusal(call.field, "the consent request expired before the user answered")
			}
		case consentStateInvalid:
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

// consentRecordLine names one record in a form.
func (d *deps) consentRecordLine(m store.Memory) string {
	id := m.ShortID
	if id == "" {
		id = m.ID
	}
	summary, _ := summaryOrTruncation(m, d.summaryMaxChars)
	return "- " + id + ": " + strings.Join(strings.Fields(summary), " ")
}

func consentFormMessage(head string, lines []string) string {
	if extra := len(lines) - consentFormMaxRecords; extra > 0 {
		lines = append(lines[:consentFormMaxRecords:consentFormMaxRecords], fmt.Sprintf("and %d more", extra))
	}
	return head + "\n" + strings.Join(lines, "\n")
}

// archivePreview is the shape of Store.PreviewArchive and PreviewRestore.
type archivePreview func(context.Context, string, store.Subject) (store.ArchiveResult, store.Memory, error)

// The four gates below decide whether a call needs consent. Each returns
// (nil, nil) to let the handler call its core method: the client cannot show a
// form, the call is invalid (the core rejects it), or it would change nothing.
// A preview failure other than not-found stops the call, so an unreadable
// store never skips the form.

func (d *deps) archiveConsent(ctx context.Context, req *mcp.CallToolRequest, c caller, tool, verb string, a archiveArgs, preview archivePreview) (*mcp.CallToolResult, error) {
	if !supportsFormElicitation(req.ClientCapabilities()) || validateArchiveIDs(a.IDs) != nil {
		return nil, nil
	}
	var lines []string
	seen := map[string]bool{}
	for _, token := range a.IDs {
		id, err := d.st.ResolvePointID(ctx, token)
		if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrAmbiguousShortID) {
			continue
		}
		if err != nil {
			return nil, err
		}
		res, m, err := preview(ctx, id, c.Subj)
		if errors.Is(err, store.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if res.Outcome == store.ArchiveOutcomeChanged && !seen[id] {
			seen[id] = true
			lines = append(lines, d.consentRecordLine(m))
		}
	}
	if len(lines) == 0 {
		return nil, nil
	}
	head := fmt.Sprintf("%s will %s these memories (%d):", tool, verb, len(lines))
	return d.consent.ask(req, consentCall{tool: tool, field: "ids", owner: c.Subj.Owner(), args: a}, consentFormMessage(head, lines))
}

func (d *deps) deleteConsent(ctx context.Context, req *mcp.CallToolRequest, c caller, a idArgs) (*mcp.CallToolResult, error) {
	if !supportsFormElicitation(req.ClientCapabilities()) || requireID(a.ID) != nil {
		return nil, nil
	}
	id, err := d.st.ResolvePointID(ctx, a.ID)
	if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrAmbiguousShortID) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m, err := d.st.PreviewDelete(ctx, id, c.Subj)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	message := consentFormMessage("delete_memory will permanently delete this memory:", []string{d.consentRecordLine(m)})
	return d.consent.ask(req, consentCall{tool: "delete_memory", field: "id", owner: c.Subj.Owner(), args: a}, message)
}

func (d *deps) deleteAllConsent(ctx context.Context, req *mcp.CallToolRequest, c caller, a scopeArgs) (*mcp.CallToolResult, error) {
	if !supportsFormElicitation(req.ClientCapabilities()) || a.Scope == "" {
		return nil, nil
	}
	n, err := d.st.PreviewDeleteAll(ctx, a.Scope, c.Subj)
	if err != nil || n == 0 {
		return nil, err
	}
	message := fmt.Sprintf("delete_all will permanently delete the %d memories you own in scope %s.", n, a.Scope)
	return d.consent.ask(req, consentCall{tool: "delete_all", field: "scope", owner: c.Subj.Owner(), args: a}, message)
}
