# outbound-guard Specification

## Purpose

Defines the rules for every server request to a URL that a caller supplies: the egress
allowlist, the canonical host, the address guard, the bounds on each response, and the closed set
of failure classes. The fetch tool and source revalidation share these rules.

## Requirements

### Requirement: Only an https URL on the egress allowlist is requested

A caller URL that the server requests SHALL parse and SHALL use `https` on port 443. The URL
SHALL carry no user information. Its canonical host SHALL be an entry of
`ENGRAM_EGRESS_ALLOWED_HOSTS`. IF a check fails, THEN the server SHALL send no request and SHALL
reject the call with `field=url`.

#### Scenario: An allowlisted https URL is requested

- **GIVEN** `ENGRAM_EGRESS_ALLOWED_HOSTS` is `pkg.go.dev`
- **WHEN** a caller asks for `https://pkg.go.dev/net/http`
- **THEN** the server sends one GET request to that URL

#### Scenario: A host that is not on the allowlist

- **GIVEN** `ENGRAM_EGRESS_ALLOWED_HOSTS` is `pkg.go.dev`
- **WHEN** a caller asks for `https://example.com/`
- **THEN** the call fails with `field=url hint=enum` and the server sends no request

#### Scenario: A plain http URL

- **WHEN** a caller asks for `http://pkg.go.dev/`
- **THEN** the call fails with `field=url hint=format` and the server sends no request

#### Scenario: A URL with user information

- **WHEN** a caller asks for `https://user:secret@pkg.go.dev/`
- **THEN** the call fails with `field=url hint=format`, the server sends no request, and neither
  the error text nor any log line holds `secret`

#### Scenario: A port other than 443

- **WHEN** a caller asks for `https://pkg.go.dev:8443/`
- **THEN** the call fails with `field=url hint=format` and the server sends no request

#### Scenario: A URL that does not parse

- **WHEN** a caller asks for `https://[::1`
- **THEN** the call fails with `field=url hint=format` and the server sends no request

### Requirement: The allowlist compares canonical hosts

The server SHALL compare the canonical form of the URL host with the allowlist entries. The
canonical form SHALL be lower case, SHALL have no trailing dot, and SHALL use the ASCII form of an
international name. The server SHALL drop the fragment of the URL before it sends the request.

#### Scenario: Case and a trailing dot

- **GIVEN** `ENGRAM_EGRESS_ALLOWED_HOSTS` is `pkg.go.dev`
- **WHEN** a caller asks for `https://PKG.go.dev./net/http#Client`
- **THEN** the server requests `https://pkg.go.dev/net/http`

#### Scenario: A subdomain is a different host

- **GIVEN** `ENGRAM_EGRESS_ALLOWED_HOSTS` is `go.dev`
- **WHEN** a caller asks for `https://pkg.go.dev/`
- **THEN** the call fails with `field=url hint=enum`

### Requirement: Bad allowlist entries stop the server start

IF an entry of `ENGRAM_EGRESS_ALLOWED_HOSTS` is not a canonical host name, THEN the server SHALL
refuse to start. A wildcard, an IP literal, a port and a scheme are not canonical host names. The
error SHALL name `ENGRAM_EGRESS_ALLOWED_HOSTS` and the entry.

#### Scenario: A wildcard entry

- **WHEN** the server starts with `ENGRAM_EGRESS_ALLOWED_HOSTS` equal to `*.go.dev`
- **THEN** the start fails and the error names `ENGRAM_EGRESS_ALLOWED_HOSTS` and `*.go.dev`

#### Scenario: An entry that is not canonical

- **WHEN** the server starts with `ENGRAM_EGRESS_ALLOWED_HOSTS` equal to `PKG.go.dev`
- **THEN** the start fails and the error names `ENGRAM_EGRESS_ALLOWED_HOSTS` and `PKG.go.dev`

#### Scenario: An IP literal entry

- **WHEN** the server starts with `ENGRAM_EGRESS_ALLOWED_HOSTS` equal to `10.0.0.1`
- **THEN** the start fails and the error names `ENGRAM_EGRESS_ALLOWED_HOSTS` and `10.0.0.1`

### Requirement: Each redirect hop passes the same checks

WHEN an answer redirects, the server SHALL apply the URL checks to the target before it follows
the hop. The server SHALL follow at most 3 hops. IF a hop fails a check or a fourth hop comes,
THEN the request SHALL end with the failure class `redirect_blocked`.

#### Scenario: A redirect to an allowlisted host

- **GIVEN** `ENGRAM_EGRESS_ALLOWED_HOSTS` is `go.dev,pkg.go.dev`
- **WHEN** `https://go.dev/x` redirects to `https://pkg.go.dev/x`
- **THEN** the server follows the redirect and reports the final URL `https://pkg.go.dev/x`

