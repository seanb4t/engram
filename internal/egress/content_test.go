// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package egress

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

var words = strings.Fields(`The http package provides HTTP client and server implementations.
Get, Head, Post and PostForm make HTTP requests. The caller must close the response body
when finished with it. For control over HTTP client headers, redirect policy and other
settings, create a Client. Clients and Transports are safe for concurrent use by multiple
goroutines and for efficiency should only be created once and re-used.`)

func page(sep func(i int) string) []byte {
	var b strings.Builder
	b.WriteString("<html><head><title>net/http</title></head><body><nav>menu</nav><article><h1>Overview</h1>")
	for p := range 3 {
		b.WriteString("<p>")
		for i, w := range words {
			if i > 0 {
				b.WriteString(sep(p*len(words) + i))
			}
			b.WriteString(w)
		}
		b.WriteString("</p>")
	}
	b.WriteString("</article></body></html>")
	return []byte(b.String())
}

// sha256Hex is the hash the spec names: SHA-256 as lower-case hex.
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestEgressContent(t *testing.T) {
	t.Run("The hash ignores white space layout", func(t *testing.T) {
		a := Extract(page(func(int) string { return " " }), "text/html; charset=utf-8", "https://pkg.go.dev/net/http")
		b := Extract(page(func(int) string { return "\n\t  " }), "text/html", "https://pkg.go.dev/net/http")
		if a.Media != MediaHTML || a.Text == "" || a.Hash != b.Hash {
			t.Fatalf("got %q %q / %q, want html, a main text and equal hashes", a.Media, a.Hash, b.Hash)
		}
		if strings.Contains(a.Text, "  ") || strings.Contains(a.Text, "menu") {
			t.Fatalf("main text %q holds a white space run or the navigation", a.Text)
		}
	})
	t.Run("A PDF answer", func(t *testing.T) {
		body := []byte("%PDF-1.7 bytes")
		c := Extract(body, "application/pdf", "https://go.dev/x.pdf")
		if c.Media != MediaPDF || c.Text != "" || c.Hash != sha256Hex(body) {
			t.Fatalf("got %+v, want pdf, no main text and the hash of the body bytes", c)
		}
	})
	for ct, want := range map[string]MediaClass{
		"application/xhtml+xml": MediaHTML, "text/plain; charset=utf-8": MediaText,
		"text/markdown": MediaText, "application/json": MediaOther, "": MediaOther,
	} {
		t.Run("media class of "+ct, func(t *testing.T) {
			if got := ClassOf(ct); got != want {
				t.Fatalf("ClassOf(%q) = %q, want %q", ct, got, want)
			}
		})
	}
	t.Run("a text answer is its own main text", func(t *testing.T) {
		c := Extract([]byte("line one\nline two"), "text/plain", "https://go.dev/x.txt")
		if c.Text != "line one\nline two" || c.Hash != "b6858b03a6cae635deeaeab09a74e598979b72c917cbfff0bb3fe2cd05111dbc" {
			t.Fatalf("got %+v", c)
		}
	})
}

func TestPropertyContentHash(t *testing.T) {
	base := Extract(page(func(int) string { return " " }), "text/html", "https://pkg.go.dev/net/http")
	rapid.Check(t, func(t *rapid.T) {
		runs := rapid.SliceOfN(rapid.StringMatching(`[ \t\n\r]{1,6}`), 3*len(words), 3*len(words)).Draw(t, "runs")
		got := Extract(page(func(i int) string { return runs[i%len(runs)] }), "text/html", "https://pkg.go.dev/net/http")
		if got.Hash != base.Hash {
			t.Fatalf("hash %s differs from %s for a page that differs only in white space", got.Hash, base.Hash)
		}
	})
}
