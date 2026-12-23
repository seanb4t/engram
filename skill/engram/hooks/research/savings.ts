// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// The savings estimate: the credit of a page, the entry of a day, the page sizes
// and the text of the command. Only `avoid` and `load` change an argument, the
// credit. This file imports nothing at run time, so the property tests in
// tools/plugin-mod can load it.

import type { ReadKind } from './notes'

/** A longer page counts with this number of characters. */
export const MAX_CREDIT = 50_000
const CHARS_PER_TOKEN = 4
const REPORT_DAYS = 30
const KEEP_DAYS = 31
const MAX_SIZES = 500

/** The numbers of one day. The characters become tokens only in the report. */
export type Day = {
  notePages: number
  fetchPages: number
  unknownPages: number
  avoided: number
  added: number
}

export type Delta = Partial<Day>

/** What one agent did with one page, for the estimate. */
export type PageCredit = {
  isLoaded: boolean
  credit?: { day: string; via: 'notePages' | 'fetchPages'; chars: number; isUnknown: boolean }
}

export const newCredit = (): PageCredit => ({ isLoaded: false })

/**
 * Counts a page that a note or a fetch answer replaced. It counts a page one
 * time, and never a page that the agent loaded.
 */
export function avoid(p: PageCredit, day: string, via: 'notePages' | 'fetchPages', size: number | undefined): Delta {
  if (p.isLoaded || p.credit) return {}
  const isUnknown = !size || size < 0
  p.credit = { day, via, chars: isUnknown ? 0 : Math.min(size, MAX_CREDIT), isUnknown }
  return deltaOf(p.credit, 1)
}

/** Marks the page as loaded, and returns what to take back from which day. */
export function load(p: PageCredit): { day: string; delta: Delta } | undefined {
  p.isLoaded = true
  const { credit } = p
  if (!credit) return undefined
  p.credit = undefined
  return { day: credit.day, delta: deltaOf(credit, -1) }
}

function deltaOf(c: NonNullable<PageCredit['credit']>, sign: 1 | -1): Delta {
  return { [c.via]: sign, unknownPages: c.isUnknown ? sign : 0, avoided: sign * c.chars }
}

const FIELDS = ['notePages', 'fetchPages', 'unknownPages', 'avoided', 'added'] as const

/** The stored entry as a day: a field that is no number counts as zero. */
export function toDay(value: unknown): Day {
  const v = (value ?? {}) as Record<string, unknown>
  const day = {} as Day
  for (const f of FIELDS) day[f] = typeof v[f] === 'number' && Number.isFinite(v[f]) ? v[f] : 0
  return day
}

export function add(value: unknown, delta: Delta): Day {
  const day = toDay(value)
  for (const f of FIELDS) day[f] += delta[f] ?? 0
  return day
}

const DAY_KEY = 'day:'

/** The store key of the local day that is `back` days before `now`. */
export function dayKey(now: number, back = 0): string {
  const d = new Date(now)
  d.setDate(d.getDate() - back)
  const pad = (n: number): string => String(n).padStart(2, '0')
  return `${DAY_KEY}${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

export const expiredKeys = (keys: readonly string[], now: number): string[] =>
  keys.filter(k => k.startsWith(DAY_KEY) && k < dayKey(now, KEEP_DAYS))

export const reportKeys = (keys: readonly string[], now: number): string[] =>
  keys.filter(k => k.startsWith(DAY_KEY) && k >= dayKey(now, REPORT_DAYS - 1) && k <= dayKey(now))

export const SIZES_KEY = 'sizes'

/** The last size of one page for each kind of read. The list holds the newest page last. */
export type Size = { url: string } & Partial<Record<ReadKind, number>>

const toSizes = (value: unknown): Size[] => (Array.isArray(value) ? value : [])

export function withSize(value: unknown, url: string, kind: ReadKind, chars: number): Size[] {
  const sizes = toSizes(value)
  const old = sizes.find(s => s.url === url)
  return [...sizes.filter(s => s !== old), { ...old, url, [kind]: chars }].slice(-MAX_SIZES)
}

export const sizeOf = (value: unknown, url: string, kind: ReadKind): number | undefined =>
  toSizes(value).find(s => s.url === url)?.[kind]

function tokens(chars: number): string {
  const n = Math.round(chars / CHARS_PER_TOKEN)
  return `${n < 0 ? '-' : ''}${String(Math.abs(n)).replace(/\B(?=(\d{3})+$)/g, ',')}`
}

/** The line on the events that the store refused, if there are any. */
export const lostEvents = (lost: number): string[] =>
  lost > 0 ? [`Not counted in this session: ${lost} events that the plugin could not store.`] : []

/** The text of the command, for the entries of the days in the report and the events that no entry holds. */
export function report(entries: readonly unknown[], lost: number): string {
  const sum = toDay(undefined)
  for (const e of entries) {
    const day = toDay(e)
    for (const f of FIELDS) sum[f] += day[f]
  }
  const missing = lostEvents(lost)
  if (FIELDS.every(f => sum[f] === 0)) {
    return ['engram research savings: there is nothing to report yet on this computer.', ...missing].join('\n')
  }
  const unknown =
    sum.unknownPages > 0 ? [`Pages of unknown size: ${sum.unknownPages} (they count as zero tokens avoided)`] : []
  return [
    `engram research savings, last ${REPORT_DAYS} days, this computer`,
    `Pages not loaded: ${sum.notePages + sum.fetchPages} (${sum.fetchPages} answered by fetch_source, ${sum.notePages} by a stored note)`,
    ...unknown,
    `Tokens avoided:   about ${tokens(sum.avoided)}`,
    `Tokens added:     about ${tokens(sum.added)} (notes, hints, reminders, answers of fetch_source after a hint, and the text of new notes)`,
    `Net:              about ${tokens(sum.avoided - sum.added)}`,
    ...missing,
    `This is an estimate at ${CHARS_PER_TOKEN} characters for each token. It is not your bill.`,
  ].join('\n')
}
