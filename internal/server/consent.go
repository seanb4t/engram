// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// This file implements the server-side consent gate for the destructive and
// state-changing MCP tools (archive_memory, restore_memory, delete_memory,
// delete_all). The gate lives only in the MCP tool layer: the Connect and CLI
// lanes keep their own confirmation.

package server

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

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
