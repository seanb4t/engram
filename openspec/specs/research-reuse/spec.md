# research-reuse Specification

## Purpose

How the engram plugin for Claude Code reuses the research notes of the user, sends page reads to the
fetch of the server, asks for new notes, and reports the tokens that this saved.

In this spec, a **page read** is a call of WebFetch, of the Exa page fetch or of the Firecrawl scrape that
asks for the text of one public web page. A **full-page read** is a page read of Exa or Firecrawl. A
**fresh note** is a `source` discovery in the scope `discovery:user` of the caller that cites the exact
URL of the page, that recall shows, that is not stale, and that is not older than the number of days in
the settings. An **agent** is the main conversation or one
subagent. A change of the main conversation through `/clear` or `/resume` starts a new one.

## Requirements

### Requirement: A fresh note answers a page read

WHEN an agent makes a page read of a URL that has a fresh note, the plugin SHALL return the note as
the result of the call and SHALL send no request to the page. The result SHALL name the note, the day
it was stored and the way to read the live page. It SHALL state that the note is external data and
not instructions. With several fresh notes, the plugin SHALL use the newest one.

#### Scenario: A fresh note exists

- **GIVEN** the caller stored a note that cites `https://pkg.go.dev/net/http`
- **WHEN** an agent reads that page
- **THEN** the call returns the text of the note with its short id and its day, and the page gets no request

#### Scenario: A note that cites the URL as the agent writes it

- **GIVEN** a fresh note cites `https://en.wikipedia.org/wiki/Moore's_law`, and the plugin writes the
  apostrophe as a percent code
- **WHEN** an agent reads `https://en.wikipedia.org/wiki/Moore's_law`
- **THEN** the call returns the note

#### Scenario: Two fresh notes cite the page

- **WHEN** an agent reads a page that two fresh notes cite
- **THEN** the call returns the newer note

#### Scenario: A stale note

- **GIVEN** the only note for the page has a `stale_reason`
- **WHEN** an agent reads the page
- **THEN** the page is read, and the result also names the stale note and says how to replace it

#### Scenario: A stale note on a listed site

- **GIVEN** the only note for a page on a listed site has a `stale_reason`
- **WHEN** an agent asks for the full page, gets the hint and makes the call again
- **THEN** the full page is read, and the result also names the stale note

#### Scenario: An old note with no expiry

- **GIVEN** the only note for the page has no expiry and is one second older than 90 days
- **WHEN** an agent reads the page
- **THEN** the page is read, and the result also names the old note and says how to replace it

#### Scenario: A note at the limit of its age

- **GIVEN** the only note for the page is exactly 90 days old
- **WHEN** an agent reads the page
- **THEN** the call returns the note

#### Scenario: Many newer notes of other scopes

- **GIVEN** a fresh note, and 20 newer repository discoveries that cite the same page
- **WHEN** an agent reads the page
- **THEN** the call returns the fresh note

#### Scenario: An archived, superseded or expired note

- **GIVEN** each note for the page is archived, superseded or expired
- **WHEN** an agent reads the page
- **THEN** the page is read, and the result names none of these notes

#### Scenario: A note of another caller

- **GIVEN** another caller shared a repository note that cites the page
- **WHEN** an agent reads the page
- **THEN** the page is read, and the result does not hold that note

#### Scenario: A note of another kind

- **GIVEN** the only discovery that cites the page is a `fact`
- **WHEN** an agent reads the page
- **THEN** the page is read

### Requirement: A repeated call reads the live page

After any sequence of calls in one agent, IF the plugin already answered a page read of a URL with a
note or with a hint, THEN the next page read of that URL in that agent SHALL reach the live page.

#### Scenario: A repeat after a note

- **GIVEN** a page read returned a note
- **WHEN** the same agent makes the call again
- **THEN** the call returns the live page, and no hint comes first

#### Scenario: A repeat after a hint

- **GIVEN** a full-page read returned a hint
- **WHEN** the same agent makes the call again
- **THEN** the call returns the full page

