// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"testing"
	"time"

	"pgregory.net/rapid"
)

func testReceiptSigner(t testing.TB) *receiptSigner {
	t.Helper()
	s, err := newReceiptSigner([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func sampleReceipt() fetchReceipt {
	return fetchReceipt{
		Owner: "alice", URL: "https://pkg.go.dev/net/http", FinalURL: "https://pkg.go.dev/net/http",
		Status: 200, ETag: `"abc"`, LastModified: "Mon, 30 Nov 2026 10:00:00 GMT",
		ContentHash: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", MediaClass: "html",
		FetchedAt: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC),
	}
}

func TestFetchReceipt(t *testing.T) {
	s := testReceiptSigner(t)
	tok, err := s.issueReceipt(sampleReceipt())
	if err != nil {
		t.Fatal(err)
	}
	t.Run("A receipt reads back", func(t *testing.T) {
		got, ok := s.verifyReceipt(tok)
		want := sampleReceipt()
		want.V = receiptVersion
		if !ok || got != want {
			t.Fatalf("verifyReceipt = %+v, %v; want %+v", got, ok, want)
		}
	})
	t.Run("A receipt that a client changed", func(t *testing.T) {
		b := []byte(tok)
		b[len(receiptPrefix)+5] ^= 0x01
		if _, ok := s.verifyReceipt(string(b)); ok {
			t.Fatal("verifyReceipt accepted a changed receipt")
		}
	})
	t.Run("a changed unused low bit of the last character", func(t *testing.T) {
		r := sampleReceipt()
		var body string
		for {
			tk, err := s.issueReceipt(r)
			if err != nil {
				t.Fatal(err)
			}
			body = tk[len(receiptPrefix):]
			if trailingBitTwin(body) != "" {
				break
			}
			r.Owner += "x"
		}
		if _, ok := s.verifyReceipt(receiptPrefix + trailingBitTwin(body)); ok {
			t.Fatal("verifyReceipt accepted a token whose last character changed only in unused bits")
		}
	})
	t.Run("an added CR or LF", func(t *testing.T) {
		for _, c := range []string{"\r", "\n"} {
			if _, ok := s.verifyReceipt(tok[:10] + c + tok[10:]); ok {
				t.Fatalf("verifyReceipt accepted a token with %q", c)
			}
		}
	})
	t.Run("another key", func(t *testing.T) {
		other, err := newReceiptSigner([]byte("another-cookie-key-0123456789abcd"))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := other.verifyReceipt(tok); ok {
			t.Fatal("verifyReceipt accepted a token of another key")
		}
	})
	t.Run("a consent state is not a receipt", func(t *testing.T) {
		if _, ok := s.verifyReceipt(receiptPrefix + s.token.seal([]byte(`{"v":2}`))); ok {
			t.Fatal("verifyReceipt accepted an unknown version")
		}
	})
}

func TestPropertyReceiptTamper(t *testing.T) {
	s := testReceiptSigner(t)
	rapid.Check(t, func(rt *rapid.T) {
		r := sampleReceipt()
		r.Owner = rapid.StringMatching(`[a-z@.]{1,40}`).Draw(rt, "owner")
		r.Status = rapid.IntRange(200, 599).Draw(rt, "status")
		tok, err := s.issueReceipt(r)
		if err != nil {
			rt.Fatal(err)
		}
		i := rapid.IntRange(0, len(tok)-1).Draw(rt, "index")
		c := rapid.Byte().Filter(func(c byte) bool { return c != tok[i] }).Draw(rt, "byte")
		changed := tok[:i] + string([]byte{c}) + tok[i+1:]
		if _, ok := s.verifyReceipt(changed); ok {
			rt.Fatalf("verifyReceipt accepted %q, a one-byte change of %q", changed, tok)
		}
	})
}
