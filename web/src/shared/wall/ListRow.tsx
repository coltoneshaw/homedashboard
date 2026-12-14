import type { ReactNode } from 'react';
import { Link } from 'react-router';
import classes from './ListRow.module.css';
import { cx } from './cx';

interface ListRowProperties {
  title: string;
  sub?: string | undefined;
  /**
  Sits at the right: a status pill, a date, a button.
  */
  trailing?: ReactNode;
  /**
  Makes the whole row a link. Leave `trailing` non-interactive then.
  */
  to?: string | undefined;
  /**
  `surface` for a row on a coloured block; `none` on a white one.
  */
  fill?: 'none' | 'surface';
}

/**
A titled row with a line under the title and something at the right: a goal at
the Sunday reset, a rhythm on Our year.
*/
export function ListRow({ title, sub, trailing, to, fill = 'none' }: ListRowProperties) {
  const className = cx(classes, 'root', fill === 'surface' && 'surface');
  const content = (
    <>
      <span className={cx(classes, 'text')}>
        <span className={cx(classes, 'title')}>{title}</span>
        {sub !== undefined && sub !== '' && <span className={cx(classes, 'sub')}>{sub}</span>}
      </span>
      {trailing !== undefined && trailing !== null && trailing !== false && (
        <span className={cx(classes, 'trailing')}>{trailing}</span>
      )}
    </>
  );
  if (to !== undefined) {
    return (
      <Link to={to} className={className}>
        {content}
      </Link>
    );
  }
  return <div className={className}>{content}</div>;
}
