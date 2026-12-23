import { addDays, weekOf } from '@/lib/dates';
import { MonthDays } from './MonthDays';
import type { MonthDay, MonthLine } from './MonthDays';

interface MonthGridProperties {
  /**
  Any day in the month to show, as YYYY-MM-DD.
  */
  month: string;
  /**
  Today in the household, as YYYY-MM-DD: the day ringed. Never the browser's date.
  */
  today: string;
  lines: readonly MonthLine[];
  /**
  Called with a line's id when it is pressed.
  */
  onPick?: (id: string) => void;
}

/**
The month's whole weeks, Monday to Sunday, with the days of the months
either side there to fill them.
*/
function weeksOfMonth(month: string, today: string): MonthDay[][] {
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

/**
A month at a glance: its whole weeks from Monday, every day the same size,
today ringed, and each day's dates and events as plain lines with a dot
for each person.
*/
export function MonthGrid({ month, today, lines, onPick }: MonthGridProperties) {
  return <MonthDays weeks={weeksOfMonth(month, today)} lines={lines} {...(onPick && { onPick })} />;
}
