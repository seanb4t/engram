// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package egress

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/doyensec/safeurl"

	"github.com/seanb4t/engram/internal/httpdrain"
)

// MaxRedirects is the number of redirect hops a request follows.
const MaxRedirects = 3

// drainBytes and drainTime bound the drain of a body the client does not keep.
const (
	// maxHeaderBytes bounds the response headers of a page host.
	maxHeaderBytes = 64 << 10
	drainBytes     = 64 << 10
	drainTime      = 2 * time.Second
)

// Class is one failure class of an outbound request. The set is closed.
type Class string

// The failure classes.
const (
	ClassBlockedAddress  Class = "blocked_address"
	ClassRedirectBlocked Class = "redirect_blocked"
	ClassTooLarge        Class = "too_large"
	ClassTimeout         Class = "timeout"
	ClassHTTPError       Class = "http_error"
	ClassNetwork         Class = "network"
)

// Failure is a request that did not end with a whole 2xx answer. Status is
// set for an http_error, a too_large and a redirect_blocked failure, and is 0
// otherwise. FinalURL is the URL that gave the answer of an http_error or a
// too_large failure.
type Failure struct {
	Class    Class
	Status   int
	FinalURL string
	cause    error
}

func (f *Failure) Error() string {
	if f.Status != 0 {
		return fmt.Sprintf("egress %s (status %d)", f.Class, f.Status)
	}
	return "egress " + string(f.Class)
}

func (f *Failure) Unwrap() error { return f.cause }

// Options is the test seam. No configuration key sets it.
type Options struct {
	// TestAllowedCIDRs replaces the special-purpose block with an allow list
	// of networks, so a test reaches a loopback server.
	TestAllowedCIDRs []net.IPNet
	// TestPorts replaces port 443 in the target check and at dial time.
	TestPorts []int
	// TestRootCAs trusts the certificate of a test server.
	TestRootCAs *x509.CertPool
}

// Client sends guarded GET requests.
type Client struct {
	wc        *safeurl.WrappedClient
	allow     Allowlist
	ports     []int
	maxBytes  int64
	userAgent string
}

// Response is a whole 2xx answer.
type Response struct {
	FinalURL     string
	Status       int
	ContentType  string
	ETag         string
	LastModified string
	Body         []byte
}

// redirectError is the refusal of a redirect hop.
type redirectError struct{ reason string }

func (e *redirectError) Error() string { return "redirect refused: " + e.reason }

// New builds a guarded client. userAgent names the feature that sends the
// request, for example engram-fetch.
func New(allow Allowlist, timeout time.Duration, maxBytes int64, userAgent string, opt Options) *Client {
	c := &Client{allow: allow, ports: opt.TestPorts, maxBytes: maxBytes, userAgent: userAgent}
	ports := opt.TestPorts
	if ports == nil {
		ports = []int{443}
	}
	cfg := &safeurl.Config{
		Timeout:                 timeout,
		AllowedSchemes:          []string{"https"},
		AllowedPorts:            ports,
		AllowedIPsCIDR:          opt.TestAllowedCIDRs,
		AllowSendingCredentials: false,
		IsIPv6Enabled:           true,
		CheckRedirect:           c.checkRedirect,
		// safeurl clones this transport and then sets its own DialContext. A
		// transport with a custom dialer speaks HTTP/2 only when it is forced
		// to, and without it a host that agrees h2 in TLS gets HTTP/1.1.
		Transport: &http.Transport{MaxResponseHeaderBytes: maxHeaderBytes, ForceAttemptHTTP2: true},
		// A nil RootCAs is the system roots, so a test and a real request
		// take the same TLS path.
		TlsConfig: &tls.Config{RootCAs: opt.TestRootCAs, MinVersion: tls.VersionTLS12},
	}
	c.wc = safeurl.Client(cfg)
	return c
}

func (c *Client) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > MaxRedirects {
		return &redirectError{reason: fmt.Sprintf("more than %d hops", MaxRedirects)}
	}
	t, err := Shape(req.URL.String(), c.ports)
	if err != nil {
		return &redirectError{reason: err.Error()}
	}
	if err := c.allow.Check(t); err != nil {
		return &redirectError{reason: err.Error()}
	}
	return nil
}

