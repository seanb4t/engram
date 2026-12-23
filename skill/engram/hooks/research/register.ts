// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// The research mod: a stored note answers a page read, a hint names the fetch
// of the server, a search also names matching notes, a reminder asks for a new
// note, a new note can cite only pages that the conversation read, and a command
// shows the estimate of the tokens saved. The mod stores no record in engram: its
// one effect there is the access count of a note that it served. If engram fails,
// each read and search runs as without the mod, after a wait of at most 1.5
// seconds for a page and 4 seconds for a search.

import type { EngineInterface, Register } from 'claude-code'

import {
  canFetch,
  citedUrls,
  expiry,
  FETCH_SOURCE_TOOL,
  fetchAnswer,
  handle,
  hint,
  holdsPage,
  hostOf,
  isErrorPage,
  isWorthANote,
  loadedPages,
  NOTE_SCOPE,
  type Note,
  noteDays,
  noteForPage,
  notesForQuery,
  PAGE_TOOL,
  pageRead,
  parseHosts,
  parseNotes,
  privateSites,
  publicUrl,
  type ReadKind,
  refusal,
  reminder,
  SEARCH_TOOL,
  searchNotes,
  servedNote,
  spellings,
  STORE_DISCOVERY_TOOL,
  staleMark,
  unreadPages,
} from './notes'
import {
  add,
  avoid,
  dayKey,
  type Delta,
  expiredKeys,
  load,
  lostEvents,
  newCredit,
  type PageCredit,
  report,
  reportKeys,
  sizeOf,
  SIZES_KEY,
  withSize,
} from './savings'

const COMMAND = 'engram-savings'
const PAGE_LOOKUP_MS = 1500
const SEARCH_LOOKUP_MS = 4000
const COMMAND_LIMIT_MS = 15_000
const MAX_NOTES = 1000
const STORE_TRIES = 5

/** The answer of the note lookup: undefined after a failure, and no `cited` when no note exists. */
type Lookup = { cited?: { note: Note; isFresh: boolean } } | undefined

type Page = {
  answered?: 'note' | 'hint'
  lookup?: Lookup
  isReminded: boolean
  credit: PageCredit
}

type Agent = {
  pages: Map<string, Page>
  hostsWithNoHint: Set<string>
  // A subagent can lack the tool that stores a note, so its pages wait here
  // until it ends, and the main conversation gets the reminder.
  waiting: Set<string>
}

/**
 * Runs `engram`, and returns undefined after a failure or when the wait is over.
 * The command then runs on: it can be in the middle of a refresh of the login,
 * and a stop there loses the new refresh token.
 */
function engram($: EngineInterface, args: readonly string[], waitMs: number): Promise<string | undefined> {
  return new Promise(resolve => {
    const timer = $.clock.after(waitMs, () => resolve(undefined))
    $.process
      .run(['engram', ...args], { timeoutMs: COMMAND_LIMIT_MS })
      .then(
        ({ exitCode, stdout }) => resolve(exitCode === 0 ? stdout : undefined),
        () => resolve(undefined),
      )
      .finally(() => timer.cancel())
  })
}

async function findNote($: EngineInterface, urls: readonly string[], days: number): Promise<Lookup> {
  const found = await Promise.all(
    urls.map(async url => {
      const args = ['search-discovery', `--url=${url}`, `--k=${MAX_NOTES}`, '--output=json']
      return parseNotes((await engram($, args, PAGE_LOOKUP_MS)) ?? '')
    }),
  )
  const cited = noteForPage(found.flatMap(notes => notes ?? []), urls, await $.clock.now(), days)
  // With no note, a failed lookup means that the mod does not know whether one exists.
  return cited || !found.includes(undefined) ? { cited } : undefined
}

// A good answer stays for the session. After a failure, the next read asks again.
let hosts: Set<string> | undefined

async function fetchHosts($: EngineInterface): Promise<Set<string> | undefined> {
  if (hosts) return hosts
  const listed = parseHosts((await engram($, ['fetch-hosts', '--output=json'], PAGE_LOOKUP_MS)) ?? '')
  // A second call can have a good answer by now, so a failure here must not erase it.
  hosts ??= listed
  return hosts
}

