import { dayOf, nearDay, weekdayShortDay } from '@/lib/dates';
import type { PersonLogEntry } from '@/lib/wire';

export interface LogDay {
  day: string;
  heading: string;
  entries: PersonLogEntry[];
}

/**
Entries cut into days in the household's zone: Today, Yesterday, then the date.
The server sends them in the order they were written, which is not always the
order they happened (a reminder is written ahead of its time), so each day
appears once, newest day first, and its entries newest first.
*/
export function daysOf(
  entries: readonly PersonLogEntry[],
  today: string,
  timezone: string,
): LogDay[] {
  const byDay = new Map<string, PersonLogEntry[]>();
  for (const entry of entries) {
    const day = dayOf(entry.at, timezone);
    const list = byDay.get(day);
    if (list) list.push(entry);
    else byDay.set(day, [entry]);
  }
  return [...byDay]
    .toSorted(([a], [b]) => b.localeCompare(a))
    .map(([day, list]) => ({
      day,
      heading: nearDay(day, today) ?? weekdayShortDay(day),
      entries: list.toSorted((a, b) => Date.parse(b.at) - Date.parse(a.at)),
    }));
}
