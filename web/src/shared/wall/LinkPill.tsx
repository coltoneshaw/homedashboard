import type { ReactNode } from 'react';
import { Link } from 'react-router';
import classes from './LinkPill.module.css';
import { cx } from './cx';

interface LinkPillProperties {
  to: string;
  tone?: 'surface' | 'accent' | 'dark';
  children: ReactNode;
}

/**
A pill that goes somewhere: the links in a screen's top bar.
*/
export function LinkPill({ to, tone = 'surface', children }: LinkPillProperties) {
  return (
    <Link to={to} className={cx(classes, 'root', tone)}>
      {children}
    </Link>
  );
}