/** Changes a value that other sessions also write. It returns false after a failure or too many lost races. */
async function change($: EngineInterface, key: string, next: (value: unknown) => unknown): Promise<boolean> {
  try {
    for (let i = 0; i < STORE_TRIES; i++) {
      const { value, version } = await $.store.get(key, { isVersioned: true })
      const { isSet } = await $.store.set(key, next(value), { ifVersion: version })
      if (isSet) return true
    }
  } catch {
    // The report shows the number of lost events.
  }
  return false
}

// One queue keeps the events of the estimate in their order, and no call waits
// for it. The estimate can lose an event: a call must not fail for it.
let queue: Promise<void> = Promise.resolve()
let lost = 0

/** Runs the work after the earlier events. The work returns whether the store holds its result. */
function enqueue(work: () => Promise<boolean>): void {
  queue = queue
    .then(work)
    .catch(() => false)
    .then(isKept => {
      if (!isKept) lost++
    })
}

async function count($: EngineInterface, key: string, delta: Delta): Promise<boolean> {
  if (!Object.values(delta).some(Boolean)) return true
  const isKept = await change($, key, value => add(value, delta))
  try {
    for (const old of expiredKeys(await $.store.keys(), await $.clock.now())) await $.store.delete(old)
  } catch {
    // The next event tries again, and the report leaves old days out.
  }
  return isKept
}

function countAdded($: EngineInterface, chars: number): void {
  enqueue(async () => count($, dayKey(await $.clock.now()), { added: chars }))
}

/** Counts a new credit, and drops it if the store does not hold it: a later read must not take it back. */
async function countCredit($: EngineInterface, page: Page, key: string, delta: Delta): Promise<boolean> {
  const isKept = await count($, key, delta)
  if (!isKept) page.credit.credit = undefined
  return isKept
}

function countNote($: EngineInterface, page: Page, url: string, kind: ReadKind): void {
  enqueue(async () => {
    const key = dayKey(await $.clock.now())
    const size = sizeOf(await $.store.get(SIZES_KEY), url, kind)
    return countCredit($, page, key, avoid(page.credit, key, 'notePages', size))
  })
}

function countFetch($: EngineInterface, page: Page, pageChars: number | undefined): void {
  enqueue(async () => {
    const key = dayKey(await $.clock.now())
    return countCredit($, page, key, avoid(page.credit, key, 'fetchPages', pageChars))
  })
}

function countLoaded($: EngineInterface, page: Page): void {
  enqueue(async () => {
    const { credit } = page.credit
    const undo = load(page.credit)
    const isKept = !undo || (await count($, undo.day, undo.delta))
    // The day still holds the credit, so the next read of the page tries again.
    if (!isKept) page.credit.credit = credit
    return isKept
  })
}

function recordSize($: EngineInterface, url: string, kind: ReadKind, chars: number): void {
  enqueue(() => change($, SIZES_KEY, value => withSize(value, url, kind, chars)))
}

async function savingsReport($: EngineInterface): Promise<string> {
  await queue
  try {
    const keys = reportKeys(await $.store.keys(), await $.clock.now())
    return report(await Promise.all(keys.map(k => $.store.get(k))), lost)
  } catch {
    const text = 'engram research savings: the plugin cannot read its numbers on this computer.'
    return [text, ...lostEvents(lost)].join('\n')
  }
}

/** The answer in the shape that the called tool records. */
function asResult(tool: string, url: string, text: string): unknown {
  return tool === 'WebFetch'
    ? { bytes: text.length, code: 200, codeText: 'OK', result: text, durationMs: 0, url }
    : [{ type: 'text', text }]
}

