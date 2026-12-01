// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package egress

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"mime"
	"net/url"
	"strings"

	readability "codeberg.org/readeck/go-readability/v2"
)

// MediaClass is the coarse type of an answer.
type MediaClass string

// The media classes of an answer.
const (
	MediaHTML  MediaClass = "html"
	MediaPDF   MediaClass = "pdf"
	MediaText  MediaClass = "text"
	MediaOther MediaClass = "other"
)

// ClassOf maps a Content-Type header to a media class.
func ClassOf(contentType string) MediaClass {
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return MediaOther
	}
	switch {
	case mt == "text/html" || mt == "application/xhtml+xml":
		return MediaHTML
	case mt == "application/pdf":
		return MediaPDF
	case strings.HasPrefix(mt, "text/"):
		return MediaText
	}
	return MediaOther
}

// Content is the main text of an answer and its hash.
type Content struct {
	Media MediaClass
	// Text is the readable text of an html page with each white space run
	// folded to one space, the body of a text answer, and empty otherwise.
	Text string
	// Hash is the lower-case hex SHA-256 of Text for html, and of the body
	// bytes for every other class.
	Hash string
}

// Extract reads the main text and the hash of a whole answer.
func Extract(body []byte, contentType, finalURL string) Content {
	c := Content{Media: ClassOf(contentType)}
	switch c.Media {
	case MediaHTML:
		c.Text = mainText(body, finalURL)
		c.Hash = hashOf([]byte(c.Text))
		return c
	case MediaText:
		c.Text = strings.ToValidUTF8(string(body), "�")
	}
	c.Hash = hashOf(body)
	return c
}

func mainText(body []byte, finalURL string) string {
	u, err := url.Parse(finalURL)
	if err != nil {
		u = nil
	}
	a, err := readability.FromReader(bytes.NewReader(body), u)
	if err != nil || a.Node == nil {
		return ""
	}
	var b strings.Builder
	if err := a.RenderText(&b); err != nil {
		return ""
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
