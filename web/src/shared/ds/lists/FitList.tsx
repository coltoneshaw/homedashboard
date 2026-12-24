import { Box } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import fit from '../layout/fit.module.css';
import { useFitting } from '../layout/useFitting';
import { useFloor } from '../layout/useFloor';
import { InListItem } from './inListItem';
import classes from './FitList.module.css';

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
  singular,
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
          pair: isCards && cardWidth === 'pair',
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
          {...(singular ? { singular } : {})}
          {...(onMore ? { onOpen: onMore } : {})}
        />
      ) : null}
    </Box>
  );
}
