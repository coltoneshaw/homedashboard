/**
Days and times, the way the whole wall writes them.

A day is the string the API sends: "2026-12-14". It has no time and no zone,
so it never slips a day on a screen in another zone. Everything here takes
and returns that string; only `dayIn` and `clockIn` look at a moment, and
they are told the household's zone.
*/
export type Day = string;

const LOCALE = 'en-US';

// Building a formatter is slow, slower than using one many times over, and a
// week of events asks for the same few hundreds of times: each is made once.
const formatters = new Map<string, Intl.DateTimeFormat>();

function formatter(locale: string, options: Intl.DateTimeFormatOptions): Intl.DateTimeFormat {
  const key = `${locale} ${JSON.stringify(options)}`;
  const known = formatters.get(key);
  if (known !== undefined) return known;
  const made = new Intl.DateTimeFormat(locale, options);
  formatters.set(key, made);
  return made;
}

const zones = new Map<string, boolean>();

function utc(day: Day): Date {
  return new Date(`${day}T00:00:00Z`);
}

/**
Whether a name is a time zone this browser knows. The server's answer for a
browser it does not know is an empty zone, and a formatter built with one
throws: nothing here may.
*/
export function isZone(name: string): boolean {
  if (name === '') return false;
  const known = zones.get(name);
  if (known !== undefined) return known;
  let isKnown = true;
  try {
    formatter('en', { timeZone: name });
  } catch {
    isKnown = false;
  }
  zones.set(name, isKnown);
  return isKnown;
}

/**
The zone this browser is in, or "" when it says none we know.
*/
export function browserZone(): string {
  const zone = new Intl.DateTimeFormat().resolvedOptions().timeZone;
  return isZone(zone) ? zone : '';
}

/**
Every zone name a person can pick, with this browser's own among them.
*/
export function zoneNames(): string[] {
  const zones = Intl.supportedValuesOf('timeZone');
  const here = browserZone();
  return here === '' || zones.includes(here) ? zones : [here, ...zones];
}

/**
The zone to write in: the one given, or UTC while there is none yet.
*/
function zoneOr(name: string): string {
  return isZone(name) ? name : 'UTC';
}

function write(day: Day, options: Intl.DateTimeFormatOptions): string {
  return formatter(LOCALE, { ...options, timeZone: 'UTC' }).format(utc(day));
}

/**
The moment a day and a time on the clock (`HH:MM`, 24 hour) fall at in a
zone, as RFC 3339 in UTC: what the server is sent for an event that starts
at 1:00 PM on Dec 29 in the household's zone.
*/
export function instantOf(day: Day, time: string, timeZone: string): string {
  const [hour = 0, minute = 0] = time.split(':', 2).map(Number);
  const wall = Date.parse(`${day}T00:00:00Z`) + (hour * 60 + minute) * 60_000;
  let guess = wall;
  // Twice: once to find the zone's offset, again in case it changes between the two.
  for (let step = 0; step < 2; step += 1) {
    const moment = new Date(guess);
    const seen =
      Date.parse(`${dayIn(moment, timeZone)}T00:00:00Z`) + minutesIn(moment, timeZone) * 60_000;
    guess += wall - seen;
  }
  return new Date(guess).toISOString().replace('.000Z', 'Z');
}

