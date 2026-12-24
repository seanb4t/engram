// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package egress

import (
	"bytes"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func mustAllow(t *testing.T, list string) Allowlist {
	t.Helper()
	a, err := ParseAllowlist(list)
	if err != nil {
		t.Fatalf("ParseAllowlist(%q) = %v", list, err)
	}
	return a
}

func hintOf(err error) TargetHint {
	if te, ok := errors.AsType[*TargetError](err); ok {
		return te.Hint
	}
	return ""
}

// check runs the shape checks and then the allowlist, as a caller does.
func check(a Allowlist, raw string) (Target, error) {
	tg, err := Shape(raw, nil)
	if err != nil {
		return Target{}, err
	}
	return tg, a.Check(tg)
}

func TestEgressTarget(t *testing.T) {
	t.Run("An allowlisted https URL is requested", func(t *testing.T) {
		tg, err := check(mustAllow(t, "pkg.go.dev"), "https://pkg.go.dev/net/http")
		if err != nil || tg.URL != "https://pkg.go.dev/net/http" {
			t.Fatalf("got %+v, %v", tg, err)
		}
	})
	refused := []struct {
		name, list, url string
		hint            TargetHint
	}{
		{"A host that is not on the allowlist", "pkg.go.dev", "https://example.com/", HintEnum},
		{"A plain http URL", "pkg.go.dev", "http://pkg.go.dev/", HintFormat},
		{"A URL with user information", "pkg.go.dev", "https://user:secret@pkg.go.dev/", HintFormat},
		{"A port other than 443", "pkg.go.dev", "https://pkg.go.dev:8443/", HintFormat},
		{"A URL that does not parse", "pkg.go.dev", "https://[::1", HintFormat},
		{"A subdomain is a different host", "go.dev", "https://pkg.go.dev/", HintEnum},
		{"An empty URL", "pkg.go.dev", "", HintRequired},
		{"A URL over the bound", "pkg.go.dev", "https://pkg.go.dev/" + strings.Repeat("a", MaxURLBytes), HintTooLong},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			_, err := check(mustAllow(t, c.list), c.url)
			if got := hintOf(err); got != c.hint {
				t.Fatalf("hint = %q (%v), want %q", got, err, c.hint)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Fatalf("error %q echoes the user information", err)
			}
		})
	}
	t.Run("Case and a trailing dot", func(t *testing.T) {
		tg, err := check(mustAllow(t, "pkg.go.dev"), "https://PKG.go.dev./net/http#Client")
		if err != nil || tg.URL != "https://pkg.go.dev/net/http" {
			t.Fatalf("got %+v, %v", tg, err)
		}
	})
	t.Run("The query is kept as sent", func(t *testing.T) {
		tg, err := check(mustAllow(t, "pkg.go.dev"), "https://pkg.go.dev/search?q=b&a=1")
		if err != nil || tg.URL != "https://pkg.go.dev/search?q=b&a=1" {
			t.Fatalf("got %+v, %v", tg, err)
		}
	})
	t.Run("A test port replaces 443", func(t *testing.T) {
		if _, err := Shape("https://127.0.0.1:8443/", []int{8443}); err != nil {
			t.Fatalf("Shape = %v", err)
		}
		if _, err := Shape("https://127.0.0.1/", []int{8443}); hintOf(err) != HintFormat {
			t.Fatalf("Shape on 443 with test ports = %v, want format", err)
		}
	})
}

// FuzzEgressTarget pins the target check: an accepted target is https on port
// 443 with no user information, its host is an allowlist entry, and it equals
// its own canonical form.
func FuzzEgressTarget(f *testing.F) {
	for _, s := range []string{
		"https://pkg.go.dev/net/http", "https://PKG.go.dev./x#y", "http://pkg.go.dev/",
		"https://user:pw@pkg.go.dev/", "https://pkg.go.dev:8443/", "https://[::1", "https://go.dev/?q=1",
		"https://pkg.go.dev:443/", "https://xn--bcher-kva.example/", "https://bücher.example/",
	} {
		f.Add(s)
	}
	a := TestAllowlist("pkg.go.dev", "go.dev", "xn--bcher-kva.example")
	f.Fuzz(func(t *testing.T, raw string) {
		fuzzAdmitOracle(t, a, raw)
		tg, err := check(a, raw)
		if err != nil {
			if hintOf(err) == "" {
				t.Fatalf("refusal %v carries no hint", err)
			}
			return
		}
		u, perr := profile.Parse(tg.URL)
		if perr != nil {
			t.Fatalf("accepted %q does not parse: %v", tg.URL, perr)
		}
		if u.Scheme() != "https" || u.Port() != "" || u.Username() != "" || u.Password() != "" {
			t.Fatalf("accepted %q breaks the scheme, port or user rule", tg.URL)
		}
		if a.Check(Target{Host: u.Hostname()}) != nil || u.Hostname() != tg.Host {
			t.Fatalf("accepted %q has a host off the allowlist", tg.URL)
		}
		if u.Href(true) != tg.URL {
			t.Fatalf("accepted %q is not canonical: %q", tg.URL, u.Href(true))
		}
	})
}