#### Scenario: A redirect to a host that is not on the allowlist

- **GIVEN** `ENGRAM_EGRESS_ALLOWED_HOSTS` is `go.dev`
- **WHEN** `https://go.dev/x` redirects to `https://example.com/`
- **THEN** the server sends no request to `example.com` and the outcome is `redirect_blocked`

#### Scenario: A redirect to plain http

- **WHEN** an allowlisted URL redirects to `http://` on the same host
- **THEN** the server does not follow it and the outcome is `redirect_blocked`

#### Scenario: Four redirect hops

- **WHEN** an allowlisted URL redirects 4 times among allowlisted hosts
- **THEN** the server sends 4 requests and the outcome is `redirect_blocked`

### Requirement: Special-purpose addresses are refused at dial time

IF a request host resolves to a special-purpose address, THEN the server SHALL not open the
connection. The request SHALL then end with the failure class `blocked_address`. Special-purpose
addresses include loopback, private, link-local, unspecified and multicast ranges. The check
SHALL run on the resolved address of each connection, so a changed DNS answer cannot bypass it.

#### Scenario: An allowlisted host resolves to loopback

- **GIVEN** an allowlisted host resolves to `127.0.0.1`
- **WHEN** a caller asks for a URL on that host
- **THEN** no connection opens and the outcome is `blocked_address`

#### Scenario: An allowlisted host resolves to the cloud metadata address

- **GIVEN** an allowlisted host resolves to `169.254.169.254`
- **WHEN** a caller asks for a URL on that host
- **THEN** no connection opens and the outcome is `blocked_address`

### Requirement: Each response is bounded in time and size

The server SHALL end a request that takes longer than `ENGRAM_EGRESS_TIMEOUT` with the failure
class `timeout`. IF a body is longer than `ENGRAM_EGRESS_MAX_BYTES`, THEN the server SHALL stop
the read one byte past the bound. The request SHALL then end with the failure class `too_large`.

#### Scenario: A slow answer

- **GIVEN** `ENGRAM_EGRESS_TIMEOUT` is `1s`
- **WHEN** the source sends no answer for 2 seconds
- **THEN** the outcome is `timeout`

#### Scenario: A body over the bound

- **GIVEN** `ENGRAM_EGRESS_MAX_BYTES` is `1024`
- **WHEN** the source sends a body of 1025 bytes
- **THEN** the outcome is `too_large` and the server keeps no part of the body

#### Scenario: A body at the bound

- **GIVEN** `ENGRAM_EGRESS_MAX_BYTES` is `1024`
- **WHEN** the source sends a body of exactly 1024 bytes
- **THEN** the request succeeds with the whole body

### Requirement: A request carries no credentials

The server SHALL send each request with a fixed `User-Agent` that names the feature. For the fetch
tool, it SHALL be `engram-fetch`. A request SHALL carry no cookie, no `Authorization` header and
no other credential.

#### Scenario: The headers of a request

- **WHEN** the fetch tool requests an allowlisted URL
- **THEN** the request has the `User-Agent` `engram-fetch`, no `Cookie` header and no
  `Authorization` header

### Requirement: A failed request names one failure class

IF a request does not end with a 2xx answer, THEN the server SHALL report exactly one failure
class. The closed set is `blocked_address`, `redirect_blocked`, `too_large`, `timeout`,
`http_error` and `network`. An answer with a status other than 2xx SHALL end with `http_error` and SHALL keep
its status.

#### Scenario: A 404 answer

- **WHEN** the source answers `404`
- **THEN** the outcome is `http_error` with status 404

#### Scenario: A refused connection

- **WHEN** the connection to an allowlisted host that resolves to a public address is refused
- **THEN** the outcome is `network`

### Requirement: The main text and its hash

WHEN a request succeeds, the server SHALL set the media class from `Content-Type`: `html` for
`text/html` and `application/xhtml+xml`, `pdf` for `application/pdf`, `text` for other `text/*`
types, and `other` for the rest. For `html`, the main text SHALL be the readable text of the page
with each run of white space folded to one space. For `text`, it SHALL be the body. The content
hash SHALL be the SHA-256 of the main text for `html` and of the body bytes for every other class.

#### Scenario: The hash ignores white space layout

- **WHEN** two `text/html` answers differ only in the length of white space runs inside the main
  text
- **THEN** the two answers have the same content hash

#### Scenario: A PDF answer

- **WHEN** the source answers with `Content-Type: application/pdf`
- **THEN** the media class is `pdf`, the hash covers the body bytes, and the main text is empty
