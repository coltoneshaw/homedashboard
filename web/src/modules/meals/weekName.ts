import { addDays, shortDay } from '@/lib/dates';
import type { Day } from '@/lib/dates';

/**
The week as its heading says it: "This week" alone, "Next week · Dec 28 to Jan 3"
and "Last week · Dec 14 to 20" beside this one, and only the dates further out.
Both days are Mondays.
*/
export function weekName(monday: Day, thisMonday: Day): string {
  const sunday = addDays(monday, 6);
  const end =
    monday.slice(0, 7) === sunday.slice(0, 7) ? String(Number(sunday.slice(8))) : shortDay(sunday);
  const dates = `${shortDay(monday)} to ${end}`;
  if (monday === thisMonday) return 'This week';
  if (monday === addDays(thisMonday, 7)) return `Next week · ${dates}`;
  if (monday === addDays(thisMonday, -7)) return `Last week · ${dates}`;
  return dates;
}
