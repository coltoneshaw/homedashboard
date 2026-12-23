import { Box } from '@mantine/core';
import { useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { pick } from '@/shared/ds';
import classes from './Fit.module.css';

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
A level shows whole parts, so no word is ever cut off.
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
    // No slack: a pixel over is a cut line. A list left with no row at all
    // (only its "+N more") is too little room as well. It only steps down,
    // so it cannot flip.
    const isOver = element !== null && element.scrollHeight > element.clientHeight;
    const isListEmpty = element?.querySelector('[role="list"]:empty') !== null;
    if (element && level > 0 && (isOver || isListEmpty)) {
      setLevel(level - 1);
    }
  }, [level, children, pass]);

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