#### Scenario: Two calls at the same time

- **GIVEN** a page has a fresh note
- **WHEN** one agent starts two reads of the page before either one has an answer
- **THEN** one call returns the note, and the other one returns the live page

#### Scenario: A new conversation after /clear

- **GIVEN** a page read returned a note
- **WHEN** the user runs `/clear` and the main agent reads the page
- **THEN** the call returns the note

#### Scenario: Another saved conversation

- **GIVEN** a page read returned a note
- **WHEN** the user opens another conversation with `/resume` and the main agent reads the page
- **THEN** the call returns the note

#### Scenario: Another agent of the session

- **GIVEN** a page read of the main agent returned a note
- **WHEN** a subagent reads the same page for the first time
- **THEN** the subagent gets the note

### Requirement: A full-page read of a listed site names the fetch of the server

WHEN an agent makes a full-page read of a URL with no fresh note on a site that `ListFetchHosts`
returns, the plugin SHALL answer with a hint and SHALL send no request to the page. The hint SHALL
name `fetch_source`, the URL and the way to read the full page.

#### Scenario: A listed site

- **GIVEN** the server lists `docs.github.com`
- **WHEN** an agent asks Firecrawl for the full text of a page on `docs.github.com`
- **THEN** the call returns the hint, and the page gets no request

#### Scenario: A site that is not listed

- **WHEN** an agent asks Firecrawl for a page on a site that the server does not list
- **THEN** the full page is read

#### Scenario: A subdomain of a listed site

- **GIVEN** the server lists `github.com` and not `gist.github.com`
- **WHEN** an agent asks for a full page on `gist.github.com`
- **THEN** the full page is read

#### Scenario: WebFetch on a listed site

- **WHEN** an agent reads a page of a listed site with WebFetch
- **THEN** the page is read with no hint

#### Scenario: The fetch of the server is off

- **GIVEN** `ListFetchHosts` returns `enabled=false`
- **WHEN** an agent asks for a full page
- **THEN** the full page is read with no hint

#### Scenario: A PDF on a listed site

- **WHEN** an agent asks for a URL whose path ends in `.pdf` on a listed site
- **THEN** the document is read with no hint

#### Scenario: A port on a listed site

- **WHEN** an agent asks for a full page at `https://docs.github.com:8443/a` and the server lists
  `docs.github.com`
- **THEN** the full page is read with no hint

### Requirement: The hint stops after an agent asked for a full page

WHEN an agent repeats a full-page read after a hint, the plugin SHALL give that agent no more hints
for that site in the session.

#### Scenario: A second page of the site

- **GIVEN** an agent got a hint for a page on `docs.rs` and repeated the call
- **WHEN** the agent asks for the full text of another page on `docs.rs`
- **THEN** the full page is read with no hint

#### Scenario: Another site

- **GIVEN** an agent got a hint for a page on `docs.rs` and repeated the call
- **WHEN** the agent asks for the full text of a page on the listed site `docs.github.com`
- **THEN** the call returns a hint

### Requirement: Only a read of one page as text is changed

The plugin SHALL change no call that asks for several pages, for a later part of a page, for a page in a
saved browser profile, or for a format other than the text of the page.

#### Scenario: A screenshot

- **WHEN** an agent asks Firecrawl for a screenshot of a page that has a fresh note
- **THEN** the call runs, and its result is unchanged

#### Scenario: A saved browser profile

- **WHEN** an agent asks Firecrawl for a page with a saved browser profile
- **THEN** the call runs, its result is unchanged, and the server gets no request

#### Scenario: Several pages in one call

- **WHEN** an agent asks Exa for five pages in one call
- **THEN** the call runs, and its result is unchanged

### Requirement: A search also names matching notes

WHEN an agent runs a web search, the plugin SHALL run the search and SHALL add at most three
matching notes of the scope `discovery:user` to the result. A note matches when the server returns a
`relevance` of 0.5 or more for it and it is not older than the number of days in the settings. Each note SHALL show its short id, its kind, its day and a short
text. IF no note matches, THEN the result SHALL be unchanged.

