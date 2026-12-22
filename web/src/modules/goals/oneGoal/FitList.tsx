import { Box } from '@mantine/core';
import { useLayoutEffect, useRef } from 'react';
import type { ReactNode } from 'react';
import { pick } from '@/shared/ds';
import classes from './oneGoal.module.css';

interface FitListProperties {
  /**
  What the list is, for a screen reader.
  */
  label: string;
  /**
  The rows, each an `li`.
  */
  children: ReactNode;
}

/**
A ruled list that takes the room the tile leaves and shows only the whole rows that fit in it. A row is never cut, and a taller wall shows more.
*/
export function FitList({ label, children }: FitListProperties) {
  const room = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const box = room.current;
    if (!box) return undefined;
    const fit = () => {
      const rows = [...box.querySelectorAll('li')];
      for (const row of rows) row.hidden = false;
      const limit = box.getBoundingClientRect().bottom;
      for (const row of rows) {
        if (row.getBoundingClientRect().bottom > limit) row.hidden = true;
      }
    };
    fit();
    const watcher = new ResizeObserver(fit);
    watcher.observe(box);
    return () => {
      watcher.disconnect();
    };
  });
  return (
    <Box ref={room} className={pick(classes, 'fit')}>
      <Box component="ul" className={pick(classes, 'ruled')} aria-label={label}>
        {children}
      </Box>
    </Box>
  );
}
