import { useCallback, useLayoutEffect, useState } from 'react';

/**
How wide a box is drawn, in pixels, and again whenever it changes. 0 until
it has been measured (and where there is no layout, as in a test). Give
`reference` to the box as its ref: if the box is swapped for another, the new
one is measured. `box` is the box now, for a caller that measures it too.
*/
export function useWidth<Element extends HTMLElement>() {
  const [box, setBox] = useState<Element | null>(null);
  const [width, setWidth] = useState(0);
  // A ref callback, so the width is read the moment a box is attached.
  const reference = useCallback((element: Element | null) => {
    setBox(element);
    if (element) setWidth(element.clientWidth);
  }, []);
  useLayoutEffect(() => {
    if (!box) return undefined;
    const observer = new ResizeObserver(() => {
      setWidth(box.clientWidth);
    });
    observer.observe(box);
    return () => {
      observer.disconnect();
    };
  }, [box]);
  return { reference, box, width };
}
