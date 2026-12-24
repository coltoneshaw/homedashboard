import { useEffect, useRef, useState } from 'react';
import type { RefObject } from 'react';

/**
Whether an element is on screen: inside the window and not scrolled out of
the board's room, which is how a tile on another page of the dots reads.
Where the browser cannot say (no IntersectionObserver) it is taken as on
screen.
*/
export function useOnScreen<Element extends HTMLElement>(): {
  reference: RefObject<Element | null>;
  isOnScreen: boolean;
} {
  const reference = useRef<Element | null>(null);
  const [isOnScreen, setIsOnScreen] = useState(true);
  useEffect(() => {
    const element = reference.current;
    if (!element || !('IntersectionObserver' in globalThis)) return undefined;
    const observer = new IntersectionObserver((entries) => {
      const last = entries.at(-1);
      if (last) setIsOnScreen(last.isIntersecting);
    });
    observer.observe(element);
    return () => {
      observer.disconnect();
    };
  }, []);
  return { reference, isOnScreen };
}
