import { Tooltip } from '@mantine/core';
import { IconEye, IconEyeOff } from '@tabler/icons-react';
import { useEffect, useRef, useState } from 'react';
import { IconButton } from '@/shared/ds';
import { useNumbersHidden } from './useNumbersHidden';

// How long a press is held before it holds the numbers hidden.
const LONG_PRESS_MS = 600;
// How long a tap on a held eye keeps saying why nothing changed.
const TELLING_MS = 3000;

const HINT = 'Hides the numbers on this screen. They are still here.';
const HELD = 'Numbers are kept hidden: press and hold to show them';

/**
The eye at the top of every wall screen. A tap hides every figure on the
screen, and a second tap shows them; signing out shows them too. A press
held for a moment keeps them hidden in this browser, through sign-out and
reloads, until another long press and a parent's PIN. Shift+Enter or
Shift+Space is the long press from a keyboard. It changes how the screen
looks and nothing else: the numbers are still in the browser.
*/
export function NumbersEye() {
  const numbers = useNumbersHidden();
  const pressing = useRef<ReturnType<typeof setTimeout>>(undefined);
  const longPress = useRef(false);
  const spaceWithShift = useRef(false);
  const [isTelling, setIsTelling] = useState(false);

  useEffect(() => {
    if (!isTelling) return;
    const quiet = setTimeout(() => {
      setIsTelling(false);
    }, TELLING_MS);
    return () => {
      clearTimeout(quiet);
    };
  }, [isTelling]);
  useEffect(
    () => () => {
      clearTimeout(pressing.current);
    },
    [],
  );

  const pressLong = () => {
    if (numbers.isHeld) numbers.release();
    else numbers.hold();
  };
  const letGo = () => {
    clearTimeout(pressing.current);
    pressing.current = undefined;
  };

  let label = numbers.isHidden ? 'Show the numbers' : 'Hide the numbers';
  if (numbers.isHeld) label = HELD;
  return (
    <>
      <Tooltip label={numbers.isHeld ? HELD : HINT} {...(isTelling && { opened: true })}>
        <IconButton
          kind="soft"
          size="md"
          label={label}
          isActive={numbers.isHidden}
          icon={numbers.isHidden ? IconEyeOff : IconEye}
          onPointerDown={() => {
            longPress.current = false;
            letGo();
            pressing.current = setTimeout(() => {
              pressing.current = undefined;
              longPress.current = true;
              pressLong();
            }, LONG_PRESS_MS);
          }}
          onPointerUp={letGo}
          onPointerLeave={letGo}
          onPointerCancel={letGo}
          onContextMenu={(event) => {
            // A finger held on a touch screen otherwise opens the browser's menu.
            event.preventDefault();
          }}
          onKeyDown={(event) => {
            if (!event.shiftKey || (event.key !== 'Enter' && event.key !== ' ')) return;
            // Not a click as well: Enter clicks as it goes down, Space as it comes up.
            event.preventDefault();
            if (event.key === ' ') spaceWithShift.current = true;
            if (!event.repeat) pressLong();
          }}
          onKeyUp={(event) => {
            if (event.key !== ' ' || !spaceWithShift.current) return;
            spaceWithShift.current = false;
            event.preventDefault();
          }}
          onClick={() => {
            if (longPress.current) {
              longPress.current = false;
              return;
            }
            if (numbers.isHeld) setIsTelling(true);
            else numbers.toggle();
          }}
        />
      </Tooltip>
      {numbers.gate}
    </>
  );
}