// fuzzAdmitOracle holds that Admit accepts raw exactly when Shape accepts it
// and Check accepts the target, and that it then returns that target.
func fuzzAdmitOracle(t *testing.T, a Allowlist, raw string) {
	t.Helper()
	got, gotErr := a.Admit(raw, nil)
	want, shapeErr := Shape(raw, nil)
	wantOK := shapeErr == nil && a.Check(want) == nil
	if (gotErr == nil) != wantOK {
		t.Fatalf("Admit(%q) err = %v, want accepted = %v", raw, gotErr, wantOK)
	}
	if gotErr == nil && got != want {
		t.Fatalf("Admit(%q) = %+v, want %+v", raw, got, want)
	}
	if gotErr != nil && hintOf(gotErr) == "" {
		t.Fatalf("Admit refusal %v carries no hint", gotErr)
	}
}

func TestEgressAdmit(t *testing.T) {
	cases := []struct {
		name, list, url, want string
		hint                  TargetHint
	}{
		{"A host on the allowlist is checked", "pkg.go.dev", "https://PKG.go.dev./net/http", "https://pkg.go.dev/net/http", ""},
		{"A host off the allowlist is never fetched", "pkg.go.dev", "https://example.org/page", "", HintEnum},
		{"A subdomain is not covered by its parent", "go.dev", "https://pkg.go.dev/net/http", "", HintEnum},
		{"An http URL is never fetched", "pkg.go.dev", "http://pkg.go.dev/net/http", "", HintFormat},
		{"A URL with user information is never fetched", "pkg.go.dev", "https://user:secret@pkg.go.dev/x", "", HintFormat},
		{"A port other than 443 is never fetched", "pkg.go.dev", "https://pkg.go.dev:8443/x", "", HintFormat},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var logs bytes.Buffer
			prev := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
			t.Cleanup(func() { slog.SetDefault(prev) })

			tg, err := mustAllow(t, c.list).Admit(c.url, nil)
			if c.hint == "" {
				if err != nil || tg.URL != c.want {
					t.Fatalf("Admit = %+v, %v; want %q", tg, err, c.want)
				}
				return
			}
			if got := hintOf(err); got != c.hint {
				t.Fatalf("hint = %q (%v), want %q", got, err, c.hint)
			}
			if strings.Contains(err.Error(), "secret") || strings.Contains(logs.String(), "secret") {
				t.Fatalf("the refusal or a log record holds the password: %v / %q", err, logs.String())
			}
		})
	}
}

// TestPropertyAllowlistHosts holds that Hosts returns each entry of any
// allowlist one time in order, and that Check accepts each of them.
func TestPropertyAllowlistHosts(t *testing.T) {
	host := rapid.StringMatching(`[a-z][a-z0-9]{0,8}(\.[a-z][a-z0-9]{0,8}){1,3}`)
	rapid.Check(t, func(t *rapid.T) {
		entries := rapid.SliceOf(host).Draw(t, "entries")
		a, err := ParseAllowlist(strings.Join(entries, ","))
		if err != nil {
			t.Fatalf("ParseAllowlist(%q) = %v", entries, err)
		}
		want := slices.Clone(entries)
		slices.Sort(want)
		want = slices.Compact(want)
		got := a.Hosts()
		if !slices.Equal(got, want) {
			t.Fatalf("Hosts() = %q, want %q", got, want)
		}
		for _, h := range got {
			if err := a.Check(Target{Host: h}); err != nil {
				t.Fatalf("Check(%q) = %v, want accepted", h, err)
			}
		}
	})
}
