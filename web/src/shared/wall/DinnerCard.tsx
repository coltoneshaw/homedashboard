import type { ReactNode } from 'react';
import classes from './DinnerCard.module.css';
import { cx } from './cx';

interface DinnerCardProperties {
  /**
  The dinner's short title. Not needed when nothing is planned.
  */
  title: string;
  /**
  One `NoteTag` under the title: "30 minutes", "Start by 9 am".
  */
  tag?: ReactNode;
  /**
  False draws "Not planned yet" in place of a title.
  */
  planned: boolean;
}

/**
The dinner at the bottom of a day column.
*/
export function DinnerCard({ title, tag, planned }: DinnerCardProperties) {
  return (
    <div className={cx(classes, 'root', !planned && 'open')}>
      <span className={cx(classes, 'label')}>Dinner</span>
      <span className={cx(classes, 'title')}>
        {planned && title !== '' ? title : 'Not planned yet'}
      </span>
      {tag}
    </div>
  );
}
