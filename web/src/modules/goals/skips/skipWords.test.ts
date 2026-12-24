import { describe, expect, it } from 'vitest';
import { goalSkip } from '@/test/wireFixtures';
import { skipLine, skipSpan, skipWords } from './skipWords';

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
    {
      name: 'over',
      kind: 'skip',
      from: '2026-12-21',
      to: '2026-12-27',
      today: '2026-12-30',
      words: 'Skipped Dec 21 to 27',
    },
    {
      name: 'a day that is over',
      kind: 'skip',
      from: '2026-12-21',
      to: '2026-12-21',
      today: '2026-12-22',
      words: 'Skipped Dec 21',
    },
    {
      name: 'a day that is today',
      kind: 'skip',
      from: '2026-12-23',
      to: '2026-12-23',
      today: '2026-12-23',
      words: 'Skipping today',
    },
    {
      name: 'a week that holds today',
      kind: 'skip',
      from: '2026-12-21',
      to: '2026-12-27',
      today: '2026-12-23',
      words: 'Skipping this week',
    },
    {
      name: 'the last day of its window',
      kind: 'skip',
      from: '2026-12-21',
      to: '2026-12-27',
      today: '2026-12-27',
      words: 'Skipping this week',
    },
    {
      name: 'a later window',
      kind: 'skip',
      from: '2026-12-28',
      to: '2027-01-03',
      today: '2026-12-23',
      words: 'Skipping Dec 28 to Jan 3',
    },
    {
      name: 'a paused gap',
      kind: 'paused',
      from: '2026-12-21',
      to: '2026-12-27',
      today: '2026-12-23',
      words: 'Paused Dec 21 to 27',
    },
  ] as const)('$name reads $words', ({ kind, from, to, today, words }) => {
    expect(skipLine(goalSkip({ kind, fromOn: from, toOn: to }), today, 'week')).toBe(words);
  });
});

describe('skipWords', () => {
  it.each([
    { noun: 'day', words: 'Skip today' },
    { noun: 'week', words: 'Skip this week' },
    { noun: 'month', words: 'Skip this month' },
  ])('a $noun reads $words', ({ noun, words }) => {
    expect(skipWords(noun)).toBe(words);
  });
});