/**
The day it is at a moment, in a zone.
*/
export function dayIn(moment: Date, timeZone: string): Day {
  // en-CA writes a date as 2026-12-14.
  return formatter('en-CA', {
    timeZone: zoneOr(timeZone),
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(moment);
}

/**
Weekday names, Monday first like the API's weekdays, short and long. The one
list: a screen imports it and never types the names again.
*/
export const WEEKDAYS = {
  short: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'],
  long: ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'],
} as const;

/**
Month names, January first, short and long.
*/
export const MONTHS = {
  short: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
  long: [
    'January',
    'February',
    'March',
    'April',
    'May',
    'June',
    'July',
    'August',
    'September',
    'October',
    'November',
    'December',
  ],
} as const;

/**
The time on the clock, and whether it is morning or evening.
*/
export interface Clock {
  /**
  "10:05", in 12-hour time with no marker.
  */
  time: string;
  period: 'am' | 'pm';
}

/**
The time on the clock at a moment, in a zone: "10:05" and "am". The marker
comes apart from the time so a screen can set it smaller.
*/
export function clockIn(moment: Date, timeZone: string): Clock {
  const parts = formatter(LOCALE, {
    timeZone: zoneOr(timeZone),
    hour: 'numeric',
    minute: '2-digit',
    hour12: true,
  }).formatToParts(moment);
  const read = (type: string) => parts.find((part) => part.type === type)?.value ?? '';
  return {
    time: `${read('hour')}:${read('minute')}`,
    period: read('dayPeriod').toUpperCase() === 'PM' ? 'pm' : 'am',
  };
}

/**
The clock face for minutes after midnight: 17:30 is "5:30" and "pm". A day
that runs past 24 hours wraps.
*/
export function clockOfMinutes(minutes: number): Clock {
  const wrapped = ((minutes % 1440) + 1440) % 1440;
  const hour = Math.floor(wrapped / 60);
  return {
    time: `${hour % 12 === 0 ? 12 : hour % 12}:${String(wrapped % 60).padStart(2, '0')}`,
    period: hour < 12 ? 'am' : 'pm',
  };
}

/**
The one way a time of day is written for people: minutes after midnight as
"5:30 PM".
*/
export function clockText(minutes: number): string {
  const { time, period } = clockOfMinutes(minutes);
  return `${time} ${period.toUpperCase()}`;
}

/**
Minutes since midnight at a moment, in a zone: what a day's timeline is
measured in.
*/
export function minutesIn(moment: Date, timeZone: string): number {
  const parts = formatter('en-GB', {
    timeZone: zoneOr(timeZone),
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
The day a setting names, when it is a real day ('2027-01-02', past or future);
today for anything else ('', 'soon', '2026-02-31'). Never throws.
*/
export function dayOr(words: string, today: Day): Day {
  return isDay(words) && addDays(words, 0) === words ? words : today;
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
"Mon, Dec 14".
*/
export function weekdayShortDay(day: Day): string {
  return write(day, { weekday: 'short', month: 'short', day: 'numeric' });
}

/**
"December 14".
*/
export function monthDay(day: Day): string {
  return write(day, { month: 'long', day: 'numeric' });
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
"Mon", the short weekday.
*/
export function weekdayShort(day: Day): string {
  return WEEKDAYS.short[weekdayOf(day) - 1] ?? '';
}

/**
"Today", "Yesterday" or "Tomorrow" when a day is that near today, else
undefined: the caller says a farther day its own way.
*/
export function nearDay(day: Day, today: Day): 'Today' | 'Yesterday' | 'Tomorrow' | undefined {
  if (day === today) return 'Today';
  if (day === addDays(today, -1)) return 'Yesterday';
  if (day === addDays(today, 1)) return 'Tomorrow';
  return undefined;
}

/**
"December", the month a day falls in.
*/
export function monthName(day: Day): string {
  return write(day, { month: 'long' });
}

/**
"December 2026".
*/
export function monthYear(day: Day): string {
  return write(day, { month: 'long', year: 'numeric' });
}

/**
"Jan 5, 2026".
*/
export function fullDay(day: Day): string {
  return write(day, { month: 'short', day: 'numeric', year: 'numeric' });
}

/**
The week of the year a day falls in, numbered as ISO 8601 does: the week with the year's first Thursday is week 1.
*/
export function isoWeekOf(day: Day): number {
  const thursday = utc(addDays(day, 4 - weekdayOf(day)));
  const first = Date.UTC(thursday.getUTCFullYear(), 0, 1);
  return Math.floor((thursday.getTime() - first) / (7 * 86_400_000)) + 1;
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
  return formatter(LOCALE, {
    timeZone: zoneOr(timeZone),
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
  const parts = formatter(LOCALE, {
    timeZone: zoneOr(timeZone),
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
