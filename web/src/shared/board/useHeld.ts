import { useEffect, useState } from 'react';

/**
What says someone is at the screen: a touch, a key, a scroll. The same as
`useIdle`'s.
*/
const touches = ['pointerdown', 'keydown', 'wheel'] as const;

const SECOND = 1000;

/**
How long after the last touch a board stays as it was. Long enough for a
second tap, short enough that a tile due on shows soon after.
*/
export const holdSeconds = 20;

/**
`value` as it was when someone last started touching the screen, until
nobody has touched it for `holdSeconds`; then `value` again. A board holds
the moment it lays out at with this, so a tile coming or going never moves
another under a finger (hole 26 on issue 1343). `key` says when `value` has
changed.
*/
export function useHeldWhileTouched<T>(value: T, key: string): T {
  const [isTouched, setIsTouched] = useState(false);
  const [held, setHeld] = useState({ value, key });
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    const touched = () => {
      clearTimeout(timer);
      setIsTouched(true);
      timer = setTimeout(() => {
        setIsTouched(false);
      }, holdSeconds * SECOND);
    };
    for (const touch of touches) document.addEventListener(touch, touched, { capture: true });
    return () => {
      clearTimeout(timer);
      for (const touch of touches) document.removeEventListener(touch, touched, { capture: true });
    };
  }, []);
  if (!isTouched && held.key !== key) setHeld({ value, key });
  return isTouched ? held.value : value;
}
