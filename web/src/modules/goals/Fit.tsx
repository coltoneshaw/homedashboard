import { Box } from '@mantine/core';
import { useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { pick } from '@/shared/ds';
import classes from './Fit.module.css';

/**
How much more the box asks for to learn whether its tile grows.
*/
const TRY = 10_000;

/**
Whether the tile grows with what is in it (a phone's one column, a scrolling
page): the box asks for far more height and the tile takes all of it. Tried
and put back in one layout pass, so nothing is drawn.
*/
function isGrowing(box: HTMLElement): boolean {
  const tile = box.closest('[data-tile]') ?? box.parentElement ?? box;
  const before = tile.getBoundingClientRect().height;
  box.style.setProperty('min-height', `${String(box.clientHeight + TRY)}px`);
  const after = tile.getBoundingClientRect().height;
  box.style.removeProperty('min-height');
  return after - before >= TRY - 1;
}

interface FitProperties {
  /**
  How much there is to show: the level the tile starts at.
  */
  max: number;
  /**
  Draws the tile for a level. Each level below `max` shows less; level 0 is the least.
  */
  children: (level: number) => ReactNode;
}

/**
Draws what a tile has to say at the most it can, and steps down a level at a time
until all of it fits the tile's height. It starts again when the tile is resized.
A level shows whole parts, so no word is ever cut off. Where the tile grows with
what is in it, it shows the most and lets the tile grow to hold it, lists' floors
included.
*/
export function Fit({ max, children }: FitProperties) {
  const root = useRef<HTMLDivElement>(null);
  const [level, setLevel] = useState(max);
  const [seen, setSeen] = useState(max);
  // A new size is checked again even when the level is already the most.
  const [pass, setPass] = useState(0);
  if (seen !== max) {
    setSeen(max);
    setLevel(max);
  }

  useLayoutEffect(() => {
    const element = root.current;
    const wasGrowing = element?.dataset['grows'] !== undefined;
    if (element) delete element.dataset['grows'];
    const canGrow = element !== null && isGrowing(element);
    if (element && canGrow) {
      element.dataset['grows'] = '';
      // Lists inside measured before this mark: draw the most again so they
      // measure their floors in a tile that grows.
      if (!wasGrowing) {
        setLevel(max);
        setPass((count) => count + 1);
      }
      return;
    }
    // One pixel of slack: that much over is rounding (a line's glyphs against
    // its box), and a cut line is more. A list left with no row at all (only
    // its "+N more") is too little room as well. It only steps down, so it
    // cannot flip.
    // The boxes as well: scrollHeight is a whole pixel, and a part 1.2 px past
    // the foot is cut all the same.
    const drawn = element?.firstElementChild;
    const isOver =
      element !== null &&
      (element.scrollHeight > element.clientHeight + 1 ||
        (drawn instanceof HTMLElement &&
          drawn.getBoundingClientRect().bottom > element.getBoundingClientRect().bottom + 1));
    const isListEmpty = element?.querySelector('[role="list"]:empty') !== null;
    if (element && level > 0 && (isOver || isListEmpty)) {
      setLevel(level - 1);
    }
  }, [level, children, pass, max]);

  useLayoutEffect(() => {
    const element = root.current;
    if (!element) return undefined;
    let last = `${element.clientWidth}x${element.clientHeight}`;
    const watch = new ResizeObserver(() => {
      const now = `${element.clientWidth}x${element.clientHeight}`;
      if (now === last) return;
      last = now;
      setLevel(max);
      setPass((count) => count + 1);
    });
    watch.observe(element);
    // A list inside settles after this draws: look again when it changes.
    const parts = new MutationObserver(() => {
      setPass((count) => count + 1);
    });
    parts.observe(element, { childList: true, subtree: true });
    return () => {
      watch.disconnect();
      parts.disconnect();
    };
  }, [max]);

  return (
    <Box ref={root} className={pick(classes, 'fit')}>
      {children(level)}
    </Box>
  );
}
