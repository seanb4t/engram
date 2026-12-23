// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// The research mod: a stored note answers a page read, a hint names the fetch
// of the server, a reminder asks for a new note, and a command shows the
// estimate of the tokens saved. The mod reads from engram and stores nothing
// there. If engram fails, each call runs as without the mod.

import type { EngineInterface, Register } from 'claude-code'

import {
  citedUrls,
  expiry,
  FETCH_SOURCE_TOOL,
  fetchAnswer,
  handle,
  hint,
  hostOf,
  isErrorPage,
  isPdf,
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
  privateHosts,
  publicUrl,
  type ReadKind,
  reminder,
  SEARCH_TOOL,
  searchNotes,
  servedNote,
  STORE_DISCOVERY_TOOL,
  staleMark,
} from './notes'
import {
  add,
  avoid,
  type Delta,
  dayKey,
  expiredKeys,
  load,
  newCredit,
  type PageCredit,
  report,
  reportKeys,
  SIZES_KEY,
  sizeOf,
  withSize,
} from './savings'

const COMMAND = 'engram-savings'
const PAGE_LOOKUP_MS = 1500
const SEARCH_LOOKUP_MS = 4000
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

/** Runs `engram`, and returns undefined after a failure or when the time is over. */
function engram($: EngineInterface, args: readonly string[], timeoutMs: number): Promise<string | undefined> {
  return new Promise(resolve => {
    const timer = $.clock.after(timeoutMs, () => resolve(undefined))
    $.process
      .run(['engram', ...args], { timeoutMs })
      .then(
        ({ exitCode, stdout }) => resolve(exitCode === 0 ? stdout : undefined),
        () => resolve(undefined),
      )
      .finally(() => timer.cancel())
  })
}

async function findNote($: EngineInterface, url: string): Promise<Lookup> {
  const args = ['search-discovery', `--url=${url}`, `--k=${MAX_NOTES}`, '--output=json']
  const notes = parseNotes((await engram($, args, PAGE_LOOKUP_MS)) ?? '')
  return notes && { cited: noteForPage(notes, url) }
}

// A good answer stays for the session. After a failure, the next read asks again.
let hosts: Set<string> | undefined

async function fetchHosts($: EngineInterface): Promise<Set<string> | undefined> {
  hosts ??= parseHosts((await engram($, ['fetch-hosts', '--output=json'], PAGE_LOOKUP_MS)) ?? '')
  return hosts
}

/** Changes a value that other sessions also write. It gives up after some lost races. */
async function change($: EngineInterface, key: string, next: (value: unknown) => unknown): Promise<void> {
  for (let i = 0; i < STORE_TRIES; i++) {
    const { value, version } = await $.store.get(key, { isVersioned: true })
    const { isSet } = await $.store.set(key, next(value), { ifVersion: version })
    if (isSet) return
  }
}

// One queue keeps the events of the estimate in their order, and no call waits
// for it. The estimate can lose an event: a call must not fail for it.
let queue: Promise<void> = Promise.resolve()

function enqueue(work: () => Promise<void>): void {
  queue = queue.then(work).catch(() => {})
}

async function count($: EngineInterface, key: string, delta: Delta): Promise<void> {
  if (!Object.values(delta).some(Boolean)) return
  await change($, key, value => add(value, delta))
  for (const old of expiredKeys(await $.store.keys(), await $.clock.now())) await $.store.delete(old)
}

function countAdded($: EngineInterface, chars: number): void {
  enqueue(async () => count($, dayKey(await $.clock.now()), { added: chars }))
}

function countNote($: EngineInterface, page: Page, url: string, kind: ReadKind): void {
  enqueue(async () => {
    const key = dayKey(await $.clock.now())
    await count($, key, avoid(page.credit, key, 'notePages', sizeOf(await $.store.get(SIZES_KEY), url, kind)))
  })
}

function countFetch($: EngineInterface, page: Page, pageChars: number | undefined): void {
  enqueue(async () => {
    const key = dayKey(await $.clock.now())
    await count($, key, avoid(page.credit, key, 'fetchPages', pageChars))
  })
}

function countLoaded($: EngineInterface, page: Page): void {
  enqueue(async () => {
    const undo = load(page.credit)
    if (undo) await count($, undo.day, undo.delta)
  })
}

function recordSize($: EngineInterface, url: string, kind: ReadKind, chars: number): void {
  enqueue(() => change($, SIZES_KEY, value => withSize(value, url, kind, chars)))
}

async function savingsReport($: EngineInterface): Promise<string> {
  await queue
  const keys = reportKeys(await $.store.keys(), await $.clock.now())
  return report(await Promise.all(keys.map(k => $.store.get(k))))
}

