import { MonthDays } from './MonthDays';
import type { MonthLine } from './MonthDays';
import { weeksOfMonth } from './monthWeeks';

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
  /**
  Called with a day when it is tapped: opening it.
  */
  onOpen?: (day: string) => void;
}

/**
A month at a glance: its whole weeks from Monday, every day the same size,
today ringed, and each day's dates and events as plain lines with a dot
for each person.
*/
export function MonthGrid({ month, today, lines, onPick, onOpen }: MonthGridProperties) {
  return (
    <MonthDays
      weeks={weeksOfMonth(month, today)}
      lines={lines}
      {...(onPick && { onPick })}
      {...(onOpen && { onOpen })}
    />
  );
}
