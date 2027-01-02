import { describe, expect, it } from 'vitest';
import { peopleDate, peopleNextDate } from '@/test/wireFixtures';
import { ageWords, awayWords, comingOf, dayWords, nextLine } from './peopleWords';

describe('peopleWords', () => {
  it.each([
    [0, 'Today'],
    [1, 'Tomorrow'],
    [162, 'In 162 days'],
  ])('says %i days away as %s', (away, words) => {
    expect(awayWords(away)).toBe(words);
  });

  it.each([
    ['birthday', 77, 'Turns 77'],
    ['anniversary', 15, '15 years'],
    ['anniversary', 1, '1 year'],
    ['birthday', undefined, undefined],
  ] as const)('says %s with %s years as %s', (kind, years, words) => {
    expect(ageWords(kind, years)).toBe(words);
  });

  it('writes the card line from the next date', () => {
    expect(nextLine(peopleNextDate({ date: '2027-01-03', daysAway: 1, years: 77 }))).toBe(
      'Birthday · Jan 3 · Turns 77',
    );
    expect(
      nextLine(
        peopleNextDate({ kind: 'other', label: 'Moved house', date: '2027-08-15', daysAway: 9 }),
      ),
    ).toBe('Moved house · Aug 15');
  });

  it('writes a long day with its year only when known', () => {
    expect(dayWords({ month: 1, day: 2, year: 1950 }, true)).toBe('January 2, 1950');
    expect(dayWords({ month: 1, day: 2 }, true)).toBe('January 2');
  });

  it.each([
    [{ month: 1, day: 2, year: 1950 }, '2027-01-02', 0, 77],
    [{ month: 1, day: 1, year: 2000 }, '2027-01-02', 364, 28],
    [{ month: 6, day: 12 }, '2027-01-02', 161, undefined],
    [{ month: 2, day: 29 }, '2027-02-01', 27, undefined],
  ])('finds %j from %s', (date, today, daysAway, years) => {
    const got = comingOf(peopleDate(date), today);
    expect(got.daysAway).toBe(daysAway);
    expect(got.years).toBe(years);
  });
});
