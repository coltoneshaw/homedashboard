import classes from './SegmentBar.module.css';
import { cssVariables } from './cssVariables';
import { cx } from './cx';

/**
More boxes than this would not read as boxes; the server never sends more.
*/
const MAX_BOXES = 60;

interface SegmentBarProperties {
  total: number;
  filled: number;
  /**
  `slice` under a name on Today, `card` on a goal card, `big` on a kid's goal.
  */
  size: 'slice' | 'card' | 'big';
  fill: 'dark' | 'person';
  personColor?: string | undefined;
  /**
  Boxes per row at `big`; 10 when left out.
  */
  columns?: number;
}

/**
Progress as a row of boxes, one per step: 12 of 20 books is twelve filled
boxes. To a screen reader it is "12 of 20".
*/
export function SegmentBar({
  total,
  filled,
  size,
  fill,
  personColor,
  columns = 10,
}: SegmentBarProperties) {
  const count = Math.max(0, Math.min(Math.round(total), MAX_BOXES));
  return (
    <div
      role="img"
      aria-label={`${filled} of ${total}`}
      className={cx(classes, 'root', size, fill, count > 12 && 'dense')}
      style={cssVariables({ '--person': personColor, '--columns': columns })}
    >
      {Array.from({ length: count }, (_, index) => (
        <span key={index} className={cx(classes, 'box', index < filled && 'on')} />
      ))}
    </div>
  );
}