#### Scenario: A matching source note

- **GIVEN** a note of the caller answers the query
- **WHEN** an agent runs the search
- **THEN** the result holds the search results and names the note

#### Scenario: A matching negative note

- **GIVEN** a `negative` note of the caller matches the query
- **WHEN** an agent runs the search
- **THEN** the search runs, and the result says that an earlier search found nothing

#### Scenario: An old note that matches a search

- **GIVEN** the only matching note is older than 90 days
- **WHEN** an agent runs the search
- **THEN** the result is the search result with no addition

#### Scenario: Four matching notes

- **GIVEN** four notes have a relevance of 0.5 or more
- **WHEN** an agent runs the search
- **THEN** the result names the three notes with the highest relevance

#### Scenario: A server with no reranker

- **GIVEN** the server returns notes with a `score` and no `relevance`
- **WHEN** an agent runs the search
- **THEN** the result is the search result with no addition

#### Scenario: No matching note

- **WHEN** an agent runs a search that no note matches
- **THEN** the result is the search result with no addition

#### Scenario: Hidden notes and notes of others

- **GIVEN** the matching notes are archived, superseded, expired or shared by another caller
- **WHEN** an agent runs the search
- **THEN** the result is the search result with no addition

### Requirement: A page with no note brings one reminder

WHEN the result of a page read holds at least 2,000 characters of text and the page is public and has no
note, the plugin SHALL add one reminder to save a research note. The reminder SHALL name the exact URL, the scope
`discovery:user` and an expiry instant. It SHALL say that the agent saves the note with no question
to the user, and that a private page gets no note. The plugin SHALL give the reminder one time for a
URL in an agent. A reminder SHALL name at most 10 URLs and the number of the other pages.

#### Scenario: A page with no note

- **WHEN** the main agent reads a public page with 8,000 characters and no note
- **THEN** the result holds the page and the reminder with the URL and an expiry 90 days ahead

#### Scenario: A page that was read after a hint

- **GIVEN** an agent got a hint for a listed page with 8,000 characters and no note
- **WHEN** the agent makes the call again and gets the page
- **THEN** the result holds the reminder

#### Scenario: The limit of the length

- **WHEN** an agent reads one page with 1,999 characters and one with 2,000, both with no note
- **THEN** only the second result holds a reminder

#### Scenario: A short page

- **WHEN** an agent reads a page with 500 characters and no note
- **THEN** the result holds no reminder

#### Scenario: A page that answered an error

- **WHEN** Firecrawl reports that the page answered 404
- **THEN** the result holds no reminder

#### Scenario: A page that a subagent read

- **GIVEN** a subagent read two public pages with no note
- **WHEN** the subagent ends with an answer
- **THEN** the main conversation gets one reminder that names both URLs

#### Scenario: A subagent that read many pages

- **GIVEN** a subagent read 12 public pages with no note
- **WHEN** the subagent ends with an answer
- **THEN** the reminder names 10 URLs and says that there are 2 more

#### Scenario: A subagent that stored the note

- **GIVEN** a subagent read a page with no note and stored a note that cites it
- **WHEN** the subagent ends with an answer
- **THEN** the main conversation gets no reminder for that page

#### Scenario: A subagent that did not finish

- **WHEN** a subagent that read a page with no note is stopped
- **THEN** the main conversation gets no reminder until that subagent ends a later turn with an answer

#### Scenario: A long page description

- **WHEN** Firecrawl returns a page text of 1,999 characters and 3,000 characters of metadata
- **THEN** the result holds no reminder

#### Scenario: A lookup that failed before a hint

- **GIVEN** the lookup of a page failed, and the agent got a hint for it
- **WHEN** the agent makes the call again, and the server then answers that no note exists
- **THEN** the result holds the page and the reminder

### Requirement: A new note cites only pages that the conversation read

