import { Indicator } from '@mantine/core';
import type { ReactNode } from 'react';

/**
The attention count over a control: a dot with the number, drawn in the theme's
attention color. Nothing is drawn over the control when the count is zero.
*/
export function CountDot({ count, children }: { count: number; children: ReactNode }) {
  return (
    <Indicator color="coral" label={count} disabled={count <= 0}>
      {children}
    </Indicator>
  );
}
