import classes from './StepBadge.module.css';
import { cx } from './cx';

interface StepBadgeProperties {
  n: number;
}

/**
A step's number in a dark circle: the three parts of the Sunday reset, the
steps of the new-goal wizard.
*/
export function StepBadge({ n }: StepBadgeProperties) {
  return (
    <span role="img" aria-label={`Step ${n}`} className={cx(classes, 'root')}>
      {n}
    </span>
  );
}
