import { addDays, dayOf, minutesOf, weekdayShortDay } from '@/lib/dates';
import type { PersonLogEntry } from '@/lib/wire';

export interface LogDay {
  day: string;
  heading: string;
  entries: PersonLogEntry[];
}

/**
Entries, already newest first, cut into days in the household's zone: Today,
Yesterday, then the date.
*/
export function daysOf(
  entries: readonly PersonLogEntry[],
  today: string,
  timezone: string,
): LogDay[] {
  const days: LogDay[] = [];
  for (const entry of entries) {
    const day = dayOf(entry.at, timezone);
    const last = days.at(-1);
    if (last?.day === day) {
      last.entries.push(entry);
      continue;
    }
    let heading = weekdayShortDay(day);
    if (day === today) heading = 'Today';
    else if (day === addDays(today, -1)) heading = 'Yesterday';
    days.push({ day, heading, entries: [entry] });
  }
  return days;
}

/**
The time on the clock at an instant the server sent, in the household's zone: "9:30 AM".
*/
export function timeOf(at: string, timezone: string): string {
  const minutes = minutesOf(at, timezone);
  const hour = Math.floor(minutes / 60);
  const clock = hour % 12 === 0 ? 12 : hour % 12;
  return `${String(clock)}:${String(minutes % 60).padStart(2, '0')} ${hour < 12 ? 'AM' : 'PM'}`;
}
