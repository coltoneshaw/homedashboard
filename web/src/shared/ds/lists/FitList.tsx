import { Box } from '@mantine/core';
import { useLayoutEffect, useRef } from 'react';
import type { ReactNode, RefObject } from 'react';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import fit from '../layout/fit.module.css';
import { useFitting } from '../layout/useFitting';
import classes from './FitList.module.css';

/**
Whether the box sits where its height comes from what is in it: a board whose
rows are as tall as their tiles (a phone's one column, a scrolling page) or
no board at all. A board that fixes its rows' height says so in its grid.
*/
function isContentSized(box: HTMLElement): boolean {
  for (let child: HTMLElement = box; child.parentElement; child = child.parentElement) {
    const holder = getComputedStyle(child.parentElement);
    if (holder.display !== 'grid' && holder.display !== 'inline-grid') continue;
    const rows = holder.gridAutoRows;
    return rows === 'auto' || /min-content|max-content|fit-content/.test(rows);
  }
  return true;
}

/**
The least rows a list shows: three where the tile grows to hold them, one
where the board fixes the tile's height (all when there are fewer).
*/
const LEAST_GROWING = 3;
const LEAST_FIXED = 1;

/**
Keeps the height of the list's first rows, measured while every row is drawn,
so it never shows fewer than its least: in a tile that grows, the tile grows
to hold them. Set on the two boxes the list owns, after each draw.
*/
function useFloor(
  reference: RefObject<HTMLElement | null>,
  isAllDrawn: boolean,
  signature: string,
) {
  const floor = useRef({ signature: '', rows: 0, hasMore: false });
  useLayoutEffect(() => {
    const box = reference.current;
    const list = box?.parentElement;
    if (!box || !list) return;
    if (isAllDrawn) {
      const least = isContentSized(box) ? LEAST_GROWING : LEAST_FIXED;
      const drawn = [...box.children];
      const last = drawn.slice(0, least).at(-1);
      const top = box.getBoundingClientRect().top;
      const rows = last ? last.getBoundingClientRect().bottom - top : 0;
      // Cards side by side: a row of the floor can hold more than one.
      const within = drawn.filter((row) => row.getBoundingClientRect().bottom - top <= rows + 1);
      floor.current = { signature, rows, hasMore: within.length < drawn.length };
    }
    const isCurrent = floor.current.signature === signature;
    const rows = isCurrent ? floor.current.rows : 0;
    // Room for the line is kept whenever the floor cannot hold every row, so
    // the line never has to take a row back.
    const hasLine = isCurrent && floor.current.hasMore;
    const height = `${String(rows)}px`;
    if (rows > 0) {
      box.style.setProperty('min-height', height);
      // The line under the rows is a finger tall at most.
      list.style.setProperty(
        'min-height',
        hasLine ? `calc(${height} + var(--mantine-spacing-xs) + var(--wall-touch))` : height,
      );
    } else {
      box.style.removeProperty('min-height');
      list.style.removeProperty('min-height');
    }
  }, [reference, isAllDrawn, signature]);
}

interface FitListProperties<Item> {
  /**
  What the list is, for a screen reader: "Rewards".
  */
  label: string;
  items: readonly Item[];
  keyOf: (item: Item) => string;
  /**
  One row (or one card).
  */
  children: (item: Item) => ReactNode;
  /**
  Opens what holds every row: the tile's sheet or its full list. Without it
  "+N more" only says how many were left out.
  */
  onMore?: () => void;
  /**
  What the rows are, in the plural: "rewards". "+N more" then says what it
  opens, and with no row shown the line reads "6 rewards".
  */
  noun: string;
  /**
  Cards side by side, as many across as fit, instead of one row under another.
  */
  isCards?: boolean;
  /**
  How narrow a card may get before one fewer goes across. Wide (the default)
  suits a card of words; narrow suits a picture with a title, such as a
  poster, and puts two across on a phone.
  */
  cardWidth?: 'wide' | 'narrow';
  /**
  Rows with no gap between them: one line of words each.
  */
  isTight?: boolean;
  /**
  Changes when what a row draws changes without its key changing (a count,
  a second line), so the fit is worked out again.
  */
  signature?: string;
}

/**
A list in a tile. It takes the room the tile has left, draws only the rows
that fit whole, and ends with "+N more" when it left any out, so no row is
ever cut at the tile's foot and nothing is left out without a word. It never
grows its tile. Built on useFitting: every list in a tile goes through it.

The rows are in a box that clips; the line is drawn after that box, outside
it, so the line itself is never cut. With room for no row the line stands
alone, and with less room than the line the tile's foot fade covers it.
*/
export function FitList<Item>({
  label,
  items,
  keyOf,
  children,
  onMore,
  noun,
  isCards = false,
  cardWidth = 'wide',
  isTight = false,
  signature = '',
}: FitListProperties<Item>) {
  const keys = items.map((item) => keyOf(item)).join('|');
  const { ref, shown } = useFitting<HTMLDivElement>(1, `${keys}#${signature}`, true, true);
  const count = shown ?? items.length;
  const hasLine = count < items.length;
  useFloor(ref, shown === null, `${keys}#${signature}`);
  return (
    <Box className={pick(classes, 'list')}>
      <Box
        ref={ref}
        role="list"
        aria-label={label}
        className={`${pick(fit, 'room')} ${pick(classes, isCards ? 'cards' : 'rows')}`}
        mod={{ tight: isTight, narrow: isCards && cardWidth === 'narrow' }}
      >
        {items.slice(0, count).map((item) => (
          <Box key={keyOf(item)} role="listitem" miw={0}>
            {children(item)}
          </Box>
        ))}
      </Box>
      {hasLine ? (
        <MoreLine
          count={items.length - count}
          noun={noun}
          total={items.length}
          {...(onMore ? { onOpen: onMore } : {})}
        />
      ) : null}
    </Box>
  );
}
