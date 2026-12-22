import { Box } from '@mantine/core';
import type { ReactNode, Ref } from 'react';
import { pick } from '../internal/pick';
import classes from './fit.module.css';

/**
The box the week's dinner cards sit in (see useFitting): as many across as
the width holds, taking the room its tile has left.
*/
export function FitGrid({
  ref,
  isCompact,
  children,
}: {
  ref: Ref<HTMLDivElement>;
  isCompact: boolean;
  children: ReactNode;
}) {
  return (
    <Box
      ref={ref}
      className={`${pick(classes, 'room')} ${pick(classes, 'cards')}`}
      mod={{ compact: isCompact }}
    >
      {children}
    </Box>
  );
}
