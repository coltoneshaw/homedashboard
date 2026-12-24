import { addDays, weekOf } from '@/lib/dates';
import type { MonthDay } from './MonthDays';

/**
The month's whole weeks, Monday to Sunday, with the days of the months
either side there to fill them.
*/
export function weeksOfMonth(month: string, today: string): MonthDay[][] {
  const first = `${month.slice(0, 8)}01`;
  const [start = first] = weekOf(first);
  const weeks: MonthDay[][] = [];
  for (let monday = start; weeks.length === 0 || monday.slice(0, 7) <= first.slice(0, 7);) {
    weeks.push(
      Array.from({ length: 7 }, (_, index) => {
        const date = addDays(monday, index);
        return {
          date,
          day: Number(date.slice(8)),
          isToday: date === today,
          ...(date.slice(0, 7) !== first.slice(0, 7) && { isOutside: true }),
        };
      }),
    );
    monday = addDays(monday, 7);
  }
  return weeks;
}
