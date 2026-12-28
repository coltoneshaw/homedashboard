import { describe, expect, it } from 'vitest';
import { repeat } from '@/test/wireFixtures';
import {
  monthChoices,
  repeatPresets,
  repeatWords,
  toggleWeekday,
  withEnds,
  withMonthBy,
  withUnit,
} from './repeat';
import type { Repeat } from './repeat';

// 2027-01-04 is the first Monday of its month; 2026-12-28 the fourth and the last Monday.
const MONDAY = '2027-01-04';

describe('repeatWords', () => {
  it.each<[Repeat | null, boolean, string]>([
    [null, false, 'Does not repeat'],
    [repeat({ every: 'day', interval: 1 }), false, 'Every day'],
    [repeat({ every: 'day', interval: 3 }), false, 'Every 3 days'],
    [repeat({ every: 'week', interval: 1, weekdays: 31 }), false, 'Every weekday'],
    [
      repeat({ every: 'week', interval: 2, weekdays: 31 }),
      false,
      'Every 2 weeks on Mon, Tue, Wed, Thu, Fri',
    ],
    [repeat({ every: 'week', interval: 1, weekdays: 1 }), false, 'Every week on Monday'],
    [
      repeat({ every: 'week', interval: 2, weekdays: 9, count: 10 }),
      false,
      'Every 2 weeks on Mon, Thu, 10 times',
    ],
    [repeat({ every: 'week', interval: 1, weekdays: 64 }), false, 'Every week on Sunday'],
    [repeat({ every: 'week', interval: 1, weekdays: 127 }), false, 'Every week on every day'],
    [repeat({ every: 'week', interval: 1 }), true, 'Every week, any day'],
    [repeat({ every: 'week', interval: 1 }), false, 'Every week on Monday'],
    [repeat({ every: 'month', interval: 1, monthDay: 4 }), false, 'Every month on day 4'],
    [
      repeat({ every: 'month', interval: 1, nth: 1, weekday: 1 }),
      false,
      'Every month on the first Monday',
    ],
    [
      repeat({ every: 'month', interval: 2, nth: -1, weekday: 5 }),
      false,
      'Every 2 months on the last Friday',
    ],
    [repeat({ every: 'month', interval: 1 }), true, 'Every month, any day'],
    [repeat({ every: 'month', interval: 1 }), false, 'Every month on day 4'],
    [repeat({ every: 'year', interval: 1 }), false, 'Every year on Jan 4'],
    [
      repeat({ every: 'year', interval: 1, endsOn: '2030-01-04' }),
      false,
      'Every year on Jan 4, until Jan 4, 2030',
    ],
  ])('says %j as it is (any day %s): %s', (rule, isAnyDay, words) => {
    expect(repeatWords(rule, MONDAY, isAnyDay)).toBe(words);
  });
});

describe('repeatPresets', () => {
  it.each<[string, boolean, string[]]>([
    [
      '2026-12-28',
      true,
      [
        'Does not repeat',
        'Every day',
        'Every weekday',
        'Every week (any day)',
        'Every week on Monday',
        'Every month (any day)',
        'Every month on the fourth Monday',
        'Every year on Dec 28',
      ],
    ],
    [
      '2026-12-28',
      false,
      [
        'Does not repeat',
        'Every day',
        'Every weekday',
        'Every week on Monday',
        'Every month on the fourth Monday',
        'Every year on Dec 28',
      ],
    ],
    [
      '2027-01-29',
      false,
      [
        'Does not repeat',
        'Every day',
        'Every weekday',
        'Every week on Friday',
        'Every month on the last Friday',
        'Every year on Jan 29',
      ],
    ],
  ])('reads the short list from %s (any day %s)', (start, isAnyDay, labels) => {
    expect(repeatPresets(start, isAnyDay).map((preset) => preset.label)).toEqual(labels);
  });
});

describe('monthChoices', () => {
  it.each<[string, boolean, string[]]>([
    [MONDAY, false, ['Day 4', 'The first Monday']],
    ['2026-12-28', false, ['Day 28', 'The fourth Monday', 'The last Monday']],
    ['2026-12-28', true, ['Day 28', 'The fourth Monday', 'The last Monday', 'Any day']],
    ['2027-01-29', false, ['Day 29', 'The last Friday']],
  ])('offers from %s (any day %s): %j', (start, isAnyDay, labels) => {
    expect(monthChoices(start, isAnyDay).map((choice) => choice.label)).toEqual(labels);
  });
});

describe('changing a rule', () => {
  const week: Repeat = repeat({ every: 'week', interval: 2, weekdays: 9, count: 5 });
  it.each<[string, Repeat, Repeat]>([
    [
      'a week to days keeps the interval and the end',
      withUnit(week, 'day', MONDAY, false),
      repeat({ every: 'day', interval: 2, count: 5 }),
    ],
    [
      'days to a week on an event takes the start day',
      withUnit(repeat({ every: 'day', interval: 1 }), 'week', MONDAY, false),
      repeat({ every: 'week', interval: 1, weekdays: 1 }),
    ],
    [
      'days to a week on a chore is any day',
      withUnit(repeat({ every: 'day', interval: 1 }), 'week', MONDAY, true),
      repeat({ every: 'week', interval: 1 }),
    ],
    [
      'a week to a month falls on the date',
      withUnit(week, 'month', MONDAY, false),
      repeat({ every: 'month', interval: 2, count: 5, monthDay: 4 }),
    ],
    [
      'a month to the nth weekday',
      withMonthBy(repeat({ every: 'month', interval: 1, monthDay: 28 }), 'nth', '2026-12-28'),
      repeat({ every: 'month', interval: 1, nth: 4, weekday: 1 }),
    ],
    [
      'a month to the last weekday',
      withMonthBy(repeat({ every: 'month', interval: 1, monthDay: 28 }), 'last', '2026-12-28'),
      repeat({ every: 'month', interval: 1, nth: -1, weekday: 1 }),
    ],
    [
      'a month to any day',
      withMonthBy(repeat({ every: 'month', interval: 1, nth: 4, weekday: 1 }), 'any', '2026-12-28'),
      repeat({ every: 'month', interval: 1 }),
    ],
    ['a weekday picked', toggleWeekday(week, 3, false), { ...week, weekdays: 13 }],
    ['a weekday let go', toggleWeekday(week, 4, false), { ...week, weekdays: 1 }],
    [
      'the last weekday kept on an event',
      toggleWeekday(repeat({ every: 'week', interval: 1, weekdays: 1 }), 1, false),
      repeat({ every: 'week', interval: 1, weekdays: 1 }),
    ],
    [
      'the last weekday let go on a chore',
      toggleWeekday(repeat({ every: 'week', interval: 1, weekdays: 1 }), 1, true),
      repeat({ every: 'week', interval: 1 }),
    ],
    [
      'ends never',
      withEnds(week, 'never', undefined, 10),
      repeat({ every: 'week', interval: 2, weekdays: 9 }),
    ],
    [
      'ends on a day',
      withEnds(week, 'on', '2027-03-01', 10),
      repeat({ every: 'week', interval: 2, weekdays: 9, endsOn: '2027-03-01' }),
    ],
    [
      'ends on with no day yet',
      withEnds(week, 'on', undefined, 10),
      repeat({ every: 'week', interval: 2, weekdays: 9 }),
    ],
    [
      'ends after',
      withEnds(week, 'after', undefined, 12),
      repeat({ every: 'week', interval: 2, weekdays: 9, count: 12 }),
    ],
  ])('%s', (_name, got, want) => {
    expect(got).toEqual(want);
  });
});
