import { useEffect } from 'react';

/**
Keeps the screen on while `isHeld`, where the browser offers a screen wake
lock, and lets it go when the wall wakes. The browser lets go of the lock
whenever the tab is hidden, so it is asked for again each time the tab is
shown. A browser without one, or one that refuses (a low battery), simply
does not hold it.
*/
export function useWakeLock(isHeld: boolean) {
  useEffect(() => {
    if (!isHeld || !('wakeLock' in navigator)) return;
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
    const shown = () => {
      if (document.visibilityState === 'visible') void take();
    };
    void take();
    document.addEventListener('visibilitychange', shown);
    return () => {
      isDone = true;
      document.removeEventListener('visibilitychange', shown);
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