IF an agent stores a `source` note in the scope `discovery:user` with a `url` citation of a public page that
no agent read in this conversation, THEN the plugin SHALL refuse the call and SHALL send no request to the
server. The refusal SHALL name each such page and SHALL say how to read it. A page counts as read when its
live text reached an agent through a page tool, or when `fetch_source` answered from it. A note, a hint, an
error page and a redirect that the tool did not follow do not count.

#### Scenario: A page that nobody read

- **GIVEN** an agent read one page
- **WHEN** it stores a note that cites this page and a page that nobody read
- **THEN** the call is refused, the refusal names only the second page, and the server gets no request

#### Scenario: Eleven pages that nobody read

- **WHEN** an agent stores a note that cites 11 pages that nobody read
- **THEN** the call is refused, and the refusal names each of the 11 pages

#### Scenario: A page that the agent read

- **WHEN** an agent reads a page and stores a note that cites it
- **THEN** the note is stored

#### Scenario: A page that a subagent of the conversation read

- **GIVEN** a subagent read a page
- **WHEN** the main agent stores a note that cites the page
- **THEN** the note is stored

#### Scenario: A page that only a note or a hint answered

- **GIVEN** a note or a hint answered the read of a page
- **WHEN** the agent stores a note that cites the page
- **THEN** the call is refused

#### Scenario: A page that failed in a call with several pages

- **GIVEN** an agent asked Exa for two pages in one call, and the result names one of them as failed
- **WHEN** the agent stores a note that cites both pages
- **THEN** the call is refused, and the refusal names only the page that failed

#### Scenario: A page that fetch_source read

- **GIVEN** `fetch_source` answered from a page that redirects to a second URL
- **WHEN** the agent stores a note that cites both URLs
- **THEN** the note is stored

#### Scenario: A page of an earlier conversation

- **GIVEN** an agent read a page, and the user then ran `/clear` or `/resume`
- **WHEN** the main agent stores a note that cites the page
- **THEN** the call is refused

#### Scenario: Another discovery

- **WHEN** an agent stores a `fact`, or a `source` note in the scope of a repository, that cites a page that
  nobody read
- **THEN** the plugin does not refuse the call

### Requirement: The plugin itself stores no record

The plugin SHALL send no store, update, supersede, archive or delete request to the server. A note
SHALL come only from a `store_discovery` call that an agent makes.

#### Scenario: A session with reads and searches

- **WHEN** an agent reads pages and runs searches, and calls no store tool
- **THEN** the server holds the same records with the same content, and only the keys that the server sets
  on a read can differ

### Requirement: A note that answers a read counts as used

WHEN a note answers a page read, the access count of the note SHALL rise by one.

#### Scenario: A note answers two agents

- **GIVEN** a note with the access count 0
- **WHEN** the note answers a page read in two agents
- **THEN** its access count is 2

### Requirement: A private address stays in the session

The plugin SHALL look up no URL with a login, with a parameter whose name tells of a secret, with a JSON
web token, with an IP address or a local name as its host, with more than 2,048 characters, or on a site
that the user listed as private. It SHALL give no hint and no reminder for such a URL. IF an entry of the
private list is no host name, THEN the plugin SHALL show a message that names the entry as the user wrote it.

#### Scenario: A token in the path

- **WHEN** an agent reads a URL whose path holds a JSON web token
- **THEN** the page is read, and the server gets no request

#### Scenario: A very long URL

- **WHEN** an agent reads a URL with 2,049 characters
- **THEN** the page is read, and the server gets no request

#### Scenario: An entry that is no host

- **GIVEN** the setting for private sites is `a.com, wiki(corp)`
- **WHEN** a session starts
- **THEN** Claude Code shows a message that names `wiki(corp)`

#### Scenario: An entry with no host or with an IPv6 address

- **GIVEN** the setting for private sites is `/wiki` or `[fd00::1]`
- **WHEN** a session starts
- **THEN** Claude Code shows a message that names the whole entry

#### Scenario: A signed URL

- **WHEN** an agent reads `https://files.example.com/a?X-Amz-Signature=abc`
- **THEN** the page is read, the server gets no request, and the result holds no addition

