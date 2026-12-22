import { useEffect, useState } from 'react';

const SECOND = 1000;

/**
This screen's own clock in milliseconds, moving on by the second. For the
one place that has no household to ask: a browser that is not enrolled has
no server clock in its hands, only a code that runs out. Everything else
uses `useNow`.
*/
export function useClock(): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => {
      setNow(Date.now());
    }, SECOND);
    return () => {
      clearInterval(timer);
    };
  }, []);
  return now;
}
