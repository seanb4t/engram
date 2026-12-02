// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/seanb4t/engram/internal/webauth"
)

// signedToken seals a payload as the base64url of the payload bytes followed
// by their HMAC-SHA256 tag, with no padding. The consent state and the fetch
// receipt share it; only their payload types differ.
type signedToken struct {
	key []byte
}

// newSignedToken derives the key for label from cookieKey, so replicas that
// share it accept each other's tokens. Without one it uses a random
// per-process key.
func newSignedToken(cookieKey []byte, label string) (signedToken, error) {
	if len(cookieKey) == 0 {
		cookieKey = make([]byte, 32)
		if _, err := rand.Read(cookieKey); err != nil {
			return signedToken{}, fmt.Errorf("generate %s key: %w", label, err)
		}
	}
	key, err := webauth.DeriveKey(cookieKey, label)
	if err != nil {
		return signedToken{}, err
	}
	return signedToken{key: key}, nil
}

func (s signedToken) tag(payload []byte) []byte {
	mac := hmac.New(sha256.New, s.key)
	mac.Write(payload)
	return mac.Sum(nil)
}

func (s signedToken) seal(payload []byte) string {
	return base64.RawURLEncoding.EncodeToString(append(payload, s.tag(payload)...))
}

// open returns the payload of a token that seal made with the same key.
func (s signedToken) open(token string) ([]byte, bool) {
	// The base64 decoder skips CR and LF even in strict mode, and strict mode
	// is what rejects a flipped unused trailing bit: without both checks a
	// mutated string decodes to the signed bytes.
	if strings.ContainsAny(token, "\r\n") {
		return nil, false
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) <= sha256.Size {
		return nil, false
	}
	payload, tag := raw[:len(raw)-sha256.Size], raw[len(raw)-sha256.Size:]
	if !hmac.Equal(tag, s.tag(payload)) {
		return nil, false
	}
	return payload, true
}