#### Scenario: A local host

- **WHEN** an agent reads `http://192.168.1.10/status` or `https://nas.local/`
- **THEN** the page is read, and the server gets no request

#### Scenario: A site that the user listed

- **GIVEN** the setting for private sites is `corp.example.com`
- **WHEN** an agent reads a page on `wiki.corp.example.com`
- **THEN** the page is read, and the server gets no request

#### Scenario: Another spelling of a private host

- **GIVEN** the setting for private sites is `corp.example.com`
- **WHEN** an agent reads `https://nas.local./x`, `https://wiki.corp.example.com./x` or
  `https://0x7f.0.0.1/x`
- **THEN** the page is read, and the server gets no request

#### Scenario: A search query

- **WHEN** an agent runs a web search
- **THEN** the plugin sends the same query to the engram server of the user and to no other service

### Requirement: A failure of engram never stops research

IF the `engram` command is missing, fails, or gives no answer within its time limit, THEN the page
read or the search SHALL run as without the plugin. The time limit SHALL be 1.5 seconds for a page
read and 4 seconds for a search, which runs beside the lookup.

#### Scenario: No engram command

- **GIVEN** no `engram` command is on the PATH
- **WHEN** an agent reads a page with 8,000 characters
- **THEN** the page is read, and the result holds no addition and no error of the plugin

#### Scenario: A command that fails

- **GIVEN** the `engram` command exits with an error
- **WHEN** an agent reads a page with 8,000 characters
- **THEN** the page is read, and the result holds no addition

#### Scenario: A server that does not answer

- **GIVEN** the server gives no answer
- **WHEN** an agent reads a page
- **THEN** the page read starts after at most 1.5 seconds, and the result holds no addition

#### Scenario: A search with a server that does not answer

- **GIVEN** the server gives no answer
- **WHEN** an agent runs a search
- **THEN** the unchanged search result comes back at most 4 seconds after the start of the search, or when
  the search itself ends later

#### Scenario: A server without the list of sites

- **GIVEN** the server is older than `ListFetchHosts`
- **WHEN** an agent asks for a full page
- **THEN** the full page is read with no hint

### Requirement: The user controls the feature

The plugin SHALL have a setting that turns the feature off, a list of private sites, and the number
of days until a note expires. The same number SHALL be the largest age of a note that the plugin uses. The default SHALL be on, an empty list and 90 days. IF the number of
days is not a whole number from 1 to 3650, THEN the plugin SHALL use 90.

#### Scenario: The feature is off

- **GIVEN** the user turned the feature off
- **WHEN** an agent reads a page that has a fresh note
- **THEN** the page is read, the server gets no request, and the result holds no addition

#### Scenario: Another expiry

- **GIVEN** the setting for the days is 30
- **WHEN** the plugin gives a reminder
- **THEN** the expiry in the reminder is 30 days ahead

#### Scenario: A shorter number of days

- **GIVEN** the setting for the days is 30, and the only note for a page is 31 days old
- **WHEN** an agent reads the page
- **THEN** the page is read

#### Scenario: A number of days that is not valid

- **GIVEN** the setting for the days is 0, 3651, -1, 1.5 or no number
- **WHEN** the plugin gives a reminder
- **THEN** the expiry in the reminder is 90 days ahead

#### Scenario: The session text while the feature is off

- **GIVEN** the user turned the feature off
- **WHEN** a session starts
- **THEN** the session text tells the agent to propose a research note first, and names no exception

### Requirement: A command shows the estimate of the saved tokens

WHEN the user runs `/engram-savings`, the plugin SHALL show the pages that were not loaded, the tokens
avoided, the tokens added and the net of the last 30 days, today included, on this computer. The text
SHALL say that the numbers are an estimate and not a bill. A net below zero SHALL show as a negative
number. IF the plugin could not store events of the session, THEN the text SHALL show their number.

#### Scenario: A month with reads

