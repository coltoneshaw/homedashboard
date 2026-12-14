import { describe, expect, it } from 'vitest';
import {
  formatClock,
  formatDateTime,
  formatLongDate,
  formatMonthDay,
  formatSleeps,
  localDate,
  weekdayName,
} from './format';

const CHICAGO = 'America/Chicago';

describe('formatClock', () => {
  it.each([
    ['2026-12-14T16:05:00Z', '10:05'],
    // Afternoon: 12-hour, and no am or pm.
    ['2026-12-14T21:30:00Z', '3:30'],
    ['2026-12-14T18:00:00Z', '12:00'],
    ['2026-12-14T06:07:00Z', '12:07'],
  ])('writes %s as %s in Chicago', (instant, shown) => {
    expect(formatClock(new Date(instant), CHICAGO)).toBe(shown);
  });

  it("uses the household's timezone", () => {
    expect(formatClock(new Date('2026-12-14T16:05:00Z'), 'Europe/London')).toBe('4:05');
  });
});

describe('formatDateTime', () => {
  it('writes the day and the time, with am or pm', () => {
    expect(formatDateTime(new Date('2026-12-14T16:05:00Z'), CHICAGO)).toBe('Dec 14, 10:05 am');
    expect(formatDateTime(new Date('2026-12-14T21:30:00Z'), CHICAGO)).toBe('Dec 14, 3:30 pm');
  });

  it('is the household day, not the UTC one', () => {
    expect(formatDateTime(new Date('2026-12-15T03:00:00Z'), CHICAGO)).toBe('Dec 14, 9:00 pm');
  });
});

describe('formatMonthDay', () => {
  it('writes a date without its year, the same day in every timezone', () => {
    expect(formatMonthDay('1988-03-09')).toBe('March 9');
    expect(formatMonthDay('2020-12-31')).toBe('December 31');
  });
});

describe('formatLongDate', () => {
  it('writes the weekday, the month and the day, with no year', () => {
    expect(formatLongDate(new Date('2026-12-14T16:05:00Z'), CHICAGO)).toBe('Monday, December 14');
  });

  it('is the household day, not the UTC one', () => {
    // 03:00 UTC on the 15th is still the evening of the 14th in Chicago.
    expect(formatLongDate(new Date('2026-12-15T03:00:00Z'), CHICAGO)).toBe('Monday, December 14');
  });
});

describe('localDate', () => {
  it('is the household date as YYYY-MM-DD', () => {
    expect(localDate(new Date('2026-12-15T03:00:00Z'), CHICAGO)).toBe('2026-12-14');
    expect(localDate(new Date('2027-01-05T18:00:00Z'), CHICAGO)).toBe('2027-01-05');
  });
});

describe('formatSleeps', () => {
  it.each([
    [0, '0 sleeps'],
    [1, '1 sleep'],
    [11, '11 sleeps'],
  ])('writes %s as %s', (count, shown) => {
    expect(formatSleeps(count)).toBe(shown);
  });
});

describe('weekdayName', () => {
  it('names ISO weekdays, Monday first', () => {
    expect(weekdayName(1)).toBe('Monday');
    expect(weekdayName(7)).toBe('Sunday');
  });

  it('shortens to three letters', () => {
    expect(weekdayName(3, 'short')).toBe('Wed');
  });
});
