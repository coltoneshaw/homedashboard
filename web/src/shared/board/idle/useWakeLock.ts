import { useEffect } from 'react';

/**
Keeps the screen on while `isHeld`, where the browser offers a screen wake
lock, and lets it go when the wall wakes. A browser without one, or one
that refuses (a hidden tab, a low battery), simply does not hold it.
*/
export function useWakeLock(isHeld: boolean) {
  useEffect(() => {
    if (!isHeld) return;
    let lock: WakeLockSentinel | undefined;
    let isDone = false;
    const take = async () => {
      try {
        const taken = await navigator.wakeLock.request('screen');
        if (isDone) {
          await taken.release();
          return;
        }
        lock = taken;
      } catch {
        // No wake lock here, or the browser said no: the screen keeps its own timeout.
      }
    };
    if ('wakeLock' in navigator) void take();
    return () => {
      isDone = true;
      const held = lock;
      if (!held) return;
      const letGo = async () => {
        try {
          await held.release();
        } catch {
          // Already let go by the browser.
        }
      };
      void letGo();
    };
  }, [isHeld]);
}
