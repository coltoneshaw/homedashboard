import type { ReactNode } from 'react';
import classes from './Countdown.module.css';
import { cx } from './cx';

interface CountdownProperties {
  /**
  The number, already worked out: "11".
  */
  value: string;
  /**
  What it counts: "sleeps".
  */
  unit: string;
  /**
  A quiet line on the right: "Still to do: wrap presents".
  */
  side?: ReactNode;
  size?: 'card' | 'big';
}

/**
A big number of sleeps, for a look-forward goal.
*/
export function Countdown({ value, unit, side, size = 'card' }: CountdownProperties) {
  return (
    <div className={cx(classes, 'root', size)}>
      <span className={cx(classes, 'value')}>{value}</span>
      <span className={cx(classes, 'unit')}>{unit}</span>
      {side !== undefined && side !== null && side !== false && side !== '' && (
        <span className={cx(classes, 'side')}>{side}</span>
      )}
    </div>
  );
}
