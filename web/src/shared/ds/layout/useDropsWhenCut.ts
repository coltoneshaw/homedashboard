import { useLayoutEffect, useRef, useState } from 'react';
import { measureAfter } from './measureQueue';
import { afterFonts } from './afterFonts';

/**
How far a column has to give to fit its tile, step by step. The column (`ref`)
fills its tile and is not clipped, so what does not fit makes it scroll taller
than it is. Each time it does, `level` goes up by one, to at most `steps`, and
the caller gives something up whole (drops a button, steps a name down a size):
never a line cut. Before paint, so nothing flickers. With no layout to measure
it stays at 0 and shows everything.

It starts again at level 0 when the column changes size, when `signature`
changes (put in it whatever the column draws that can change its height: a
text, a count, a row that comes and goes) and when the page's fonts arrive.

It settles only because the column's height does not depend on what it holds:
the tile gives it a height, so giving something up does not resize the column
and does not start it again. A column that grows with its content (a phone)
never overflows and stays at 0. Past `steps` it leaves the overflow as it is.

It differs from `useFitting`, which fits a list of like rows and leaves out the
last ones; this gives up named parts of a column whose height is fixed, in an
order the caller chooses.
*/
export function useDropsWhenCut<Element extends HTMLElement>(signature: string, steps: number) {
  const reference = useRef<Element>(null);
  const [state, setState] = useState({ signature, level: 0, tries: 0 });
  const level = state.signature === signature ? state.level : 0;
  useLayoutEffect(() => {
    const column = reference.current;
    if (!column) return undefined;
    const again = () => {
      setState((was) => ({ signature, level: 0, tries: was.tries + 1 }));
    };
    const observer = new ResizeObserver(again);
    observer.observe(column);
    const stop = afterFonts(again);
    return () => {
      observer.disconnect();
      stop();
    };
  }, [signature]);
  useLayoutEffect(() => {
    const column = reference.current;
    if (!column || level >= steps) return undefined;
    let isStopped = false;
    // Read with the other measurers after the commit (measureAfter), then written.
    measureAfter(() => {
      if (isStopped || column.scrollHeight <= column.clientHeight + 1) return undefined;
      return () => {
        if (!isStopped) setState((was) => ({ ...was, signature, level: level + 1 }));
      };
    });
    return () => {
      isStopped = true;
    };
  }, [level, signature, steps, state.tries]);
  return { ref: reference, level };
}
