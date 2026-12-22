import { Box } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import classes from './DayCards.module.css';

/**
The box the week's day cards (MealCard) sit in. The cards fold by the width
of the box, not the window: seven across, four and three, two, one. The box
is as tall as the cards, and the cards draw at the size that width allows.
*/
export function DayCards({ children }: { children: ReactNode }) {
  return (
    <Box className={pick(classes, 'week')}>
      <Box className={pick(classes, 'days')}>{children}</Box>
    </Box>
  );
}
