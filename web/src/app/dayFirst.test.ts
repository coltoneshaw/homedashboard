import { describe, expect, it } from 'vitest';

// Everything a screen is built from, tests and the one place that writes dates (lib/dates.ts) left out.
const sources = import.meta.glob<string>(
  ['../{modules,shared,app}/**/*.{ts,tsx}', '!../**/*.test.{ts,tsx}', '!../**/*.stories.{ts,tsx}'],
  { query: '?raw', import: 'default', eager: true },
);

const MONTHS =
  'January|February|March|April|May|June|July|August|September|October|November|December|Jan|Feb|Mar|Apr|Jun|Jul|Aug|Sep|Sept|Oct|Nov|Dec';
// "1 January", or a day number then something called a month: `${day} ${monthName}`.
// It does not catch a month held in a variable that is not named like a month.
const DAY_FIRST = new RegExp(
  String.raw`(?:['"\x60>]|\s|\})\d{1,2}(?:st|nd|rd|th)?\s+(?:(?:${MONTHS})\b|\$\{[^}]*[mM]onth[^}]*\})`,
);
const DAY_FIRST_VARIABLES = /\$\{[^}]*\}\s+\$\{[^}]*[mM]onth[^}]*\}/;
const LOCALE_DATES = /\.toLocale(?:Date|Time)String\(|Intl\.DateTimeFormat/;

describe('dates', () => {
  it('has screens write a day month first, through lib/dates', () => {
    expect(Object.keys(sources).length).toBeGreaterThan(0);
    const found = Object.entries(sources)
      .filter(([, source]) => DAY_FIRST.test(source) || DAY_FIRST_VARIABLES.test(source))
      .map(([path]) => path);
    expect(found, 'write a day as "January 1" with lib/dates, never day first').toEqual([]);
  });

  it('has no date written by the browser outside lib/dates', () => {
    const found = Object.entries(sources)
      .filter(([, source]) => LOCALE_DATES.test(source))
      .map(([path]) => path);
    expect(found, 'format a day or time with lib/dates').toEqual([]);
  });

  it('refuses what it is meant to', () => {
    for (const bad of ["'Starts on 1 January'", '`on ${n} ${monthName(day)}`', '`15 ${month}`']) {
      expect(DAY_FIRST.test(bad) || DAY_FIRST_VARIABLES.test(bad), bad).toBe(true);
    }
    for (const good of [
      "'Starts on January 1'",
      "'Dec 14'",
      "'3 of 5 times'",
      "'Mar 3 of 5'",
      "'May 5 people'",
      "'Jan 2 more to go'",
    ]) {
      expect(DAY_FIRST.test(good) || DAY_FIRST_VARIABLES.test(good), good).toBe(false);
    }
  });
});
