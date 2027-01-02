import { describe, expect, it } from 'vitest';
import { peopleDate, peopleNextDate } from '@/test/wireFixtures';
import {
  agoWords,
  allergyWords,
  comingWords,
  rhythmWords,
  ageWords,
  awayWords,
  comingOf,
  dateWords,
  dayWords,
  glanceWords,
  nextLine,
} from './peopleWords';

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

  it.each([
    [{ daysAway: 3, years: 77 }, 'Birthday in 3 days, turns 77'],
    [{ daysAway: 1 }, 'Birthday tomorrow'],
    [{ daysAway: 0 }, 'Today'],
    [{ daysAway: 0, years: 5 }, 'Today, turns 5'],
    [
      { kind: 'other', label: 'Moved in', daysAway: 65, years: 6 },
      'Moved in: 65 days away, 6 years',
    ],
    [{ kind: 'other', label: 'Moved in', daysAway: 0, years: 6 }, 'Moved in: today, 6 years'],
    [{ kind: 'other', label: 'Moved in', daysAway: 1 }, 'Moved in: tomorrow'],
    [{ kind: 'anniversary', daysAway: 9, years: 15 }, 'Anniversary in 9 days, 15 years'],
  ] as const)('writes the strong line for %j as %s', (over, words) => {
    expect(glanceWords(peopleNextDate(over))).toBe(words);
  });

  it('writes the small date', () => {
    expect(dateWords(peopleNextDate({ date: '2027-01-03' }))).toBe('Jan 3');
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

  it.each([
    [3, 'Turns 77', 'in 3 days, turns 77'],
    [0, undefined, 'today'],
  ])('writes the small coming line for %s days and %s', (days, age, words) => {
    expect(comingWords(days, age)).toBe(words);
  });

  it.each([
    ['2027-01-02', 'today'],
    ['2027-01-01', 'yesterday'],
    ['2026-12-30', '3 days ago'],
    ['2026-11-28', '5 weeks ago'],
  ])('says %s was %s', (day, words) => {
    expect(agoWords(day, '2027-01-02')).toBe(words);
  });

  it.each([
    [1, 'Every week.'],
    [4, 'Every 4 weeks.'],
  ])('writes a rhythm of %s weeks as %s', (weeks, words) => {
    expect(rhythmWords(weeks)).toBe(words);
  });

  it.each([
    ['nuts', 'No nuts'],
    ['No nuts', 'No nuts'],
    ['no shellfish', 'no shellfish'],
    ['Nutmeg', 'No Nutmeg'],
  ])('writes the allergy %s as %s', (allergy, words) => {
    expect(allergyWords(allergy)).toBe(words);
  });
});
