// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/summarize"
)

// FuzzFetchSourceArgs fuzzes the argument checks of fetch_source.
func FuzzFetchSourceArgs(f *testing.F) {
	f.Add(docURL, "What is a Client?")
	f.Add("", "q")
	f.Add("https://pkg.go.dev/"+strings.Repeat("a", 2040), " \t ")
	f.Add("https://user:pw@pkg.go.dev/", strings.Repeat("q", 1025))
	f.Add("https://pkg.go.dev:8443/x", "q")
	d := &deps{}
	f.Fuzz(func(t *testing.T, url, question string) {
		_, q, err := d.fetchArgs(fetchSourceArgs{URL: url, Question: question})
		if url == "" {
			if ae, ok := errors.AsType[*argError](err); !ok || ae.Fields[0] != "url" || ae.Hint != HintRequired {
				t.Fatalf("empty url: err = %v, want url required", err)
			}
			return
		}
		if err != nil {
			if _, ok := errors.AsType[*argError](err); !ok {
				t.Fatalf("err = %v, want an argError", err)
			}
			if strings.Contains(err.Error(), url) && len(url) > 8 {
				t.Fatalf("the rejection %q echoes the url", err)
			}
			return
		}
		if len(url) > egress.MaxURLBytes || strings.TrimSpace(question) == "" || len(question) > maxFetchQuestionBytes || q == "" {
			t.Fatalf("accepted url of %d bytes and question %q", len(url), question)
		}
	})
}

// TestPropertyFetchWritesNothing runs random fetch outcomes against a deps
// whose store is a nil memStore, so any store call panics, and whose summary
// and usage queues are unstarted, so any enqueue stays in the channel.
func TestPropertyFetchWritesNothing(t *testing.T) {
	model := newScriptedModel(t, "answer")
	downModel := newScriptedModel(t, "answer")
	downModel.mu.Lock()
	downModel.down = true
	downModel.mu.Unlock()
	rejected := []fetchSourceArgs{
		{URL: "", Question: "q"},
		{URL: "https://pkg.go.dev/", Question: " \t "},
		{URL: "https://pkg.go.dev/", Question: strings.Repeat("q", maxFetchQuestionBytes+1)},
		{URL: "http://pkg.go.dev/", Question: "q"},
		{URL: "https://example.com/", Question: "q"},
		{URL: "https://pkg.go.dev/" + strings.Repeat("a", egress.MaxURLBytes), Question: "q"},
	}
	classes := []egress.Class{"", egress.ClassBlockedAddress, egress.ClassRedirectBlocked, egress.ClassTooLarge,
		egress.ClassTimeout, egress.ClassHTTPError, egress.ClassNetwork}
	rapid.Check(t, func(rt *rapid.T) {
		sq := &summaryQueue{ch: make(chan string, 8)}
		uq := &usageQueue{ch: make(chan string, 8)}
		prov := &scriptedProvider{page: htmlPage(rapid.SampledFrom([]string{"", "text", strings.Repeat("z", 3000)}).Draw(rt, "text"))}
		if c := rapid.SampledFrom(classes).Draw(rt, "class"); c != "" {
			prov.err = &egress.Failure{Class: c, Status: rapid.SampledFrom([]int{0, 200, 302, 404}).Draw(rt, "status")}
		}
		if rapid.Bool().Draw(rt, "pdf") {
			prov.page.Media, prov.page.Text = egress.MediaPDF, ""
		}
		modelURL := model.srv.URL
		if rapid.Bool().Draw(rt, "model down") {
			modelURL = downModel.srv.URL
		}
		red := summarize.New(modelURL, "k", "m", 2000)
		d := &deps{
			st: struct{ memStore }{}, summaryQueue: sq, usageQueue: uq, receipts: testReceiptSigner(t),
			fetch: &fetcher{provider: prov, reducer: red, allow: egress.TestAllowlist("pkg.go.dev"), inputChars: 1000},
		}
		path := rapid.StringMatching(`[a-z0-9/]{0,40}`).Draw(rt, "path")
		question := rapid.StringMatching(`[ -~]{1,200}`).Filter(func(s string) bool { return strings.TrimSpace(s) != "" }).Draw(rt, "question")
		args := fetchSourceArgs{URL: "https://pkg.go.dev/" + path, Question: question}
		reject := rapid.Bool().Draw(rt, "rejected input")
		if reject {
			args = rapid.SampledFrom(rejected).Draw(rt, "rejected")
		}
		func() {
			defer func() {
				if p := recover(); p != nil {
					rt.Fatalf("fetchSource touched the store: %v", p)
				}
			}()
			res, err := d.fetchSource(context.Background(), alice, args)
			if reject {
				if _, ok := errors.AsType[*argError](err); !ok {
					rt.Fatalf("fetchSource(%+v) = %v, want an argument error", args, err)
				}
				return
			}
			if err != nil || !utf8.ValidString(res.Answer) {
				rt.Fatalf("fetchSource = %+v, %v", res, err)
			}
		}()
		if len(sq.ch) != 0 || len(uq.ch) != 0 {
			rt.Fatalf("enqueues: summary %d, usage %d; want 0", len(sq.ch), len(uq.ch))
		}
	})
}
