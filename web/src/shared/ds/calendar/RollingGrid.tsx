import { MONTHS } from '@/lib/dates';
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
  Called with a day when it is tapped: opening it.
  */
  onOpen?: (day: string) => void;
}

/**
A run of whole weeks from a Monday, laid out like the month: every day the
same size, today marked, a month's name under each first day. It is the
month's other shape, for a wall that shows what is coming and not the
weeks that are over.
*/
export function RollingGrid({ weeks, lines, onPick, onOpen }: RollingGridProperties) {
  const named = weeks.map((week) =>
    week.map((day) =>
      day.day === 1
        ? { ...day, monthLabel: MONTHS.short[Number(day.date.slice(5, 7)) - 1] ?? '' }
        : day,
    ),
  );
  return (
    <MonthDays
      weeks={named}
      lines={lines}
      {...(onPick && { onPick })}
      {...(onOpen && { onOpen })}
    />
  );
}
