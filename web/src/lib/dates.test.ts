import { describe, expect, it } from 'vitest';
import {
  addDays,
  clockIn,
  clockOf,
  dayIn,
  instantAt,
  daySpan,
  longDay,
  minutesIn,
  shortDay,
  weekdayName,
  weekdayOf,
  weekOf,
} from './dates';

describe('dates', () => {
  it('reads the day and the clock in the household zone, not the screen', () => {
    // Five past four in the morning in London is still the evening before in Chicago.
    const moment = new Date('2026-12-15T04:05:00Z');
    expect(dayIn(moment, 'America/Chicago')).toBe('2026-12-14');
    expect(dayIn(moment, 'Europe/London')).toBe('2026-12-15');
    expect(clockIn(moment, 'America/Chicago')).toBe('10:05');
    expect(minutesIn(moment, 'America/Chicago')).toBe(22 * 60 + 5);
  });

  it('moves by days across a month and a year', () => {
    expect(addDays('2026-12-30', 3)).toBe('2027-01-02');
    expect(addDays('2026-03-01', -1)).toBe('2026-02-28');
  });

  it('numbers the week from Monday, as the API does', () => {
    expect(weekdayOf('2026-12-14')).toBe(1);
    expect(weekdayOf('2026-12-20')).toBe(7);
    expect(weekOf('2026-12-17')).toEqual([
      '2026-12-14',
      '2026-12-15',
      '2026-12-16',
      '2026-12-17',
      '2026-12-18',
      '2026-12-19',
      '2026-12-20',
    ]);
  });

  it('writes a day the way the wall says it', () => {
    expect(longDay('2026-12-14')).toBe('Monday, December 14');
    expect(shortDay('2026-12-14')).toBe('Dec 14');
    expect(weekdayName('2026-12-18')).toBe('Friday');
    expect(daySpan('2026-12-14', '2026-12-20')).toBe('December 14 to 20');
    expect(daySpan('2026-12-28', '2027-01-03')).toBe('December 28 to January 3');
  });

  it('turns a day and a time on the household clock into an instant and back', () => {
    const zone = 'America/Chicago';
    // Winter is six hours behind UTC, summer five.
    expect(instantAt('2026-12-14', '17:00', zone)).toBe('2026-12-14T23:00:00.000Z');
    expect(instantAt('2026-07-04', '17:00', zone)).toBe('2026-07-04T22:00:00.000Z');
    // Either side of the change of clocks keeps the time on the wall.
    expect(instantAt('2026-03-08', '09:30', zone)).toBe('2026-03-08T14:30:00.000Z');
    expect(clockOf('2026-12-14T23:00:00.000Z', zone)).toBe('17:00');
    expect(clockOf('2026-12-14T06:05:00.000Z', zone)).toBe('00:05');
  });
});
