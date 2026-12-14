import classes from './ProgressBar.module.css';
import { personStyle } from './cssVariables';
import { cx } from './cx';

interface ProgressBarProperties {
  /**
  0 to 1.
  */
  value: number;
  personColor: string;
}

/**
A rounded bar filled in a person's colour: how much of their week's jobs they
did.
*/
export function ProgressBar({ value, personColor }: ProgressBarProperties) {
  const percent = Math.round(Math.max(0, Math.min(value, 1)) * 100);
  return (
    <span
      role="progressbar"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      className={cx(classes, 'root')}
      style={personStyle(personColor)}
    >
      <span className={cx(classes, 'fill')} style={{ width: `${percent}%` }} />
    </span>
  );
}
