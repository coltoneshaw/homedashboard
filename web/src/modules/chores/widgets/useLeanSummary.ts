import { useLayoutEffect, useRef, useState } from 'react';
import type { RefObject } from 'react';

/**
Whether a tile's extras should give way to its jobs. The jobs come first: when
the list shows fewer jobs than there are, the extras are dropped so the room
goes to the jobs. A new window size starts again with the extras drawn. A first version: once lean
it stays lean until the window resizes (a board resize or Arrange change does not
bring the extras back), and a tile that would lose rows even without the extras
drops them for no gain.
*/
export function useLeanSummary(jobs: number): {
  reference: RefObject<HTMLDivElement | null>;
  isLean: boolean;
} {
  const reference = useRef<HTMLDivElement>(null);
  const [isLean, setLean] = useState(false);
  useLayoutEffect(() => {
    const box = reference.current;
    if (!box) return;
    const check = () => {
      const list = box.querySelector('[role="list"]');
      if (list && list.children.length < jobs) setLean(true);
    };
    const watch = new MutationObserver(check);
    watch.observe(box, { childList: true, subtree: true });
    const reset = () => {
      setLean(false);
    };
    window.addEventListener('resize', reset);
    check();
    return () => {
      watch.disconnect();
      window.removeEventListener('resize', reset);
    };
  }, [jobs, isLean]);
  return { reference, isLean };
}
