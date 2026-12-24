import { useLayoutEffect, useRef, useState } from 'react';

/**
Says whether a part of a column that the column's own tile cannot always hold
is drawn. The column (`ref`) fills its tile and is not clipped, so a part that
does not fit makes it scroll taller than it is. Then `isShown` is false and the
part is left out whole, never cut; the lines above it that can give way (a
useFitting list) have already given what they could. When the column changes
size or `signature` changes, the part is tried again.

A column that is as tall as what it holds (a phone) never overflows, so it
always shows the part.
*/
export function useDropsWhenCut<Element extends HTMLElement>(signature: string) {
  const reference = useRef<Element>(null);
  const [state, setState] = useState({ signature, isShown: true });
  const isShown = state.signature === signature ? state.isShown : true;
  useLayoutEffect(() => {
    const column = reference.current;
    if (!column) return undefined;
    const observer = new ResizeObserver(() => {
      setState((was) =>
        was.signature === signature && was.isShown ? was : { signature, isShown: true },
      );
    });
    observer.observe(column);
    return () => {
      observer.disconnect();
    };
  }, [signature]);
  useLayoutEffect(() => {
    const column = reference.current;
    if (!column || !isShown) return;
    if (column.scrollHeight > column.clientHeight + 1) setState({ signature, isShown: false });
  });
  return { ref: reference, isShown };
}