// GetOption changes one request of Get.
type GetOption func(*getRequest)

type getRequest struct {
	etag, lastModified string
}

// WithValidators makes the request conditional: a non-empty etag sets
// If-None-Match and a non-empty lastModified sets If-Modified-Since. A 304
// answer then ends as an http_error failure with status 304.
func WithValidators(etag, lastModified string) GetOption {
	return func(r *getRequest) { r.etag, r.lastModified = etag, lastModified }
}

// Get requests t, which passed Shape and the allowlist. A failure is a
// *Failure that names one class, or the *TargetError of the allowlist when t
// is off it. Callers check the allowlist first, so that error is a guard.
func (c *Client) Get(ctx context.Context, t Target, opts ...GetOption) (Response, error) {
	if err := c.allow.Check(t); err != nil {
		return Response{}, err
	}
	var gr getRequest
	for _, o := range opts {
		o(&gr)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)
	if err != nil {
		return Response{}, &Failure{Class: ClassNetwork, cause: err}
	}
	req.Header.Set("User-Agent", c.userAgent)
	if gr.etag != "" {
		req.Header.Set("If-None-Match", gr.etag)
	}
	if gr.lastModified != "" {
		req.Header.Set("If-Modified-Since", gr.lastModified)
	}
	resp, err := c.wc.Do(req)
	if err != nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		return Response{}, classify(err, status)
	}
	// Drain does not close the body, so every path closes it here.
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		httpdrain.Drain(resp.Body, drainBytes, drainTime)
		return Response{}, &Failure{Class: ClassHTTPError, Status: resp.StatusCode, FinalURL: resp.Request.URL.String()}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBytes+1))
	if err != nil {
		return Response{}, classify(err, resp.StatusCode)
	}
	if int64(len(body)) > c.maxBytes {
		return Response{}, &Failure{Class: ClassTooLarge, Status: resp.StatusCode, FinalURL: resp.Request.URL.String()}
	}
	httpdrain.Drain(resp.Body, drainBytes, drainTime)
	return Response{
		FinalURL:     resp.Request.URL.String(),
		Status:       resp.StatusCode,
		ContentType:  resp.Header.Get("Content-Type"),
		ETag:         validator(resp.Header.Get("ETag")),
		LastModified: validator(resp.Header.Get("Last-Modified")),
		Body:         body,
	}, nil
}

// maxValidatorBytes bounds an ETag or a Last-Modified value that reaches the
// caller. The page host writes these headers, and they skip the reducer.
const maxValidatorBytes = 256

// validator returns v when it is short printable ASCII, and "" otherwise.
func validator(v string) string {
	if len(v) > maxValidatorBytes {
		return ""
	}
	for i := 0; i < len(v); i++ {
		if v[i] < 0x20 || v[i] > 0x7e {
			return ""
		}
	}
	return v
}

// classify maps a transport error to one failure class.
func classify(err error, status int) error {
	if _, ok := errors.AsType[*redirectError](err); ok {
		return &Failure{Class: ClassRedirectBlocked, Status: status, cause: err}
	}
	if blockedAddress(err) {
		return &Failure{Class: ClassBlockedAddress, cause: err}
	}
	if ne, ok := errors.AsType[net.Error](err); (ok && ne.Timeout()) || errors.Is(err, context.DeadlineExceeded) {
		return &Failure{Class: ClassTimeout, cause: err}
	}
	return &Failure{Class: ClassNetwork, cause: err}
}

func blockedAddress(err error) bool {
	if _, ok := errors.AsType[*safeurl.AllowedIPError](err); ok {
		return true
	}
	if _, ok := errors.AsType[*safeurl.AllowedPortError](err); ok {
		return true
	}
	if _, ok := errors.AsType[*safeurl.IPv6BlockedError](err); ok {
		return true
	}
	_, ok := errors.AsType[*safeurl.InvalidHostError](err)
	return ok
}
