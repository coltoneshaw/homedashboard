import { useLayoutEffect, useRef, useState } from 'react';

/**
How wide a box is drawn, in pixels, and again whenever it changes. 0 until
it has been measured (and where there is no layout, as in a test).
*/
export function useWidth<Element extends HTMLElement>() {
  const reference = useRef<Element>(null);
  const [width, setWidth] = useState(0);
  useLayoutEffect(() => {
    const box = reference.current;
    if (!box) return undefined;
    setWidth(box.clientWidth);
    const observer = new ResizeObserver(() => {
      setWidth(box.clientWidth);
    });
    observer.observe(box);
    return () => {
      observer.disconnect();
    };
  }, []);
  return { reference, width };
}
