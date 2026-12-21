/**
Days and times, the way the whole wall writes them.

A day is the string the API sends: "2026-12-14". It has no time and no zone,
so it never slips a day on a screen in another zone. Everything here takes
and returns that string; only `dayIn` and `clockIn` look at a moment, and
they are told the household's zone.
*/
export type Day = string;

const LOCALE = 'en-US';

function utc(day: Day): Date {
  return new Date(`${day}T00:00:00Z`);
}

function write(day: Day, options: Intl.DateTimeFormatOptions): string {
  return new Intl.DateTimeFormat(LOCALE, { ...options, timeZone: 'UTC' }).format(utc(day));
}

/**
The day it is at a moment, in a zone.
*/
export function dayIn(moment: Date, timeZone: string): Day {
  // en-CA writes a date as 2026-12-14.
  return new Intl.DateTimeFormat('en-CA', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(moment);
}

/**
The time on the clock at a moment, in a zone: "10:05".
*/
export function clockIn(moment: Date, timeZone: string): string {
  return new Intl.DateTimeFormat(LOCALE, {
    timeZone,
    hour: 'numeric',
    minute: '2-digit',
    hour12: true,
  })
    .format(moment)
    .replace(/\s?[AP]M$/u, '');
}

/**
Minutes since midnight at a moment, in a zone: what a day's timeline is
measured in.
*/
export function minutesIn(moment: Date, timeZone: string): number {
  const parts = new Intl.DateTimeFormat('en-GB', {
    timeZone,
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).formatToParts(moment);
  const read = (type: string) => Number(parts.find((part) => part.type === type)?.value ?? 0);
  return read('hour') * 60 + read('minute');
}

/**
The day so many days after another, or before it with a negative count.
*/
export function addDays(day: Day, count: number): Day {
  const moved = utc(day);
  moved.setUTCDate(moved.getUTCDate() + count);
  return moved.toISOString().slice(0, 10);
}

/**
How many days from one day to another: 3 from Monday to Thursday, negative
when the second is earlier.
*/
export function daysBetween(from: Day, to: Day): number {
  return Math.round((utc(to).getTime() - utc(from).getTime()) / 86_400_000);
}

/**
True for a day written the way the API writes one, that is also a real day.
*/
export function isDay(words: string): boolean {
  return /^\d{4}-\d{2}-\d{2}$/.test(words) && !Number.isNaN(utc(words).getTime());
}

/**
The day of the week as the API numbers it: Monday is 1, Sunday is 7.
*/
export function weekdayOf(day: Day): number {
  return utc(day).getUTCDay() || 7;
}

/**
The seven days of the week a day falls in, Monday first.
*/
export function weekOf(day: Day): readonly Day[] {
  const monday = addDays(day, 1 - weekdayOf(day));
  return Array.from({ length: 7 }, (_, index) => addDays(monday, index));
}

/**
"Monday, December 14".
*/
export function longDay(day: Day): string {
  return write(day, { weekday: 'long', month: 'long', day: 'numeric' });
}

/**
"Dec 14".
*/
export function shortDay(day: Day): string {
  return write(day, { month: 'short', day: 'numeric' });
}

/**
"Monday".
*/
export function weekdayName(day: Day): string {
  return write(day, { weekday: 'long' });
}

/**
A run of days as a title says it: "December 14 to 20", or "December 28 to
January 3" across a month.
*/
export function daySpan(from: Day, to: Day): string {
  const start = write(from, { month: 'long', day: 'numeric' });
  const isOneMonth = from.slice(0, 7) === to.slice(0, 7);
  const end = write(to, isOneMonth ? { day: 'numeric' } : { month: 'long', day: 'numeric' });
  return `${start} to ${end}`;
}

/**
The day an instant the API sent falls on, in a zone.
*/
export function dayOf(instant: string, timeZone: string): Day {
  return dayIn(new Date(instant), timeZone);
}

/**
Minutes since midnight at an instant the API sent, in a zone.
*/
export function minutesOf(instant: string, timeZone: string): number {
  return minutesIn(new Date(instant), timeZone);
}

/**
An instant the API sent, in words, in a zone: "Dec 14, 10:05 AM".
*/
export function whenWords(instant: string, timeZone: string): string {
  return new Intl.DateTimeFormat(LOCALE, {
    timeZone,
    month: 'short',
    day: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
  }).format(new Date(instant));
}

/**
An instant the API sent, to the millisecond, in a zone, as a log shows it:
"Dec 14 10:05:12.473".
*/
export function stampWords(instant: string, timeZone: string): string {
  const parts = new Intl.DateTimeFormat(LOCALE, {
    timeZone,
    month: 'short',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    fractionalSecondDigits: 3,
    hourCycle: 'h23',
  }).formatToParts(new Date(instant));
  const part = (type: Intl.DateTimeFormatPartTypes) =>
    parts.find((each) => each.type === type)?.value ?? '';
  return `${part('month')} ${part('day')} ${part('hour')}:${part('minute')}:${part('second')}.${part('fractionalSecond')}`;
}

/**
How far a zone's clock is ahead of UTC at an instant, in milliseconds.
*/
function offsetAt(instant: number, timeZone: string): number {
  const parts = new Intl.DateTimeFormat('en-GB', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).formatToParts(new Date(instant));
  const read = (type: string) => Number(parts.find((part) => part.type === type)?.value ?? 0);
  const onTheWall = Date.UTC(
    read('year'),
    read('month') - 1,
    read('day'),
    read('hour'),
    read('minute'),
  );
  return onTheWall - Math.floor(instant / 60_000) * 60_000;
}

/**
The instant it is when a zone's clock says a time on a day, as the API
takes one: the two a form asks for, `YYYY-MM-DD` and `HH:MM`. A time the
clocks skip over lands an hour later.
*/
export function instantAt(day: Day, clock: string, timeZone: string): string {
  const [year = 0, month = 1, date = 1] = day.split('-').map(Number);
  const [hour = 0, minute = 0] = clock.split(':').map(Number);
  const onTheWall = Date.UTC(year, month - 1, date, hour, minute);
  const first = onTheWall - offsetAt(onTheWall, timeZone);
  const instant = onTheWall - offsetAt(first, timeZone);
  return new Date(instant).toISOString();
}

function twoDigits(count: number): string {
  return String(count).padStart(2, '0');
}

/**
The time of day an instant the API sent falls on, in a zone, as a form
holds it: `HH:MM`.
*/
export function clockOf(instant: string, timeZone: string): string {
  const minutes = minutesOf(instant, timeZone);
  return `${twoDigits(Math.floor(minutes / 60))}:${twoDigits(minutes % 60)}`;
}
