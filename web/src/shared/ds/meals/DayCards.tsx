import { Box } from '@mantine/core';
import { Children, isValidElement, useLayoutEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import fit from '../layout/fit.module.css';
import { MoreLine } from '../layout/MoreLine';
import { watchSizes } from '../layout/watchSizes';
import { useFitting } from '../layout/useFitting';
import { pageRoom, useFloor } from '../layout/useFloor';
import classes from './DayCards.module.css';

/**
Every card where the tile grows; one row of cards and the line where
something fixes its height.
*/
const DAYS_LEAST = { growing: Infinity, fixed: 1 };

/**
How much more room the page gets before the cards try their picture again.
*/
const LEAN_GROWTH = 40;

interface DayCardsProperties {
  children: ReactNode;
  /**
  In a tile whose height is fixed (a fitted board), the box draws only the
  whole cards that fit and ends with "+N more", a button that opens this:
  the whole week. Without it every card is drawn and the box is as tall as
  they are.
  */
  onMore?: () => void;
  /**
  Which card, counted from 0, is never the one left out: today's. The cards
  drawn are the ones around it, in order.
  */
  keep?: number;
  /**
  What the cards are, for a screen reader, when they fit: "The week's dinners".
  */
  label?: string;
}

/**
The box the week's day cards (MealCard) sit in. The cards fold by the width
of the box, not the window: seven across, four and three, two, one. The box
is as tall as the cards, and the cards draw at the size that width allows.
With `onMore`, a tile of fixed height shows the whole cards that fit, never
leaving out the `keep` card, and a "+N more" button to the rest.
*/
export function DayCards({ children, onMore, keep = 0, label = 'The week' }: DayCardsProperties) {
  if (onMore) {
    return (
      <FittedDays onMore={onMore} keep={keep} label={label}>
        {children}
      </FittedDays>
    );
  }
  return (
    <Box className={pick(classes, 'week')}>
      <Box className={pick(classes, 'days')}>{children}</Box>
    </Box>
  );
}

/**
The cards in a tile that may not hold them all: the fit of a list in a tile
(useFitting, useFloor), with the cards as its rows.
*/
function FittedDays({
  children,
  onMore,
  keep,
  label,
}: {
  children: ReactNode;
  onMore: () => void;
  keep: number;
  label: string;
}) {
  const cards = Children.toArray(children);
  const keys = cards.map((card) => (isValidElement(card) ? String(card.key) : '')).join('|');
  // The page's room when not one card fit with its picture: the cards then
  // leave the picture out, until the page has more room than it had.
  const [leanAt, setLeanAt] = useState<number | null>(null);
  const isLean = leanAt !== null;
  const signature = isLean ? `${keys}|lean` : keys;
  const { ref, shown, isChecked } = useFitting<HTMLDivElement>(1, signature, true, true);
  useFloor(ref, shown === null, signature, DAYS_LEAST);
  // Before the browser paints: a week with no card is never drawn.
  useLayoutEffect(() => {
    const box = ref.current;
    const page = box?.closest('[data-board]');
    if (!box || !page) return undefined;
    if (!isLean) {
      if (isChecked && shown === 0) setLeanAt(pageRoom(box));
      return undefined;
    }
    // The way back is the page's room, which the lean cards do not change: the
    // floor they keep can grow the tile, never the page.
    return watchSizes([page], () => {
      const room = pageRoom(box);
      if (room !== null && room > leanAt + LEAN_GROWTH) setLeanAt(null);
    });
  }, [ref, isChecked, shown, isLean, leanAt]);
  const count = shown ?? cards.length;
  const from = Math.max(0, keep);
  // While every card is drawn to be measured, the kept card leads, so the
  // fit and the floor are its row's: a taller row later in the week is never
  // the one measured short.
  const measured = [...cards.slice(from), ...cards.slice(0, from)];
  // Then the cards drawn run from the kept card on, starting earlier when the
  // week ends first, so the kept one is drawn whenever any card is.
  const start = Math.max(0, Math.min(from, cards.length - count));
  const drawn = shown === null ? measured : cards.slice(start, start + count);
  // Cards are left out: the box shows the cards that fit, not the floor's room for all.
  const isShort = shown !== null && shown < cards.length;
  return (
    <Box className={pick(classes, 'week')} data-fits data-lean={isLean ? '' : undefined}>
      <Box
        ref={ref}
        role="list"
        data-short={isShort ? '' : undefined}
        aria-label={label}
        className={`${pick(fit, 'room')} ${pick(classes, 'days')}`}
        // Once the fit and its "+N more" line are checked the cards may stretch to the
        // tile's rows; never while measured, so the stretch is not counted as need,
        // and never with no card drawn: an empty box would take the tile's whole
        // height and push the "7 dinners" line past its foot.
        data-fill={isChecked && drawn.length > 0 ? '' : undefined}
      >
        {drawn.map((card, at) => (
          <Box
            key={isValidElement(card) ? card.key : at}
            role="listitem"
            className={pick(classes, 'day')}
          >
            {card}
          </Box>
        ))}
      </Box>
      {count < cards.length ? (
        <MoreLine
          count={cards.length - count}
          noun="dinners"
          total={cards.length}
          onOpen={onMore}
        />
      ) : null}
    </Box>
  );
}
