import { dayOf, nearDay, weekdayShortDay } from '@/lib/dates';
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
    days.push({ day, heading: nearDay(day, today) ?? weekdayShortDay(day), entries: [entry] });
  }
  return days;
}
