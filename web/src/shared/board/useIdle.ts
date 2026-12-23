import { createContext, use, useEffect, useEffectEvent } from 'react';
import { useIsUnsaved } from '@/lib/unsaved';
import { useSession } from './useSession';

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
read without touching (a review the family talks through), and `'parent'` in
a parent's place (Admin), both for a PIN session's idle time. Set by `Page`
from its `stay` and by `ParentPlace`, read by the shell's hosts.
*/
export const StayContext = createContext<'long' | 'parent' | undefined>(undefined);

/**
The longest a form's unsaved text keeps a screen from going idle: past ten
minutes with no touch or key the wall forgets who is here and goes to its
photos whatever is typed, so a half-typed key does not sit on a wall.
*/
export const unsavedLimitSeconds = 10 * 60;

/**
How long this screen waits with nobody touching it: the screen's idle
seconds, a PIN session's on a page that stays long or in a parent's place,
and at least `unsavedLimitSeconds` while a form has unsaved text. Zero while
the server has not said.
*/
export function useIdleSeconds(): number {
  const session = useSession().data;
  const stay = use(StayContext);
  const isUnsaved = useIsUnsaved();
  const seconds = (stay === undefined ? session?.idleSeconds : session?.pinIdleSeconds) ?? 0;
  if (seconds <= 0) return 0;
  return isUnsaved ? Math.max(seconds, unsavedLimitSeconds) : seconds;
}
