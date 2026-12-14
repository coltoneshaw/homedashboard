import type { ReactNode } from 'react';
import classes from './SectionLabel.module.css';
import { cx } from './cx';

interface SectionLabelProperties {
  children: ReactNode;
  /**
  A quiet line on the right, such as "Tap to tick".
  */
  hint?: ReactNode;
  /**
  `accent` is for a label on a dark block.
  */
  tone?: 'text' | 'accent';
  size?: 'md' | 'sm';
}

/**
The small capitals that name a block: "EVERYONE'S DAY". It is the block's
heading.
*/
export function SectionLabel({
  children,
  hint,
  tone = 'text',
  size = 'md',
}: SectionLabelProperties) {
  const label = <h2 className={cx(classes, 'label', size, tone)}>{children}</h2>;
  if (hint === undefined || hint === null || hint === false) return label;
  return (
    <div className={cx(classes, 'row')}>
      {label}
      <span className={cx(classes, 'hint')}>{hint}</span>
    </div>
  );
}
