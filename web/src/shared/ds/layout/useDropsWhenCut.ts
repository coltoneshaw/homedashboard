import { useLayoutEffect, useRef, useState } from 'react';

/**
How far a column has to give to fit its tile, step by step. The column (`ref`)
fills its tile and is not clipped, so what does not fit makes it scroll taller
than it is. Each time it does, `level` goes up by one, to at most `steps`, and
the caller gives something up whole (drops a button, steps a name down a size):
never a line cut. When the column changes size or `signature` changes, it
starts again at level 0.

A column as tall as what it holds (a phone) never overflows, so it stays at 0.
*/
export function useDropsWhenCut<Element extends HTMLElement>(signature: string, steps: number) {
  const reference = useRef<Element>(null);
  const [state, setState] = useState({ signature, level: 0, tries: 0 });
  const level = state.signature === signature ? state.level : 0;
  useLayoutEffect(() => {
    const column = reference.current;
    if (!column) return undefined;
    const observer = new ResizeObserver(() => {
      setState((was) => ({ signature, level: 0, tries: was.tries + 1 }));
    });
    observer.observe(column);
    return () => {
      observer.disconnect();
    };
  }, [signature]);
  useLayoutEffect(() => {
    const column = reference.current;
    if (!column || level >= steps) return;
    if (column.scrollHeight > column.clientHeight + 1) {
      setState((was) => ({ ...was, signature, level: level + 1 }));
    }
  }, [level, signature, steps, state.tries]);
  return { ref: reference, level };
}
