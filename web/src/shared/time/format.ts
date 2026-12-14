/**
How the wall writes times and dates: 12-hour times without am or pm
("10:05"), full dates without the year ("Monday, December 14"), all in the
household's timezone rather than the browser's.
*/

function parts(date: Date, timezone: string, options: Intl.DateTimeFormatOptions) {
  const formatted = new Intl.DateTimeFormat('en-US', { ...options, timeZone: timezone });
  const out: Partial<Record<Intl.DateTimeFormatPartTypes, string>> = {};
  for (const part of formatted.formatToParts(date)) out[part.type] = part.value;
  return out;
}

/**
"10:05": the hour on a 12-hour clock, no leading zero, no am or pm.
*/
export function formatClock(date: Date, timezone: string): string {
  const { hour = '', minute = '' } = parts(date, timezone, {
    hour: 'numeric',
    minute: '2-digit',
    hour12: true,
  });
  return `${hour}:${minute}`;
}

/**
"Monday, December 14".
*/
export function formatLongDate(date: Date, timezone: string): string {
  const {
    weekday = '',
    month = '',
    day = '',
  } = parts(date, timezone, {
    weekday: 'long',
    month: 'long',
    day: 'numeric',
  });
  return `${weekday}, ${month} ${day}`;
}

/**
The local date as `YYYY-MM-DD`, the form the API takes and gives.
*/
export function localDate(date: Date, timezone: string): string {
  const {
    year = '',
    month = '',
    day = '',
  } = parts(date, timezone, {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  });
  return `${year}-${month}-${day}`;
}

/**
"1 sleep", "11 sleeps": how a kid counts days.
*/
export function formatSleeps(count: number): string {
  return count === 1 ? '1 sleep' : `${count} sleeps`;
}

const WEEKDAYS = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];

/**
The name of an ISO weekday (1 is Monday, 7 is Sunday), in full or as the three
letters a day column shows.
*/
export function weekdayName(isoWeekday: number, length: 'long' | 'short' = 'long'): string {
  const name = WEEKDAYS[(((isoWeekday - 1) % 7) + 7) % 7] ?? '';
  return length === 'short' ? name.slice(0, 3) : name;
}
