// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package e2e

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// TestServeReadyWithoutFlagService covers the scenario "Ready without the
// service": engram serve with ENGRAM_FLAGS_PROVIDER=ofrep and no flag service
// at the URL becomes ready, because no start step waits on the service.
func TestServeReadyWithoutFlagService(t *testing.T) {
	refused := fmt.Sprintf("http://127.0.0.1:%d", freePort(t))
	srv := launchServer(t, map[string]string{
		"ENGRAM_FLAGS_PROVIDER":  "ofrep",
		"ENGRAM_FLAGS_OFREP_URL": refused,
	})
	srv.waitReady(t, 45*time.Second)
	if got := get(t, srv.baseURL()+"/readyz"); got != http.StatusOK {
		t.Fatalf("GET /readyz with the flag service down = %d, want 200:\n%s", got, srv.logText())
	}
}

// TestServeOFREPWithEmptyRules covers the scenario "OFREP with an empty
// object": engram serve with ENGRAM_FLAGS_PROVIDER=ofrep and ENGRAM_FLAGS set
// to an object with no key starts with the OFREP provider and becomes ready.
func TestServeOFREPWithEmptyRules(t *testing.T) {
	refused := fmt.Sprintf("http://127.0.0.1:%d", freePort(t))
	srv := launchServer(t, map[string]string{
		"ENGRAM_FLAGS":           " {} ",
		"ENGRAM_FLAGS_PROVIDER":  "ofrep",
		"ENGRAM_FLAGS_OFREP_URL": refused,
	})
	srv.waitReady(t, 45*time.Second)
	if got := get(t, srv.baseURL()+"/readyz"); got != http.StatusOK {
		t.Fatalf("GET /readyz with ENGRAM_FLAGS={} under ofrep = %d, want 200:\n%s", got, srv.logText())
	}
}