/** The answer in the shape that the called tool records. */
function asResult(tool: string, url: string, text: string): unknown {
  return tool === 'WebFetch'
    ? { bytes: text.length, code: 200, codeText: 'OK', result: text, durationMs: 0, url }
    : [{ type: 'text', text }]
}

export const register: Register = (on, options) => {
  on('session.start', async ($, e, next) => {
    const started = await next(e)
    await $.command.register({
      name: COMMAND,
      description: 'Show the estimate of the tokens that engram research notes and fetch_source saved',
    })
    return started
  })
  on('command.run', { command: COMMAND }, async $ => ({ text: await savingsReport($) }))

  if (options.researchNotes === false) return

  const hidden = privateHosts(options.privateSites)
  const days = noteDays(options.noteDays)
  const agents = new Map<string | undefined, Agent>()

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
    if (e.reason === 'clear') agents.delete(undefined)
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
        if (loaded !== undefined) countLoaded($, pageOf(agent, loaded))
      }
      return ran
    }

    const page = pageOf(agent, url)
    const host = hostOf(url)
    const answer = (text: string) => {
      countAdded($, text.length)
      return { result: asResult(tool, url, text) } as Awaited<ReturnType<typeof next>>
    }

    if (page.answered === 'hint' && read.kind === 'full') agent.hostsWithNoHint.add(host)
    let lookup = page.lookup
    if (!page.answered) {
      const canHint = read.kind === 'full' && !isPdf(url) && !agent.hostsWithNoHint.has(host)
      const [found, listed] = await Promise.all([findNote($, url), canHint ? fetchHosts($) : undefined])
      lookup = found
      // Another call for the page can have its answer by now. No wait comes
      // between this check and the mark, so one call gets the note or the hint.
      if (!page.answered && found?.cited?.isFresh) {
        page.answered = 'note'
        page.lookup = found
        const { note } = found.cited
        countNote($, page, url, read.kind)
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

    const ran = await next(e)
    if (ran.deny !== undefined || ran.isError) return ran
    const text = ran.text ?? ''
    countLoaded($, page)
    recordSize($, url, read.kind, text.length)

    let extra: string | undefined
    if (lookup?.cited && !lookup.cited.isFresh) {
      extra = staleMark(lookup.cited.note)
    } else if (lookup && !lookup.cited && !page.isReminded && isWorthANote(text) && !isErrorPage(ran.result, text)) {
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
    const notes = notesForQuery(parseNotes(stdout ?? '') ?? [])
    if (ran.deny !== undefined || ran.isError || notes.length === 0) return ran
    const text = searchNotes(notes)
    countAdded($, text.length)
    return { ...ran, context: [...(ran.context ?? []), text] }
  }).catch(($, e, next) => next(e))

  on('tool.call', { tool: FETCH_SOURCE_TOOL }, async ($, e, next) => {
    const ran = await next(e)
    const url = publicUrl((e as { url?: unknown }).url, hidden)
    const page = url === undefined ? undefined : agents.get(e.agentId)?.pages.get(url)
    if (ran.deny !== undefined || ran.isError || page?.answered !== 'hint') return ran
    const text = ran.text ?? ''
    countAdded($, text.length)
    const fetched = fetchAnswer(text)
    if (fetched) countFetch($, page, fetched.pageChars)
    return ran
  }).catch(($, e, next) => next(e))

  on('tool.call', { tool: STORE_DISCOVERY_TOOL }, async ($, e, next) => {
    const ran = await next(e)
    if (ran.deny !== undefined || ran.isError) return ran
    const { tool: _tool, tool_use_id: _id, consent: _consent, agentId, ...input } = e as Record<string, unknown>
    if (input.kind !== 'source' && input.kind !== 'negative') return ran
    countAdded($, JSON.stringify(input).length)
    const agent = agentOf(agentId as string | undefined)
    for (const raw of citedUrls(input)) {
      const url = publicUrl(raw, hidden)
      if (url === undefined) continue
      pageOf(agent, url).isReminded = true
      agent.waiting.delete(url)
    }
    return ran
  }).catch(($, e, next) => next(e))

  on('turn.complete', async ($, e, next) => {
    const done = await next(e)
    if (e.agentId === undefined) return done
    const agent = agents.get(e.agentId)
    const urls = [...(agent?.waiting ?? [])]
    agent?.waiting.clear()
    if (e.reason !== 'answer' || urls.length === 0) return done
    const text = reminder(urls, expiry(await $.clock.now(), days), true)
    await $.session.append({ message: { type: 'user', content: [{ type: 'text', text }] } })
    countAdded($, text.length)
    return done
  }).catch(($, e, next) => next(e))
}
