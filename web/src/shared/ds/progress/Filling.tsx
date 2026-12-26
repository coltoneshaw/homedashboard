import { Box } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import classes from './Filling.module.css';

/**
How far a drawing grows with its tile. "standard" is the goal drawings' own
steps. "large" draws a bigger number for a tile that holds only that number,
and grows the words beside it too.
*/
type FillingSteps = 'standard' | 'large';

/**
What a Filling holds.
*/
export interface FillingProperties {
  /**
  The drawing: a number, a countdown, a ring and the like.
  */
  children: ReactNode;
  /**
  How far it grows. "standard" when not given.
  */
  steps?: FillingSteps;
}

/**
Gives a drawing what is left of its tile. The drawings read the room it
sets, so a bigger tile draws a bigger number or ring, and a short one a
smaller number, not a cut one.
*/
export function Filling({ children, steps = 'standard' }: FillingProperties) {
  return (
    <Box className={pick(classes, 'fill')} data-steps={steps}>
      {children}
    </Box>
  );
}
