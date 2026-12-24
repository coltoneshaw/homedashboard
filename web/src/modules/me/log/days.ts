import { addDays, dayOf, weekdayShortDay } from '@/lib/dates';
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
