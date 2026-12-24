import { describe, expect, it } from 'vitest';
import { goalSkip } from '@/test/wireFixtures';
import { skipLine, skipSpan } from './skipWords';

describe('skipSpan', () => {
  it.each([
    { from: '2026-12-21', to: '2026-12-27', words: 'Dec 21 to 27' },
    { from: '2026-12-28', to: '2027-01-03', words: 'Dec 28 to Jan 3' },
    { from: '2026-12-21', to: '2026-12-21', words: 'Dec 21' },
  ])('$from to $to reads $words', ({ from, to, words }) => {
    expect(skipSpan(from, to)).toBe(words);
  });
});

describe('skipLine', () => {
  it.each([
    { kind: 'skip' as const, words: 'Skipped Dec 21 to 27' },
    { kind: 'paused' as const, words: 'Paused Dec 21 to 27' },
  ])('a $kind reads $words', ({ kind, words }) => {
    expect(skipLine(goalSkip({ kind, fromOn: '2026-12-21', toOn: '2026-12-27' }))).toBe(words);
  });
});