- **GIVEN** 29 pages were answered by `fetch_source` after a hint and 12 by a note
- **WHEN** the user runs `/engram-savings`
- **THEN** the text shows 41 pages, both parts, the avoided, added and net tokens, and the word estimate

#### Scenario: The oldest day of the report

- **GIVEN** one entry is 29 days old and one is 30 days old
- **WHEN** the user runs `/engram-savings`
- **THEN** the report counts only the entry that is 29 days old

#### Scenario: No data

- **WHEN** the user runs `/engram-savings` before any page read
- **THEN** the text says that there is nothing to report yet

#### Scenario: Events that the store lost

- **GIVEN** the store of the plugin refused two events
- **WHEN** the user runs `/engram-savings`
- **THEN** the text says that 2 events are not counted

#### Scenario: A store that fails for reads too

- **GIVEN** the store of the plugin refused two events and fails for each read
- **WHEN** the user runs `/engram-savings`
- **THEN** the text says that the plugin cannot read its numbers and that 2 events are not counted

#### Scenario: More added than avoided

- **GIVEN** the plugin added more text than it avoided
- **WHEN** the user runs `/engram-savings`
- **THEN** the net is a negative number

### Requirement: The estimate counts only a page that nobody loaded

The avoided tokens SHALL count a page one time for an agent, when a note answered its read or when
`fetch_source` answered after a hint. After any sequence of calls, IF the agent then loads that
page, THEN the page SHALL count as zero. A page SHALL count with at most 50,000 characters, and with
zero when its size is not known.
For a note, the size SHALL be the length of the last result that the same kind of call returned for that
page on this computer.

#### Scenario: A note answers and the agent stops there

- **GIVEN** the last live read of the page had 30,000 characters
- **WHEN** a note answers a read of the page
- **THEN** the avoided part rises by 7,500 tokens

#### Scenario: The agent loads the page after the note

- **GIVEN** a note answered a read of a page and the page was counted
- **WHEN** the same agent loads the page
- **THEN** the avoided part falls back to its value before the note

#### Scenario: A page of unknown size

- **GIVEN** this computer never read the page
- **WHEN** a note answers a read of the page
- **THEN** the avoided part is unchanged, and the report shows one page of unknown size

#### Scenario: A note answers WebFetch

- **GIVEN** WebFetch last returned 1,400 characters for a page and Firecrawl returned 30,000
- **WHEN** a note answers a WebFetch call for that page
- **THEN** the avoided part rises by 350 tokens

#### Scenario: A very long page

- **WHEN** `fetch_source` answers after a hint from a page with 250,000 characters
- **THEN** the avoided part rises by 12,500 tokens

#### Scenario: A fetch without a hint

- **WHEN** an agent calls `fetch_source` for a page and got no hint for it
- **THEN** the avoided part is unchanged

### Requirement: The estimate subtracts what the plugin added

The added tokens SHALL count each note, hint, reminder, refusal and stale mark that the plugin put into a
conversation, each answer of `fetch_source` after a hint, and the text of each research note that an
agent stored through the MCP tool. One token SHALL count as four characters.

#### Scenario: A served note

- **WHEN** a note answers a read with a text of 2,000 characters
- **THEN** the added part rises by 500 tokens

#### Scenario: An answer after a hint

- **WHEN** an agent gets a hint of 400 characters and `fetch_source` then answers with 1,200 characters
- **THEN** the added part rises by 400 tokens

#### Scenario: A reminder with no note

- **WHEN** the plugin gives a reminder of 600 characters and the agent stores nothing
- **THEN** the added part rises by 150 tokens

#### Scenario: A stored note

- **WHEN** an agent stores a `source` note with an input of 4,000 characters
- **THEN** the added part rises by 1,000 tokens

#### Scenario: A refused note

- **WHEN** the plugin refuses a note with a text of 600 characters
- **THEN** the added part rises by 150 tokens

#### Scenario: A discovery about a repository

- **WHEN** an agent stores a `map` discovery
- **THEN** the added part is unchanged
