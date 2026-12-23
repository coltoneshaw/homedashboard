import { MonthDays } from './MonthDays';
import type { MonthDay, MonthLine } from './MonthDays';

interface RollingGridProperties {
  /**
  The weeks, each seven days from Monday.
  */
  weeks: readonly (readonly MonthDay[])[];
  lines: readonly MonthLine[];
  /**
  Called with a line's id when it is pressed.
  */
  onPick?: (id: string) => void;
  /**
  Called with a day when its empty space is tapped.
  */
  onAdd?: (day: string) => void;
}

const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/**
A run of whole weeks from a Monday, laid out like the month: every day the
same size, today marked, a month's name under each first day. It is the
month's other shape, for a wall that shows what is coming and not the
weeks that are over.
*/
export function RollingGrid({ weeks, lines, onPick, onAdd }: RollingGridProperties) {
  const named = weeks.map((week) =>
    week.map((day) =>
      day.day === 1 ? { ...day, monthLabel: months[Number(day.date.slice(5, 7)) - 1] ?? '' } : day,
    ),
  );
  return (
    <MonthDays weeks={named} lines={lines} {...(onPick && { onPick })} {...(onAdd && { onAdd })} />
  );
}
