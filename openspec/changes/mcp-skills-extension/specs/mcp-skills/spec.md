# Spec Delta

## Purpose

This capability covers how the engram MCP server publishes the engram curation skills through the
Skills over MCP extension. A client without the engram plugin then gets the guidance for the tools
it calls.

## ADDED Requirements

### Requirement: The server declares the skills extension

When `ENGRAM_MCP_SKILLS` is `true`, the server SHALL declare the `io.modelcontextprotocol/skills`
extension in `capabilities.extensions`, with no optional settings. It SHALL do this in the
`initialize` result and in the `server/discover` result. It SHALL also declare the `resources` capability, which the
extension requires.

#### Scenario: Both generations declare the extension

- **WHEN** `ENGRAM_MCP_SKILLS` is `true`, a legacy client calls `initialize` and a 2026-07-28 client calls `server/discover`
- **THEN** both results carry `capabilities.extensions["io.modelcontextprotocol/skills"]` as an empty object and carry `capabilities.resources`

#### Scenario: No directory reads are offered

- **WHEN** a client reads the declared skills extension settings
- **THEN** `directoryRead` is absent

### Requirement: skills/list returns every embedded skill

`skills/list` SHALL return one entry for each skill embedded in the server binary, with no caller
input changing the set. Each entry's `uri` SHALL be `skill://<name>/SKILL.md`, where `<name>` is
the `name` in that skill's frontmatter. That `name` SHALL equal the skill's directory name. Each
entry SHALL carry the frontmatter `name` and a non-empty frontmatter `description`. It SHALL also carry one resource for each skill file, with its `uri`, its `sha256`
digest and its size in bytes.

#### Scenario: The catalog matches the embedded skills

- **WHEN** a client calls `skills/list` without a cursor
- **THEN** the result lists exactly the embedded skills, one entry each, and `curating-memory` is listed at `skill://curating-memory/SKILL.md`

#### Scenario: Every entry carries its frontmatter name and description

- **WHEN** a client calls `skills/list`
- **THEN** each entry's `name` equals its skill directory name, and each entry's `description` equals the non-empty frontmatter `description` of that skill

#### Scenario: A digest matches the served bytes

- **WHEN** a client takes the digest of `skill://curating-memory/SKILL.md` from its `skills/list` entry and reads that URI
- **THEN** the SHA-256 of the bytes it reads equals that digest

#### Scenario: Every caller sees the same catalog

- **WHEN** two callers with different owners each call `skills/list`
- **THEN** both get the same entries

### Requirement: skills/get returns one skill by URI

`skills/get` SHALL return the entry for a listed skill URI, identical to that skill's `skills/list`
entry. For a URI that names no embedded skill, it SHALL return no skill entry and SHALL NOT fail
the request.

#### Scenario: A listed skill

- **WHEN** a client calls `skills/get` with `skill://curating-memory/SKILL.md`
- **THEN** the result's skill equals the `curating-memory` entry of `skills/list`

#### Scenario: An unknown skill

- **WHEN** a client calls `skills/get` with `skill://no-such-skill/SKILL.md`
- **THEN** the result carries no skill entry, and the call does not return a JSON-RPC error

### Requirement: Skill files are readable as resources

`resources/read` SHALL return the exact embedded bytes of a skill file for its
`skill://<name>/<path>` URI, with `mimeType` `text/markdown` for a `.md` file. A URI that names no
embedded skill file SHALL get the resource-not-found error of the protocol generation in use.

#### Scenario: Read SKILL.md

- **WHEN** a client calls `resources/read` with `skill://curating-memory/SKILL.md`
- **THEN** the content equals the embedded `curating-memory/SKILL.md` byte for byte, with `mimeType` `text/markdown`

#### Scenario: Read an unknown file

- **WHEN** a client calls `resources/read` with `skill://curating-memory/missing.md`
- **THEN** the response is the resource-not-found error, and no other file is returned

### Requirement: The skills surface follows the bearer gate

Skill discovery and skill reads SHALL pass through the same bearer gate as the tools. An
unauthenticated request SHALL receive the 401 challenge, and an authenticated caller SHALL need no
other permission to read a skill.

#### Scenario: Unauthenticated skills/list

- **WHEN** OIDC is enabled and a client without a bearer token POSTs `skills/list`
- **THEN** the response is 401 with the `WWW-Authenticate` challenge

### Requirement: ENGRAM_MCP_SKILLS turns the skills surface off

`ENGRAM_MCP_SKILLS` SHALL accept a boolean and SHALL default to `true`. A value that does not parse
as a boolean SHALL stop startup with an error that names the key. When the value is `false`, the
server SHALL advertise neither the skills extension nor `resources`. The skills methods SHALL then
fail, and no skill file SHALL be readable.

#### Scenario: Skills off

- **WHEN** `ENGRAM_MCP_SKILLS` is `false` and a 2026-07-28 client calls `server/discover`
- **THEN** the result carries `capabilities.tools` only, as it does without this change

#### Scenario: Skills methods are unavailable when off

- **WHEN** `ENGRAM_MCP_SKILLS` is `false` and a client calls `skills/list`, `skills/get` and `resources/read` with `skill://curating-memory/SKILL.md`
- **THEN** `skills/list` and `skills/get` each get error code `-32601`, and `resources/read` gets error code `-32002` with no content

#### Scenario: Invalid value

- **WHEN** `ENGRAM_MCP_SKILLS` is `maybe`
- **THEN** `engram serve` exits with an error that names `ENGRAM_MCP_SKILLS`

### Requirement: The plugin ships no skills

The engram Claude Code plugin SHALL ship the hooks and the `/engram-setup` command. It SHALL NOT
ship a `skills/` directory. A Claude Code user who has the plugin then sees each engram skill once,
from the server.

#### Scenario: Plugin contents

- **WHEN** the plugin directory `skill/engram/` is packaged
- **THEN** it contains `hooks/` and `commands/` and contains no `skills/` directory
