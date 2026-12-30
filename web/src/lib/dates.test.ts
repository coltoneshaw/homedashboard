import { describe, expect, it } from 'vitest';
import {
  dayOr,
  nearDay,
  weekdayShort,
  addDays,
  clockIn,
  clockOfMinutes,
  clockText,
  MONTHS,
  WEEKDAYS,
  dayIn,
  fullDay,
  isoWeekOf,
  monthName,
  monthYear,
  instantOf,
  daySpan,
  longDay,
  minutesIn,
  shortDay,
  stampWords,
  weekdayName,
  weekdayOf,
  weekdayShortDay,
  weekOf,
  whenWords,
} from './dates';

describe('dates', () => {
  it('reads the day and the clock in the household zone, not the screen', () => {
    // Five past four in the morning in London is still the evening before in Chicago.
    const moment = new Date('2026-12-15T04:05:00Z');
    expect(dayIn(moment, 'America/Chicago')).toBe('2026-12-14');
    expect(dayIn(moment, 'Europe/London')).toBe('2026-12-15');
    expect(clockIn(moment, 'America/Chicago')).toEqual({ time: '10:05', period: 'pm' });
    expect(minutesIn(moment, 'America/Chicago')).toBe(22 * 60 + 5);
  });

  it('tells morning from evening on the clock', () => {
    const zone = 'America/Chicago';
    const at = (iso: string) => clockIn(new Date(iso), zone);
    expect(at('2026-12-15T01:30:00Z')).toEqual({ time: '7:30', period: 'pm' });
    expect(at('2026-12-14T13:30:00Z')).toEqual({ time: '7:30', period: 'am' });
    expect(at('2026-12-14T06:05:00Z')).toEqual({ time: '12:05', period: 'am' });
    expect(at('2026-12-14T18:00:00Z')).toEqual({ time: '12:00', period: 'pm' });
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
    expect(weekdayShortDay('2026-12-23')).toBe('Wed, Dec 23');
    expect(weekdayName('2026-12-18')).toBe('Friday');
    expect(daySpan('2026-12-14', '2026-12-20')).toBe('December 14 to 20');
    expect(daySpan('2026-12-28', '2027-01-03')).toBe('December 28 to January 3');
  });

  it.each([
    ['2026-12-14', 51],
    ['2026-12-20', 51],
    ['2026-12-21', 52],
    ['2027-01-01', 53],
    ['2026-01-01', 1],
    ['2024-12-30', 1],
  ])('numbers the week of %s as %s', (day, week) => {
    expect(isoWeekOf(day)).toBe(week);
  });

  it('names a month and a full day', () => {
    expect(monthName('2026-06-09')).toBe('June');
    expect(monthYear('2026-12-22')).toBe('December 2026');
    expect(fullDay('2026-01-05')).toBe('Jan 5, 2026');
  });
});

describe('a zone the browser does not know', () => {
  it.each([
    { case: 'an empty zone', zone: '' },
    { case: 'a zone that does not exist', zone: 'Mars/Olympus' },
  ])('writes in UTC and never throws, given $case', ({ zone }) => {
    const moment = new Date('2026-12-14T16:05:00Z');
    expect(dayIn(moment, zone)).toBe('2026-12-14');
    expect(minutesIn(moment, zone)).toBe(16 * 60 + 5);
    expect(clockIn(moment, zone).period).toBe('pm');
    expect(() => whenWords('2026-12-14T16:05:00Z', zone)).not.toThrow();
    expect(() => stampWords('2026-12-14T16:05:00Z', zone)).not.toThrow();
  });
});

describe('instantOf', () => {
  it.each([
    { day: '2026-12-29', time: '13:00', zone: 'America/Chicago', instant: '2026-12-29T19:00:00Z' },
    { day: '2026-07-04', time: '09:30', zone: 'America/Chicago', instant: '2026-07-04T14:30:00Z' },
    { day: '2026-12-31', time: '23:00', zone: 'America/Chicago', instant: '2027-01-01T05:00:00Z' },
    { day: '2026-12-29', time: '00:00', zone: 'Europe/London', instant: '2026-12-29T00:00:00Z' },
    { day: '2026-03-08', time: '12:00', zone: 'America/Chicago', instant: '2026-03-08T17:00:00Z' },
    // 2:30 does not happen that night (the clocks go 2:00 to 3:00): it falls an hour early, at 1:30.
    { day: '2026-03-08', time: '02:30', zone: 'America/Chicago', instant: '2026-03-08T07:30:00Z' },
    // 1:30 happens twice that night: the first, in daylight time.
    { day: '2026-11-01', time: '01:30', zone: 'America/Chicago', instant: '2026-11-01T06:30:00Z' },
  ])('$time on $day in $zone is $instant', ({ day, time, zone, instant }) => {
    expect(instantOf(day, time, zone)).toBe(instant);
  });

  it.each([
    [0, '12:00 AM'],
    [5, '12:05 AM'],
    [9 * 60, '9:00 AM'],
    [12 * 60, '12:00 PM'],
    [17 * 60 + 30, '5:30 PM'],
    [23 * 60 + 59, '11:59 PM'],
    [24 * 60, '12:00 AM'],
    [24 * 60 + 90, '1:30 AM'],
    [-30, '11:30 PM'],
    [-24 * 60, '12:00 AM'],
  ])('writes %d minutes after midnight as %s', (minutes, expected) => {
    expect(clockText(minutes)).toBe(expected);
    expect(clockOfMinutes(minutes).time).toBe(expected.slice(0, -3));
    expect(clockOfMinutes(minutes).period).toBe(expected.endsWith('AM') ? 'am' : 'pm');
  });

  it.each(WEEKDAYS.long.map((name, index) => [name, index] as const))(
    'lists %s where weekdayName finds it',
    (name, index) => {
      // 2026-12-14 is a Monday.
      expect(weekdayName(addDays('2026-12-14', index))).toBe(name);
      expect(WEEKDAYS.short[index]).toBe(name.slice(0, 3));
    },
  );

  it.each(MONTHS.long.map((name, index) => [name, index] as const))(
    'lists %s where monthName finds it',
    (name, index) => {
      const day = `2026-${String(index + 1).padStart(2, '0')}-10`;
      expect(monthName(day)).toBe(name);
      expect(MONTHS.short[index]).toBe(name.slice(0, 3));
    },
  );
});

describe('weekdayShort', () => {
  it.each([
    ['2026-12-14', 'Mon'],
    ['2026-12-17', 'Thu'],
    ['2026-12-20', 'Sun'],
  ])('%s is %s', (day, short) => {
    expect(weekdayShort(day)).toBe(short);
  });
});

describe('nearDay', () => {
  it.each([
    ['2026-12-25', 'Today'],
    ['2026-12-24', 'Yesterday'],
    ['2026-12-26', 'Tomorrow'],
    ['2026-12-27', undefined],
    ['2026-12-23', undefined],
    ['2027-01-01', undefined],
  ])('%s from 2026-12-25 is %s', (day, words) => {
    expect(nearDay(day, '2026-12-25')).toBe(words);
  });
});

describe('dayOr', () => {
  it.each([
    { words: '2027-01-02', shown: '2027-01-02' },
    { words: '2026-12-10', shown: '2026-12-10' },
    { words: '', shown: '2026-12-14' },
    { words: 'soon', shown: '2026-12-14' },
    { words: '2026-02-31', shown: '2026-12-14' },
    { words: '2026-13-45', shown: '2026-12-14' },
  ])('reads $words as $shown', ({ words, shown }) => {
    expect(dayOr(words, '2026-12-14')).toBe(shown);
  });
});
