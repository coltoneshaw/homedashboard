import { Indicator } from '@mantine/core';
import type { ReactNode, Ref } from 'react';

/**
The attention count over a control: a dot with the number, drawn in the theme's
attention color. Nothing is drawn over the control when the count is zero. It
takes a `ref` so a popover can anchor to it.
*/
export function CountDot({
  count,
  children,
  ref,
}: {
  count: number;
  children: ReactNode;
  ref?: Ref<HTMLDivElement>;
}) {
  return (
    <Indicator ref={ref} color="coral" label={count} disabled={count <= 0}>
      {children}
    </Indicator>
  );
}
