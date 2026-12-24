import { Box } from '@mantine/core';
import { useLayoutEffect, useRef } from 'react';
import type { ReactNode, RefObject } from 'react';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import fit from '../layout/fit.module.css';
import { useFitting } from '../layout/useFitting';
import { InListItem } from './inListItem';
import classes from './FitList.module.css';

/**
The least rows a list shows: three where the tile grows to hold them, one
where something fixes the tile's height (all when there are fewer).
*/
const LEAST_GROWING = 3;
const LEAST_FIXED = 1;

/**
How much more the list asks for to learn whether its tile grows.
*/
const TRY = 10_000;

const pixels = (value: string) => Number(value.replace('px', '')) || 0;

/**
Whether the tile grows with what is in it: the list asks for far more room
than it has and is given all of it. A row that stretches only so far (a
fitted board) does not count. Tried and put back in one layout pass, so
nothing is drawn.
*/
function isGrowing(list: HTMLElement, room: number): boolean {
  const holder = list.closest('[data-tile]') ?? list.parentElement ?? list;
  const before = holder.getBoundingClientRect().height;
  list.style.setProperty('min-height', `${String(room + TRY)}px`);
  const after = holder.getBoundingClientRect().height;
  list.style.removeProperty('min-height');
  return after - before >= TRY - 1;
}

/**
How tall the "+N more" line is: a finger.
*/
function lineHeight(list: HTMLElement): number {
  const probe = document.createElement('div');
  probe.style.setProperty('height', 'var(--wall-touch)');
  probe.style.setProperty('flex', 'none');
  list.append(probe);
  const height = probe.getBoundingClientRect().height;
  probe.remove();
  return height;
}

/**
Keeps the height of the list's first rows, measured while every row is
drawn, so it never shows fewer than its least: in a tile that grows, the
tile grows to hold three. Where something fixes the tile's height the floor
is one row and its line, and none when the room cannot hold them: then the
list shows no row and the layout report says so. Set on the two boxes the
list owns, after each draw.
*/
function useFloor(
  reference: RefObject<HTMLElement | null>,
  isAllDrawn: boolean,
  signature: string,
) {
  const floor = useRef({ signature: '', rows: 0, line: 0 });
  useLayoutEffect(() => {
    const box = reference.current;
    const list = box?.parentElement;
    if (!box || !list) return;
    if (isAllDrawn) {
      box.style.removeProperty('min-height');
      list.style.removeProperty('min-height');
      const room = list.getBoundingClientRect().height;
      const canGrow = isGrowing(list, room);
      const drawn = [...box.children];
      const top = box.getBoundingClientRect().top;
      const last = drawn.slice(0, canGrow ? LEAST_GROWING : LEAST_FIXED).at(-1);
      const rows = last ? last.getBoundingClientRect().bottom - top : 0;
      // Cards side by side: a row of the floor can hold more than one.
      const within = drawn.filter((row) => row.getBoundingClientRect().bottom - top <= rows + 1);
      // Room for the line is kept whenever the floor cannot hold every row,
      // so the line never has to take a row back.
      const line =
        within.length < drawn.length ? pixels(getComputedStyle(list).rowGap) + lineHeight(list) : 0;
      const isRoomy = canGrow || rows + line <= room + 1;
      floor.current = isRoomy ? { signature, rows, line } : { signature, rows: 0, line: 0 };
    }
    const { rows, line } =
      floor.current.signature === signature ? floor.current : { rows: 0, line: 0 };
    if (rows > 0) {
      box.style.setProperty('min-height', `${String(rows)}px`);
      list.style.setProperty('min-height', `${String(rows + line)}px`);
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
  suits a card of words; narrow suits a picture with a title and puts two
  across on a phone. Poster is for cards of a fixed picture shape, such as film
  posters: each card is 9 to 12em wide, packed from the left and never
  stretched across the row, so a few cards do not grow huge. Use it instead of
  narrow when the card is a picture whose height follows its width.
  */
  cardWidth?: 'wide' | 'narrow' | 'poster';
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
        mod={{
          tight: isTight,
          narrow: isCards && cardWidth === 'narrow',
          poster: isCards && cardWidth === 'poster',
        }}
      >
        {items.slice(0, count).map((item) => (
          <Box key={keyOf(item)} role="listitem" miw={0}>
            <InListItem value>{children(item)}</InListItem>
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
