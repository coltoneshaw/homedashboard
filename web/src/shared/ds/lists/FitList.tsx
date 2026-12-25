import { Box } from '@mantine/core';
import { useMergedRef } from '@mantine/hooks';
import { useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import fit from '../layout/fit.module.css';
import { useFitting } from '../layout/useFitting';
import { useFloor } from '../layout/useFloor';
import { InListItem, IsRowShort } from './inListItem';
import classes from './FitList.module.css';

interface FitListProperties<Item> {
  /**
  What the list is, for a screen reader: "Rewards".
  */
  label: string;
  items: readonly Item[];
  keyOf: (item: Item) => string;
  /**
  One row (or one card), drawn at `level`: 0 is the roomiest, each level after
  it denser. With one level it is always 0.
  */
  children: (item: Item, level: number) => ReactNode;
  /**
  How many ways a row can be drawn, roomiest first. A list that does not show
  every row at one level is drawn at the next before a row is left out, so a
  tile shows its rows compact (a title and a cost, no detail) rather than fewer.
  */
  levels?: number;
  /**
  Opens what holds every row: the tile's sheet or its full list. Without it
  "+N more" only says how many were left out.
  */
  onMore?: () => void;
  /**
  Spreads the rows shown over the room the list has, so the last one ends where
  the room does and no band is left under it.
  */
  isSpread?: boolean;
  /**
  How many more the caller holds that are not in `items` (a server that sends
  the first five of ten). They are counted in "+N more" with the rows left out,
  so the line says all that is unseen, once.
  */
  unlisted?: number;
  /**
  What the rows are, in the plural: "rewards". "+N more" then says what it
  opens, and with no row shown the line reads "6 rewards".
  */
  noun: string;
  /**
  The noun for one row: "reward" beside "rewards". With a single row left out,
  the line reads "1 reward" rather than "1 rewards".
  */
  singular?: string;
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
  narrow when the card is a picture whose height follows its width. Pair puts
  two across while each card has 10em and one when not, never more: for cards
  of a short name and a state, such as rooms.
  */
  cardWidth?: 'wide' | 'narrow' | 'poster' | 'pair';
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
With room for no row whole, whether the first row fits shortened (its label
on two lines): tried for what is drawn and the room it has, kept while it
fits, and given up for the count alone when it does not.
*/
function useShortFirst(signature: string, isEmpty: boolean) {
  const shortBox = useRef<HTMLDivElement>(null);
  const [tried, setTried] = useState<{ signature: string; fits?: boolean }>({ signature });
  // Kept only while the list has room for none whole: when it measures again
  // and comes back to none, it tries again.
  if (!isEmpty && tried.fits !== undefined) setTried({ signature });
  const state = tried.signature === signature ? tried : { signature };
  const isTrying = isEmpty && state.fits === undefined;
  useLayoutEffect(() => {
    const box = shortBox.current;
    const first = box?.firstElementChild;
    if (!isTrying || !box || !first) return;
    const bottom = first.getBoundingClientRect().bottom - box.getBoundingClientRect().top;
    // The row whole in its box, and the line whole under it in the list's room:
    // a row that cannot shorten (a card) is never shown with its line cut.
    const room = box.parentElement;
    const isLineWhole = !room || room.scrollHeight <= room.clientHeight + 1;
    setTried({
      signature,
      fits: box.clientHeight > 0 && bottom <= box.clientHeight + 1 && isLineWhole,
    });
  }, [isTrying, signature]);
  // The room is tried again whenever the list's room changes height: a try
  // made while the board was still settling is never kept.
  useLayoutEffect(() => {
    const room = shortBox.current?.parentElement;
    if (!room) return undefined;
    let height = room.clientHeight;
    const observer = new ResizeObserver(() => {
      if (room.clientHeight === height) return;
      height = room.clientHeight;
      setTried({ signature });
    });
    observer.observe(room);
    return () => {
      observer.disconnect();
    };
  }, [signature]);
  return { shortBox, isShort: isEmpty && state.fits !== false };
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
  isSpread = false,
  unlisted = 0,
  levels = 1,
  noun,
  singular,
  isCards = false,
  cardWidth = 'wide',
  isTight = false,
  signature = '',
}: FitListProperties<Item>) {
  const keys = items.map((item) => keyOf(item)).join('|');
  const { ref, level, shown } = useFitting<HTMLDivElement>(
    levels,
    `${keys}#${signature}`,
    true,
    true,
  );
  const { shortBox, isShort } = useShortFirst(
    `${keys}#${signature}`,
    shown === 0 && items.length > 0,
  );
  const lists = useMergedRef(ref, shortBox);
  const count = isShort ? 1 : (shown ?? items.length);
  const hasLine = count < items.length || unlisted > 0;
  useFloor(ref, shown === null, `${keys}#${signature}`);
  return (
    <Box className={pick(classes, 'list')}>
      <Box
        ref={lists}
        role="list"
        aria-label={label}
        className={`${pick(fit, 'room')} ${pick(classes, isCards ? 'cards' : 'rows')}`}
        mod={{
          tight: isTight,
          narrow: isCards && cardWidth === 'narrow',
          poster: isCards && cardWidth === 'poster',
          pair: isCards && cardWidth === 'pair',
          spread: isSpread,
        }}
      >
        {items.slice(0, count).map((item) => (
          <Box key={keyOf(item)} role="listitem" miw={0}>
            <InListItem value>
              <IsRowShort value={isShort}>{children(item, level)}</IsRowShort>
            </InListItem>
          </Box>
        ))}
      </Box>
      {hasLine ? (
        <MoreLine
          count={items.length - count + unlisted}
          noun={noun}
          total={items.length + unlisted}
          {...(singular ? { singular } : {})}
          {...(onMore ? { onOpen: onMore } : {})}
        />
      ) : null}
    </Box>
  );
}
