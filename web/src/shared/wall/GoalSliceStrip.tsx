import { Link } from 'react-router';
import type { GoalSlice } from '@/lib/wire';
import classes from './GoalSliceStrip.module.css';
import { SegmentBar } from './SegmentBar';
import { cx } from './cx';

interface GoalSliceStripProperties {
  slice: GoalSlice;
  /**
  Where a tap goes: the goal.
  */
  to: string;
}

/**
One goal in one line at the foot of a person's card: its caption over a thin
row of boxes. Always filled dark, so it reads on any person's colour.
*/
export function GoalSliceStrip({ slice, to }: GoalSliceStripProperties) {
  return (
    <Link to={to} className={cx(classes, 'root')}>
      <span className={cx(classes, 'caption')}>{slice.caption}</span>
      <span className={cx(classes, 'bar')}>
        <SegmentBar total={slice.segments} filled={slice.filled} size="slice" fill="dark" />
      </span>
    </Link>
  );
}
