import { useEffect, useRef } from 'react';
import { IconLayoutDashboard } from '@tabler/icons-react';
import { Button, Icon } from '@/shared/ds';
import { ArrangePill } from './ArrangePill';
import { useRegistry } from './registry';
import type { ArrangeOptions } from './ArrangePill';

export type { BoardTemplate } from './ArrangePill';

interface ArrangeButtonProperties extends ArrangeOptions {
  isArranging: boolean;
  onChange: (isArranging: boolean) => void;
}

/**
Turns arranging on and off for the board on this screen. It is there only
for someone the server says may arrange this board (`layout.canArrange`): a
parent, or the person whose page it is. For anyone else, and on the wall
with nobody signed in, there is nothing here at all.

Pressing Arrange changes nothing else in the header and opens nothing by
itself: the button gives way to a small pill in the bottom right corner,
above the dock, with Add a tile, More and Done (`ArrangePill`). Done, or
Escape with no tile picked, ends arranging and brings the button back.
*/
export function ArrangeButton({ isArranging, onChange, layout, ...rest }: ArrangeButtonProperties) {
  const registry = useRegistry();
  const button = useRef<HTMLButtonElement>(null);
  // Set by Done, so the focus comes back to Arrange and is not lost.
  const fromDone = useRef(false);
  useEffect(() => {
    if (isArranging || !fromDone.current) return;
    fromDone.current = false;
    button.current?.focus();
  }, [isArranging]);
  // The gallery is never offered empty: not until the server has said which widgets are this reader's.
  if (!layout.canArrange || !registry.isWidgetsKnown) return null;
  if (isArranging)
    return (
      <ArrangePill
        layout={layout}
        onDone={() => {
          fromDone.current = true;
          onChange(false);
        }}
        {...rest}
      />
    );
  return (
    <Button
      ref={button}
      kind="quiet"
      leftSection={<Icon of={IconLayoutDashboard} />}
      onClick={() => {
        onChange(true);
      }}
    >
      Arrange
    </Button>
  );
}
