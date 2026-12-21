import { describe, it, expect } from 'vitest';
import * as fc from 'fast-check';
import { create } from '@bufbuild/protobuf';
import { timestampFromDate } from '@bufbuild/protobuf/wkt';
import { MemorySchema } from '#lib/gen/engram_pb.js';
import { memoryStateWords, isPastState, STATE_WORD_ORDER, type RecordStateWord } from './memorystate';

const now = new Date('2030-06-15T12:00:00Z');
const past = new Date(now.getTime() - 24 * 60 * 60 * 1000);
const future = new Date(now.getTime() + 24 * 60 * 60 * 1000);

describe('memoryStateWords', () => {
  it('empty record yields []', () => {
    expect(memoryStateWords(create(MemorySchema, {}), now)).toEqual([]);
  });

  it('archived only', () => {
    const m = create(MemorySchema, { archivedAt: timestampFromDate(now) });
    expect(memoryStateWords(m, now)).toEqual(['archived']);
  });

  it('superseded only', () => {
    const m = create(MemorySchema, { supersededBy: 'successor-id' });
    expect(memoryStateWords(m, now)).toEqual(['superseded']);
  });

  it('expired only (not_after strictly in the past)', () => {
    const m = create(MemorySchema, { notAfter: timestampFromDate(past) });
    expect(memoryStateWords(m, now)).toEqual(['expired']);
  });

  it('scheduled only (not_before strictly in the future)', () => {
    const m = create(MemorySchema, { notBefore: timestampFromDate(future) });
    expect(memoryStateWords(m, now)).toEqual(['scheduled']);
  });

  it('archived + superseded + expired compound, canonical order', () => {
    const m = create(MemorySchema, {
      archivedAt: timestampFromDate(now),
      supersededBy: 'successor-id',
      notAfter: timestampFromDate(past)
    });
    expect(memoryStateWords(m, now)).toEqual(['archived', 'superseded', 'expired']);
  });

  it('order independence: same compound, fields set in reverse declaration order', () => {
    const m = create(MemorySchema, {
      notAfter: timestampFromDate(past),
      supersededBy: 'successor-id',
      archivedAt: timestampFromDate(now)
    });
    expect(memoryStateWords(m, now)).toEqual(['archived', 'superseded', 'expired']);
  });

  it('not_before === now yields NO word (inclusive Lte bound, already active)', () => {
    const m = create(MemorySchema, { notBefore: timestampFromDate(now) });
    expect(memoryStateWords(m, now)).toEqual([]);
  });

  it('not_after === now yields expired (exclusive Gt bound, already expired)', () => {
    const m = create(MemorySchema, { notAfter: timestampFromDate(now) });
    expect(memoryStateWords(m, now)).toEqual(['expired']);
  });

  it('expired and scheduled never co-occur: inverted window yields exactly [expired]', () => {
    // notAfter in the past AND notBefore in the future — RuleWindowOrdering
    // forbids WRITING this, but it is a write-time rule; the wire can still
    // carry an inverted window (e.g. a legacy record), so this fixture
    // bypasses that rule directly via create(MemorySchema, ...).
    const m = create(MemorySchema, { notAfter: timestampFromDate(past), notBefore: timestampFromDate(future) });
    expect(memoryStateWords(m, now)).toEqual(['expired']);
  });

  // STATE_WORD_ORDER is load-bearing, not decorative: memoryStateWords builds
  // its result by filtering it. Asserting the constant equals its own literal
  // would pin the constant while proving nothing about the derivation, so this
  // sweeps every combination of the four state-bearing wire fields and asserts
  // the output is always a SUBSEQUENCE of STATE_WORD_ORDER. It goes red if the
  // derivation ever reverts to assembling words in applicability order and that
  // order diverges from canonical.
  it('output is always a subsequence of STATE_WORD_ORDER, over all field combinations', () => {
    for (let bits = 0; bits < 16; bits++) {
      const m = create(MemorySchema, {
        ...(bits & 1 ? { archivedAt: timestampFromDate(past) } : {}),
        ...(bits & 2 ? { supersededBy: 'a-successor-id' } : {}),
        ...(bits & 4 ? { notAfter: timestampFromDate(past) } : {}),
        ...(bits & 8 ? { notBefore: timestampFromDate(future) } : {})
      });
      const words = memoryStateWords(m, now);
      const positions = words.map((w) => STATE_WORD_ORDER.indexOf(w));
      expect(positions).not.toContain(-1);
      expect(positions).toEqual([...positions].sort((a, b) => a - b));
      expect(new Set(words).size).toBe(words.length);
    }
  });
});

describe('memoryStateWords with stale', () => {
  // The canonical order is archived, superseded, expired, stale, scheduled,
  // with expired suppressing scheduled and stale independent of the rest.
  it('renders the five words in canonical order for any combination of the wire fields', () => {
    const offset = fc.option(fc.integer({ min: -3, max: 3 }), { nil: undefined });
    fc.assert(
      fc.property(fc.boolean(), fc.boolean(), fc.boolean(), offset, offset, (archived, superseded, stale, na, nb) => {
        const at = (h: number) => timestampFromDate(new Date(now.getTime() + h * 60 * 60 * 1000));
        const m = create(MemorySchema, {
          ...(archived ? { archivedAt: at(-1) } : {}),
          ...(superseded ? { supersededBy: 'a-successor-id' } : {}),
          ...(stale ? { staleAt: at(-1), staleReason: 'changed' } : {}),
          ...(na !== undefined ? { notAfter: at(na) } : {}),
          ...(nb !== undefined ? { notBefore: at(nb) } : {})
        });
        const expired = na !== undefined && na <= 0;
        const want: RecordStateWord[] = [];
        if (archived) want.push('archived');
        if (superseded) want.push('superseded');
        if (expired) want.push('expired');
        if (stale) want.push('stale');
        if (!expired && nb !== undefined && nb > 0) want.push('scheduled');
        expect(memoryStateWords(m, now)).toEqual(want);
      })
    );
  });
});

describe('isPastState', () => {
  it('true for each past word alone', () => {
    expect(isPastState(['archived'])).toBe(true);
    expect(isPastState(['superseded'])).toBe(true);
    expect(isPastState(['expired'])).toBe(true);
  });

  it('false for scheduled alone', () => {
    expect(isPastState(['scheduled'])).toBe(false);
  });

  it('false for stale alone, true for expired and stale', () => {
    expect(isPastState(['stale'])).toBe(false);
    expect(isPastState(['expired', 'stale'])).toBe(true);
  });

  it('false for []', () => {
    expect(isPastState([])).toBe(false);
  });

  it('true when a past word is combined with scheduled', () => {
    const words: RecordStateWord[] = ['archived', 'scheduled'];
    expect(isPastState(words)).toBe(true);
  });
});
