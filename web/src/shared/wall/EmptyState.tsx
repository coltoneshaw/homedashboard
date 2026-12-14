import type { ReactNode } from 'react';
import { Block } from './Block';
import classes from './EmptyState.module.css';
import { cx } from './cx';

interface EmptyStateProperties {
  title: string;
  body?: string | undefined;
  /**
  One way forward: a `PillButton` or a `LinkPill`.
  */
  action?: ReactNode;
}

/**
What a list shows when there is nothing in it: a dashed outline that says so
plainly and, where there is one, offers the next step.
*/
export function EmptyState({ title, body, action }: EmptyStateProperties) {
  return (
    <Block fill="dashed" className={cx(classes, 'root')}>
      <p className={cx(classes, 'title')}>{title}</p>
      {body !== undefined && body !== '' && <p className={cx(classes, 'body')}>{body}</p>}
      {action}
    </Block>
  );
}
