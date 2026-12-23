import * as fc from 'fast-check'
import { expect, test } from 'vitest'

import { add, avoid, type Day, dayKey, load, newCredit, toDay } from '../../../skill/engram/hooks/research/savings'

const DAYS = ['day:2026-12-22', 'day:2026-12-23']

const event = fc.oneof(
  fc.record({
    kind: fc.constant('avoid' as const),
    day: fc.constantFrom(...DAYS),
    via: fc.constantFrom('notePages' as const, 'fetchPages' as const),
    size: fc.option(fc.integer({ min: -5, max: 300_000 }), { nil: undefined }),
  }),
  fc.record({ kind: fc.constant('load' as const) }),
)

test('dayKey pads the month and the day, so that the keys sort by date', () => {
  expect(dayKey(new Date(2026, 2, 5, 12).getTime())).toBe('day:2026-03-05')
  expect(dayKey(new Date(2026, 2, 5, 12).getTime(), 5)).toBe('day:2026-02-28')
})

test('a loaded page has no credit, and no page has more than 50,000 characters', async () => {
  await fc.assert(
    fc.property(fc.array(event, { maxLength: 12 }), events => {
      const page = newCredit()
      const days = new Map<string, Day>()
      const count = (day: string, delta: Partial<Day>) => days.set(day, add(days.get(day), delta))
      const total = (field: keyof Day) => DAYS.reduce((sum, d) => sum + toDay(days.get(d))[field], 0)

      let isLoaded = false
      for (const e of events) {
        if (e.kind === 'avoid') {
          count(e.day, avoid(page, e.day, e.via, e.size))
        } else {
          const undo = load(page)
          if (undo) count(undo.day, undo.delta)
          isLoaded = true
        }
        const pages = total('notePages') + total('fetchPages')
        expect(total('avoided')).toBeGreaterThanOrEqual(0)
        expect(total('avoided')).toBeLessThanOrEqual(isLoaded ? 0 : 50_000)
        expect(pages).toBeLessThanOrEqual(isLoaded ? 0 : 1)
        expect(total('unknownPages')).toBeLessThanOrEqual(pages)
        for (const day of days.values()) expect(Math.min(...Object.values(day))).toBeGreaterThanOrEqual(0)
      }
    }),
    { numRuns: 2000 },
  )
})
