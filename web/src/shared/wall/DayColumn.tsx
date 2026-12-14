import type { ReactNode } from 'react';
import classes from './DayColumn.module.css';
import { cx } from './cx';

interface DayColumnProperties {
  /**
  "Mon".
  */
  weekday: string;
  /**
  The day of the month.
  */
  dayNumber: number;
  today?: boolean;
  /**
  The day's lines.
  */
  children?: ReactNode;
  /**
  Pinned to the bottom: the dinner card.
  */
  footer?: ReactNode;
}

/**
One day of a week: its name and number, its lines, and something pinned to
the bottom. Today is outlined and filled with the accent.
*/
export function DayColumn({
  weekday,
  dayNumber,
  today = false,
  children,
  footer,
}: DayColumnProperties) {
  return (
    <section
      aria-current={today ? 'date' : undefined}
      className={cx(classes, 'root', today && 'today')}
    >
      <h3 className={cx(classes, 'head')}>
        <span className={cx(classes, 'weekday')}>{weekday}</span>
        <span className={cx(classes, 'number')}>{dayNumber}</span>
        {today && <span className={cx(classes, 'todayTag')}>Today</span>}
      </h3>
      {children}
      {footer !== undefined && footer !== null && footer !== false && (
        <div className={cx(classes, 'footer')}>{footer}</div>
      )}
    </section>
  );
}
