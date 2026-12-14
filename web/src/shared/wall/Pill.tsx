import type { ReactNode } from 'react';
import classes from './Pill.module.css';
import { personStyle } from './cssVariables';
import { cx } from './cx';

interface PillProperties {
  tone: 'surface' | 'accent' | 'dark' | 'coral' | 'lane' | 'person';
  size: 'sm' | 'md' | 'lg';
  personColor?: string | undefined;
  icon?: ReactNode;
  children: ReactNode;
}

/**
A rounded label: a header fact, a kind chip, a cadence tag, a count, a status.
It says something and does nothing; a pill that is tapped is a `PillButton`
or a `LinkPill`.
*/
export function Pill({ tone, size, personColor, icon, children }: PillProperties) {
  return (
    <span className={cx(classes, 'root', tone, size)} style={personStyle(personColor)}>
      {icon}
      {children}
    </span>
  );
}
