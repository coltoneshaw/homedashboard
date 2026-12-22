import { useEffect, useRef, useSyncExternalStore } from 'react';
import type { ReactNode } from 'react';
import { remember, remembered } from '@/lib/remembered';
import { useAskParent } from './useAskParent';
import { useSession } from './useSession';

const KEY = 'numbersHidden';

/**
How this browser tab is showing numbers. A tap's hiding lives here, shared by
every screen of the tab; a hold is kept in the browser as well, and read from
there the first time it is asked for.
*/
const state: { isTapped: boolean; isHeld: boolean | undefined } = {
  isTapped: false,
  isHeld: undefined,
};
const listeners = new Set<() => void>();

function changed() {
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function isHeldNow(): boolean {
  state.isHeld ??= remembered(KEY) === 'held';
  return state.isHeld;
}

type Showing = 'shown' | 'tapped' | 'held';

function showing(): Showing {
  if (isHeldNow()) return 'held';
  return state.isTapped ? 'tapped' : 'shown';
}

function showAfterTap() {
  if (!state.isTapped) return;
  state.isTapped = false;
  changed();
}

/**
Forgets a tap and reads the hold from the browser again, as a reload does. For tests.
*/
export function resetNumbersHidden() {
  state.isTapped = false;
  state.isHeld = undefined;
  changed();
}

/**
The hide-numbers eye's state, for this screen. A tap (`toggle`) hides every
figure until a second tap, or until nobody is signed in any more. A hold
(`hold`) keeps them hidden in this browser through sign-out and reloads,
until `release`, which asks for a parent first; draw `gate` beside whatever
calls it. Nothing is sent to the server and nothing is fetched again: the
numbers are still in the browser, so this is how the screen looks, not a
protection.
*/
export function useNumbersHidden(): {
  isHidden: boolean;
  isHeld: boolean;
  toggle: () => void;
  hold: () => void;
  release: () => void;
  gate: ReactNode;
} {
  const now = useSyncExternalStore(subscribe, showing);
  const parent = useAskParent('show the numbers again');
  const person = useSession().data?.personId;
  const was = useRef(person);
  useEffect(() => {
    // Someone was here and now nobody is: sign-out, or the PIN ran out.
    if (person === undefined && was.current !== undefined) showAfterTap();
    was.current = person;
  }, [person]);
  return {
    isHidden: now !== 'shown',
    isHeld: now === 'held',
    toggle: () => {
      if (isHeldNow()) return;
      state.isTapped = !state.isTapped;
      changed();
    },
    hold: () => {
      state.isHeld = true;
      state.isTapped = false;
      remember(KEY, 'held');
      changed();
    },
    release: () => {
      parent.ask(() => {
        state.isHeld = false;
        state.isTapped = false;
        remember(KEY, 'shown');
        changed();
      });
    },
    gate: parent.gate,
  };
}
