import { useCallback, useLayoutEffect, useRef, useState } from 'react';

/**
The width of a box, read before the first paint and kept up to date as the
box is resized. Nothing waits on the observer: the first width is read in a
layout effect, so there is never an unmeasured frame to hide.
*/
export function useBoxWidth(): {
  ref: (element: HTMLDivElement | null) => void;
  width: number;
} {
  const [width, setWidth] = useState(0);
  const box = useRef<HTMLDivElement | null>(null);
  const reference = useCallback((element: HTMLDivElement | null) => {
    box.current = element;
  }, []);
  useLayoutEffect(() => {
    const element = box.current;
    if (!element) return undefined;
    setWidth(element.getBoundingClientRect().width);
    if (typeof ResizeObserver === 'undefined') return undefined;
    const observer = new ResizeObserver(() => {
      setWidth(element.getBoundingClientRect().width);
    });
    observer.observe(element);
    return () => {
      observer.disconnect();
    };
  }, []);
  return { ref: reference, width };
}
