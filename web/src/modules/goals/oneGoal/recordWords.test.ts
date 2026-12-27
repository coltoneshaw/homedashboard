import { describe, expect, it } from 'vitest';
import type { GoalMark } from '@/lib/wire';
import { goalMark } from '@/test/wireFixtures';
import { hitWords, missedWords } from './recordWords';

const hit = (from: string): GoalMark => goalMark({ from, outcome: 'hit' });
const missed = (from: string, label = from): GoalMark =>
  goalMark({ from, label, outcome: 'missed' });
const skipped = (from: string): GoalMark => goalMark({ from, outcome: 'skipped' });

describe('record words', () => {
  it.each([
    { marks: [hit('2026-01-01')], noun: 'year', hit: 1, words: 'of 1 year hit' },
    {
      marks: [hit('2025-01-01'), missed('2026-01-01')],
      noun: 'year',
      hit: 1,
      words: 'of 2 years hit',
    },
    {
      marks: [hit('2026-11-23'), skipped('2026-11-30'), hit('2026-12-07')],
      noun: 'week',
      hit: 2,
      words: 'of 2 weeks hit',
    },
  ])('$words', ({ marks, noun, ...want }) => {
    expect(hitWords(marks, noun)).toEqual(want);
  });

  it.each([
    { marks: [hit('2026-12-07')], noun: 'week', words: 'No week missed' },
    {
      marks: [hit('2026-11-30'), skipped('2026-12-07')],
      noun: 'week',
      words: 'No week missed, 1 skipped',
    },
    {
      marks: [missed('2026-10-05'), missed('2026-11-09')],
      noun: 'week',
      words: 'Missed week 41 and week 46',
    },
    {
      marks: [missed('2026-10-01', 'Oct 1 to Oct 31'), missed('2026-11-01', 'Nov 1 to Nov 30')],
      noun: 'month',
      words: 'Missed October and November',
    },
    {
      marks: [
        missed('2026-12-01', 'Dec 1'),
        missed('2026-12-02', 'Dec 2'),
        missed('2026-12-03', 'Dec 3'),
      ],
      noun: 'day',
      words: 'Missed Dec 1, Dec 2 and Dec 3',
    },
  ])('$words', ({ marks, noun, words }) => {
    expect(missedWords(marks, noun)).toBe(words);
  });
});
