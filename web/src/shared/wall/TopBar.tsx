import type { ReactNode } from 'react';
import { Icon } from './Icon';
import { LinkPill } from './LinkPill';
import classes from './TopBar.module.css';
import { cx } from './cx';

interface TopBarProperties {
  title: string;
  /**
  The way back, drawn before the title: `{ to: '/goals', label: 'Goals' }`.
  */
  back?: { to: string; label: string } | undefined;
  /**
  After the title: a pill or two about the screen.
  */
  left?: ReactNode;
  /**
  At the right: filters, links, the screen's main action.
  */
  right?: ReactNode;
}

/**
The header of every wall screen except Today: the screen's name as its one
`h1`, with room either side. 96 high on the canvas, like Today's header, so
every screen's main region starts at the same line.
*/
export function TopBar({ title, back, left, right }: TopBarProperties) {
  return (
    <header className={cx(classes, 'root')}>
      <div className={cx(classes, 'left')}>
        {back !== undefined && (
          <LinkPill to={back.to}>
            <Icon name="back" size={26} />
            {back.label}
          </LinkPill>
        )}
        <h1 className={cx(classes, 'title', back !== undefined && 'withBack')}>{title}</h1>
        {left}
      </div>
      <div className={cx(classes, 'right')}>{right}</div>
    </header>
  );
}
