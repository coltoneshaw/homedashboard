import { Box } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import classes from './Filling.module.css';

/**
What a Filling holds.
*/
export interface FillingProperties {
  /**
  The drawing: a number, a countdown, a ring and the like.
  */
  children: ReactNode;
}

/**
Gives a drawing what is left of its tile. The drawings read the room it
sets, so a bigger tile draws a bigger number or ring, and a short one a
smaller number, not a cut one.
*/
export function Filling({ children }: FillingProperties) {
  return <Box className={pick(classes, 'fill')}>{children}</Box>;
}
