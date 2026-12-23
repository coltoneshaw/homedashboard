import { Box } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import fit from '../layout/fit.module.css';
import { useFitting } from '../layout/useFitting';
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
  Cards side by side, as many across as fit, instead of one row under another.
  */
  isCards?: boolean;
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
*/
export function FitList<Item>({
  label,
  items,
  keyOf,
  children,
  onMore,
  isCards = false,
  isTight = false,
  signature = '',
}: FitListProperties<Item>) {
  const keys = items.map((item) => keyOf(item)).join('|');
  const { ref, shown } = useFitting<HTMLDivElement>(1, `${keys}#${signature}`, true, 0);
  const count = shown ?? items.length;
  return (
    <Box
      ref={ref}
      role="list"
      aria-label={label}
      className={`${pick(fit, 'room')} ${pick(classes, isCards ? 'cards' : 'rows')}`}
      mod={{ tight: isTight }}
    >
      {items.slice(0, count).map((item) => (
        <Box key={keyOf(item)} role="listitem" miw={0}>
          {children(item)}
        </Box>
      ))}
      {count < items.length ? (
        <MoreLine count={items.length - count} {...(onMore ? { onOpen: onMore } : {})} />
      ) : null}
    </Box>
  );
}
