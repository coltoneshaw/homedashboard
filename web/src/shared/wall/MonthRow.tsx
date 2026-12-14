import type { VizCell } from '@/lib/wire';
import classes from './MonthRow.module.css';
import { cx } from './cx';

const STATE_CLASSES: Partial<Record<VizCell['state'], string>> = {
  yes: 'yes',
  now: 'now',
  soon: 'soon',
};

interface MonthRowProperties {
  /**
  One cell per month. `yes` fills dark (a month that counted), `now` is coral
  (this month needs attention), `soon` is the accent (this month is planned),
  anything else is empty.
  */
  cells: VizCell[];
}

/**
A year as twelve lettered boxes, for stay-under and make-time goals.
*/
export function MonthRow({ cells }: MonthRowProperties) {
  const counted = cells.filter((cell) => cell.state === 'yes').length;
  return (
    <div
      role="img"
      aria-label={`${counted} of ${cells.length} months`}
      className={cx(classes, 'root')}
    >
      {cells.map((cell, index) => (
        <span key={index} className={cx(classes, 'cell', STATE_CLASSES[cell.state])}>
          {cell.label}
        </span>
      ))}
    </div>
  );
}
