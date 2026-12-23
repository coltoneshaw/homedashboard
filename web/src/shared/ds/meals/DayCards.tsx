import { Box } from '@mantine/core';
import { useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode, RefObject } from 'react';
import { pick } from '../internal/pick';
import { px } from '../layout/boardFit';
import classes from './DayCards.module.css';
import cards from './MealCard.module.css';

/**
The smallest a card's picture is drawn, in rem: under it the art is a dot.
*/
const LEAST_ART = 3;

/**
Whether every card's picture has room to be drawn a real size. The cards
decide together: one too short and none draws its art, so a row never has
some cards with pictures and some without. Hiding the art leaves each
picture's room as it was, so the answer does not flip back.
*/
function useIsArtFitting(week: RefObject<HTMLDivElement | null>): boolean {
  const [isFitting, setIsFitting] = useState(true);
  useLayoutEffect(() => {
    const box = week.current;
    if (!box) return undefined;
    const read = () => {
      // Only on a board fitted to its window is the picture's room set by the row.
      if (!box.closest('[data-fitted]')) {
        setIsFitting(true);
        return;
      }
      const rem = px(getComputedStyle(document.documentElement).fontSize) || 16;
      const rooms = [...box.querySelectorAll<HTMLElement>(`.${pick(cards, 'picture')}`)]
        .map((picture) => picture.clientHeight)
        .filter((height) => height > 0);
      setIsFitting(rooms.every((height) => height >= LEAST_ART * rem));
    };
    read();
    const observer = new ResizeObserver(read);
    observer.observe(box);
    for (const picture of box.querySelectorAll(`.${pick(cards, 'picture')}`)) {
      observer.observe(picture);
    }
    return () => {
      observer.disconnect();
    };
  }, [week]);
  return isFitting;
}

/**
The box the week's day cards (MealCard) sit in. The cards fold by the width
of the box, not the window: seven across, four and three, two, one. The box
is as tall as the cards, and the cards draw at the size that width allows.
*/
export function DayCards({ children }: { children: ReactNode }) {
  const week = useRef<HTMLDivElement>(null);
  const isArtShown = useIsArtFitting(week);
  return (
    <Box ref={week} className={pick(classes, 'week')} mod={{ art: isArtShown ? 'shown' : 'none' }}>
      <Box className={pick(classes, 'days')}>{children}</Box>
    </Box>
  );
}
