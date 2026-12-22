import { useEffect, useState } from 'react';

/**
The wall's own clock in milliseconds, moving every second while `isOn`.
Timers count in elapsed time, which the screen's clock is good for.
*/
export function useTick(isOn = true, every = 1000): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (!isOn) return;
    const timer = setInterval(() => {
      setNow(Date.now());
    }, every);
    return () => {
      clearInterval(timer);
    };
  }, [isOn, every]);
  return now;
}
