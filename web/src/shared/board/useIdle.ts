import { createContext, useEffect, useEffectEvent } from 'react';

/**
What says someone is at the screen: a touch, a key, a scroll.
*/
const touches = ['pointerdown', 'keydown', 'wheel'] as const;

const SECOND = 1000;

/**
Calls `onIdle` once when nobody has touched the screen for `seconds`. A
touch, a key or a scroll anywhere on the page starts the wait again, and
after it has fired the next touch starts it again too. A change to `seconds`
starts it again at the new length. While `seconds` is not a positive number
nothing waits.

A module never reads the clock; the shell uses this to forget who is here.
*/
export function useIdle(seconds: number, onIdle: () => void): void {
  const fire = useEffectEvent(onIdle);
  useEffect(() => {
    if (!Number.isFinite(seconds) || seconds <= 0) return;
    const wait = () =>
      setTimeout(() => {
        fire();
      }, seconds * SECOND);
    let timer = wait();
    const again = () => {
      clearTimeout(timer);
      timer = wait();
    };
    for (const touch of touches) document.addEventListener(touch, again, { capture: true });
    return () => {
      clearTimeout(timer);
      for (const touch of touches) document.removeEventListener(touch, again, { capture: true });
    };
  }, [seconds]);
}

/**
How long the page on the screen keeps whoever is here: `'long'` on a page
read without touching (a review the family talks through), which keeps them
for a PIN session's idle time. Set by `Page` from its `stay`, read by the
shell's `HereHost`.
*/
export const StayContext = createContext<'long' | undefined>(undefined);