export const register: Register = (on, options) => {
  const { hosts: hidden, unusable } = privateSites(options.privateSites)

  on('session.start', async ($, e, next) => {
    const started = await next(e)
    await $.command.register({
      name: COMMAND,
      description: 'Show the estimate of the tokens that engram research notes and fetch_source saved',
    })
    if (unusable.length > 0) {
      $.ui.toast(`engram: these entries of privateSites are no host and protect nothing: ${unusable.join(' ')}`)
    }
    return started
  })
  on('command.run', { command: COMMAND }, async $ => ({ text: await savingsReport($) }))

  if (options.researchNotes === false) return

  const days = noteDays(options.noteDays)
  const agents = new Map<string | undefined, Agent>()
  // The pages whose live text reached the conversation, in the main agent or in
  // a subagent. A note can cite only these.
  const pagesRead = new Set<string>()

  function agentOf(id: string | undefined): Agent {
    const agent = agents.get(id) ?? { pages: new Map(), hostsWithNoHint: new Set(), waiting: new Set() }
    agents.set(id, agent)
    return agent
  }

  function pageOf(agent: Agent, url: string): Page {
    const page = agent.pages.get(url) ?? { isReminded: false, credit: newCredit() }
    agent.pages.set(url, page)
    return page
  }

  on('session.end', ($, e, next) => {
    // Both reasons put another conversation in place of this one.
    if (e.reason === 'clear' || e.reason === 'resume') {
      agents.delete(undefined)
      pagesRead.clear()
    }
    return next(e)
  })

  on('tool.call', { tool: PAGE_TOOL }, async ($, e, next) => {
    const tool = String(e.tool)
    const input = e as Readonly<Record<string, unknown>>
    const agent = agentOf(e.agentId)
    const read = pageRead(tool, input)
    const url = publicUrl(read?.url, hidden)

    if (!read || url === undefined) {
      const ran = await next(e)
      if (ran.deny !== undefined || ran.isError) return ran
      for (const raw of loadedPages(tool, input)) {
        const loaded = publicUrl(raw, hidden)
        if (loaded === undefined) continue
        if (holdsPage(raw, ran.result, ran.text ?? '')) pagesRead.add(loaded)
        countLoaded($, pageOf(agent, loaded))
      }
      return ran
    }

    const urls = spellings(read.url, url)
    const page = pageOf(agent, url)
    const host = hostOf(url)
    const answer = (text: string) => {
      countAdded($, text.length)
      return { result: asResult(tool, url, text) } as Awaited<ReturnType<typeof next>>
    }

    if (page.answered === 'hint' && read.kind === 'full') agent.hostsWithNoHint.add(host)
    let lookup = page.lookup
    if (!page.answered) {
      const canHint = read.kind === 'full' && canFetch(url) && !agent.hostsWithNoHint.has(host)
      const [found, listed] = await Promise.all([findNote($, urls, days), canHint ? fetchHosts($) : undefined])
      lookup = found
      // Another call for the page can have its answer by now. No wait comes
      // between this check and the mark, so one call gets the note or the hint.
      if (!page.answered && found?.cited?.isFresh) {
        page.answered = 'note'
        page.lookup = found
        const { note } = found.cited
        countNote($, page, url, read.kind)
        // A read by id raises the access count, so a note in use looks used.
        void engram($, ['get', note.id], PAGE_LOOKUP_MS)
        $.ui.toast(`engram: answered from note ${handle(note)}`)
        return answer(servedNote(url, note))
      }
      if (!page.answered && listed?.has(host) && !agent.hostsWithNoHint.has(host)) {
        page.answered = 'hint'
        page.lookup = found
        return answer(hint(url))
      }
    }

    // After a hint with a failed lookup, the mod does not know yet whether a note exists.
    const isUnknown = page.answered === 'hint' && !page.lookup
    const [ran, late] = await Promise.all([next(e), isUnknown ? findNote($, urls, days) : undefined])
    if (ran.deny !== undefined || ran.isError) return ran
    lookup ??= page.lookup ??= late
    const text = ran.text ?? ''
    const isPage = !isErrorPage(ran.result, text)
    countLoaded($, page)
    if (isPage) {
      pagesRead.add(url)
      recordSize($, url, read.kind, text.length)
    }

    let extra: string | undefined
    if (lookup?.cited && !lookup.cited.isFresh) {
      extra = staleMark(lookup.cited.note, days, expiry(await $.clock.now(), days))
    } else if (lookup && !lookup.cited && !page.isReminded && isPage && isWorthANote(text)) {
      page.isReminded = true
      if (e.agentId === undefined) extra = reminder([url], expiry(await $.clock.now(), days), false)
      else agent.waiting.add(url)
    }
    if (extra === undefined) return ran
    countAdded($, extra.length)
    return { ...ran, context: [...(ran.context ?? []), extra] }
  }).catch(($, e, next) => next(e))

  on('tool.call', { tool: SEARCH_TOOL }, async ($, e, next) => {
    const { query } = e as { query?: unknown }
    if (typeof query !== 'string' || !query.trim()) return next(e)

    const args = ['search-discovery', `--query=${query}`, `--scope=${NOTE_SCOPE}`, '--output=json']
    const [ran, stdout] = await Promise.all([next(e), engram($, args, SEARCH_LOOKUP_MS)])
    const notes = notesForQuery(parseNotes(stdout ?? '') ?? [], await $.clock.now(), days)
    if (ran.deny !== undefined || ran.isError || notes.length === 0) return ran
    const text = searchNotes(notes)
    countAdded($, text.length)
    return { ...ran, context: [...(ran.context ?? []), text] }
  }).catch(($, e, next) => next(e))

  on('tool.call', { tool: FETCH_SOURCE_TOOL }, async ($, e, next) => {
    const ran = await next(e)
    if (ran.deny !== undefined || ran.isError) return ran
    const text = ran.text ?? ''
    const fetched = fetchAnswer(text)
    const url = publicUrl((e as { url?: unknown }).url, hidden)
    if (fetched) {
      for (const read of [url, publicUrl(fetched.finalUrl, hidden)]) if (read !== undefined) pagesRead.add(read)
    }
    const page = url === undefined ? undefined : agents.get(e.agentId)?.pages.get(url)
    if (page?.answered !== 'hint') return ran
    countAdded($, text.length)
    if (fetched) countFetch($, page, fetched.pageChars)
    return ran
  }).catch(($, e, next) => next(e))

  on('tool.call', { tool: STORE_DISCOVERY_TOOL }, async ($, e, next) => {
    const unread = unreadPages(e as Readonly<Record<string, unknown>>, hidden, pagesRead)
    if (unread.length > 0) {
      const deny = refusal(unread)
      countAdded($, deny.length)
      return { deny }
    }
    const ran = await next(e)
    if (ran.deny !== undefined || ran.isError) return ran
    const { tool: _tool, tool_use_id: _id, consent: _consent, agentId, ...input } = e as Record<string, unknown>
    if (input.kind !== 'source' && input.kind !== 'negative') return ran
    countAdded($, JSON.stringify(input).length)
    const agent = agentOf(agentId as string | undefined)
    for (const raw of citedUrls(input)) {
      const url = publicUrl(raw, hidden)
      if (url === undefined) continue
      const page = pageOf(agent, url)
      page.isReminded = true
      // The new note replaces what the lookup found, also a stale note.
      page.lookup = {}
      agent.waiting.delete(url)
    }
    return ran
  }).catch(($, e, next) => next(e))

  on('turn.complete', async ($, e, next) => {
    const done = await next(e)
    if (e.agentId === undefined) return done
    const waiting = agents.get(e.agentId)?.waiting
    // After any other end, the agent can go on, so its pages wait.
    if (e.reason !== 'answer' || !waiting?.size) return done
    const urls = [...waiting]
    // The subagent read them, also when /clear came in between.
    for (const url of urls) pagesRead.add(url)
    const text = reminder(urls, expiry(await $.clock.now(), days), true)
    const row = await $.session.append({ message: { type: 'user', content: [{ type: 'text', text }] } })
    if (row.deny !== undefined) return done
    for (const url of urls) waiting.delete(url)
    countAdded($, text.length)
    return done
  }).catch(($, e, next) => next(e))
}
