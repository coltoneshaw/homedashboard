import { Box } from '@mantine/core';
import { useMediaQuery, useMergedRef } from '@mantine/hooks';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import { ScrollPanel } from '../layout/ScrollPanel';
import { FIT_QUERY } from '../layout/boardFit';
import fit from '../layout/fit.module.css';
import { afterFonts } from '../layout/afterFonts';
import { useFitting } from '../layout/useFitting';
import { useFloor } from '../layout/useFloor';
import { InListItem, IsRowShort } from './inListItem';
import classes from './FitList.module.css';
import { leastPicture, planPosters } from './posterPlan';
import type { PosterPlan } from './posterPlan';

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
  Where boards fit the window, every row is drawn and the list scrolls inside
  the tile, with a More button while rows are below its edge, rather than
  ending in "+N more". Elsewhere (a phone, a tall window) it fits as any list.
  For rows the family reads through at the wall: a session's lifts, a log.
  */
  isScrolled?: boolean;
  /**
  How many more the caller holds that are not in `items` (a server that sends
  the first five of ten). They are counted in "+N more" with the rows left out,
  so the line says all that is unseen, once.
  */
  unlisted?: number;
  /**
  Takes the count of what is left out instead of a "+N more" line: rows not
  shown and `unlisted`, told each time it changes. The caller shows it where it
  fits better, such as a day's heading. Posters and `isScrolled` rows do not
  read it and keep their line.
  */
  onHidden?: (count: number) => void;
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
  The words the line always uses where the list is narrow, for one and for many; the button keeps
  `noun`.
  */
  short?: { one: string; many: string };
  /**
  Cards side by side, as many across as fit, instead of one row under another.
  */
  isCards?: boolean;
  /**
  How narrow a card may get before one fewer goes across. Wide (the default)
  suits a card of words; narrow suits a picture with a title and puts two
  across on a phone. Poster is for cards of a 2:3 picture, such as film
  posters: they fill the room, each picture as tall as its row allows and its
  width following, with "+N more" as the last cell (the card draws its picture
  in a FitPoster). Pair puts
  two across while each card has 10em and one when not, never more: for cards
  of a short name and a state, such as rooms. Half is the same at 12em.
  */
  cardWidth?: 'wide' | 'narrow' | 'poster' | 'pair' | 'half';
  /**
  Rows with no gap between them: one line of words each.
  */
  isTight?: boolean;
  /**
  Changes when what a row draws changes without its key changing (a count,
  a second line), so the fit is worked out again.
  */
  signature?: string;
  /**
  A line of its own under the last row shown and its "+N more", such as a
  list's total. The rows fit in the room it leaves. Posters do not read it.
  */
  footer?: ReactNode;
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
Rows, or cards side by side, built on useFitting: what fits whole and
"+N more" for the rest.

The rows are in a box that clips; the line is drawn after that box, outside
it, so the line itself is never cut. With room for no row the line stands
alone, and with less room than the line the tile's foot fade covers it.
*/
function RowsOrCards<Item>({
  label,
  items,
  keyOf,
  children,
  onMore,
  isSpread = false,
  unlisted = 0,
  onHidden,
  levels = 1,
  noun,
  singular,
  short,
  isCards = false,
  cardWidth = 'wide',
  isTight = false,
  signature = '',
  footer,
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
  const hidden = items.length - count + unlisted;
  const hasLine = !onHidden && hidden > 0;
  useHidden(hidden, onHidden);
  useFloor(ref, shown === null, `${keys}#${signature}`);
  return (
    <Box className={pick(classes, 'list')} mod={{ short: isShort && isTight }}>
      <Box
        ref={lists}
        role="list"
        aria-label={label}
        className={`${pick(fit, 'room')} ${pick(classes, isCards ? 'cards' : 'rows')}`}
        mod={{
          tight: isTight,
          narrow: isCards && cardWidth === 'narrow',
          pair: isCards && cardWidth === 'pair',
          half: isCards && cardWidth === 'half',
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
          count={hidden}
          noun={noun}
          total={items.length + unlisted}
          {...(singular ? { singular } : {})}
          {...(short ? { short } : {})}
          {...(onMore ? { onOpen: onMore } : {})}
        />
      ) : null}
      {footer}
    </Box>
  );
}

/**
Tells `onHidden` how many are left out, once for each new count, so a caller
that keeps the count in state does not start the fit again.
*/
function useHidden(hidden: number, onHidden: ((count: number) => void) | undefined) {
  const told = useRef<number | null>(null);
  useEffect(() => {
    if (!onHidden || told.current === hidden) return;
    told.current = hidden;
    onHidden(hidden);
  }, [hidden, onHidden]);
}

/**
How a list of posters fills its list's room. The first pass draws one card with
no picture, to measure its caption; then the plan is worked out and drawn, and
checked: a caption that wraps at the narrower width makes a card taller, and the
plan is worked out again with it. Measured again on a new size, new posters or
the real font.
*/
function usePosterPlan(signature: string, count: number) {
  const box = useRef<HTMLDivElement>(null);
  const [state, setState] = useState<{ signature: string; caption?: number; plan?: PosterPlan }>({
    signature,
  });
  const isCurrent = state.signature === signature;
  const plan = isCurrent ? state.plan : undefined;
  const known = isCurrent ? state.caption : undefined;
  useLayoutEffect(() => {
    const list = box.current;
    if (!list) return undefined;
    let size = `${String(list.clientWidth)}x${String(list.clientHeight)}`;
    const observer = new ResizeObserver(() => {
      const now = `${String(list.clientWidth)}x${String(list.clientHeight)}`;
      if (now === size) return;
      size = now;
      setState({ signature });
    });
    observer.observe(list);
    const stop = afterFonts(() => {
      setState({ signature });
    });
    return () => {
      observer.disconnect();
      stop();
    };
  }, [signature]);
  useLayoutEffect(() => {
    const list = box.current;
    if (!list) return;
    const cards = [...list.querySelectorAll<HTMLElement>(':scope > [data-poster-card]')];
    // What a card draws, not the cell it is stretched to: a caption that wrapped spills past it.
    const tallest = Math.max(0, ...cards.map((card) => card.scrollHeight));
    // Drawn: a card taller than its row has a caption that wrapped, so plan again with it.
    if (plan && tallest <= plan.rowHeight + 1) return;
    const caption = plan ? Math.max(known ?? 0, tallest - plan.posterHeight) : tallest;
    if (plan && caption <= (known ?? 0)) return;
    const style = getComputedStyle(list);
    const em = Number(style.fontSize.replace('px', '')) || 16;
    const room = {
      width: list.clientWidth,
      height: list.clientHeight,
      gap: Number(style.rowGap.replace('px', '')) || 0,
      caption,
      // Posters at least 3.7 em wide, so titles wrap on two lines and the
      // age on one, at the wall's type as at the laptop's.
      least: leastPicture(em),
    };
    setState({ signature, caption, plan: planPosters(room, count) });
  }, [count, plan, known, signature]);
  return { box, plan, isBeside: plan?.isBeside ?? false };
}

/**
Posters that fill the list's room: each takes its height from the room and its
width at 2:3, whole rows across, and "+N more" is the last cell when posters are
left out. A room for one row shows a strip of posters, never a bare count. The
card draws its picture in a FitPoster, which takes the planned height.
*/
function PosterList<Item>({
  label,
  items,
  keyOf,
  children,
  onMore,
  noun,
  singular,
  signature = '',
}: FitListProperties<Item>) {
  const keys = items.map((item) => keyOf(item)).join('|');
  const { box, plan, isBeside } = usePosterPlan(`${keys}#${signature}`, items.length);
  // Measuring: one card with no picture.
  const shown = plan ? plan.shown : Math.min(1, items.length);
  return (
    <Box className={pick(classes, 'list')}>
      <Box
        ref={box}
        role="list"
        aria-label={label}
        className={pick(classes, 'posters')}
        mod={{ beside: isBeside, planned: plan !== undefined, spread: plan?.isSpread ?? false }}
        style={{
          '--fit-poster-h': `${String(plan?.posterHeight ?? 0)}px`,
          '--fit-poster-w': `${String(((plan?.posterHeight ?? 0) * 2) / 3)}px`,
          '--fit-poster-row': plan ? `${String(plan.rowHeight)}px` : 'auto',
          '--fit-poster-columns': String(plan?.columns ?? 1),
        }}
      >
        {items.slice(0, shown).map((item) => (
          <Box key={keyOf(item)} role="listitem" miw={0} data-poster-card>
            <InListItem value>{children(item, 0)}</InListItem>
          </Box>
        ))}
        {plan?.hasMore ? (
          <Box role="listitem" className={pick(classes, 'moreCell')}>
            <MoreLine
              count={items.length - plan.shown}
              noun={noun}
              total={items.length}
              {...(singular ? { singular } : {})}
              {...(onMore ? { onOpen: onMore } : {})}
            />
          </Box>
        ) : null}
      </Box>
    </Box>
  );
}

/**
A list in a tile. It takes the room the tile has left, draws only the rows
that fit whole, and ends with "+N more" when it left any out, so no row is
ever cut at the tile's foot and nothing is left out without a word. It never
grows its tile. Posters (`cardWidth="poster"`) fill the room instead: see
PosterList.
*/
export function FitList<Item>(properties: FitListProperties<Item>) {
  const isFitted = useMediaQuery(FIT_QUERY, false, { getInitialValueInEffect: false });
  if (properties.isCards === true && properties.cardWidth === 'poster') {
    return <PosterList {...properties} />;
  }
  return isFitted && properties.isScrolled === true ? (
    <ScrolledRows {...properties} />
  ) : (
    <RowsOrCards {...properties} />
  );
}

/**
Every row, in a list that scrolls inside the tile (`isScrolled` where boards
fit the window). Rows the server held back are still counted under it.
*/
function ScrolledRows<Item>({
  label,
  items,
  keyOf,
  children,
  onMore,
  unlisted = 0,
  noun,
  singular,
  footer,
}: FitListProperties<Item>) {
  return (
    <Box className={pick(classes, 'list')}>
      <ScrollPanel label={label} isTile>
        <Box role="list" aria-label={label} className={pick(classes, 'rows')}>
          {items.map((item) => (
            <Box key={keyOf(item)} role="listitem" miw={0}>
              <InListItem value>{children(item, 0)}</InListItem>
            </Box>
          ))}
        </Box>
      </ScrollPanel>
      {unlisted > 0 ? (
        <MoreLine
          count={unlisted}
          noun={noun}
          total={items.length + unlisted}
          {...(singular ? { singular } : {})}
          {...(onMore ? { onOpen: onMore } : {})}
        />
      ) : null}
      {footer}
    </Box>
  );
}

/**
A poster's picture in a FitList of posters: as tall as the plan says, its width
at 2:3. Outside such a list it is as wide as its card.
*/
export function FitPoster({ children }: { children: ReactNode }) {
  return <Box className={pick(classes, 'poster')}>{children}</Box>;
}

/**
A card in a FitList of posters: its picture (a FitPoster) over its words, or
beside them when the list's cells are twice a picture wide or more, so a row of
few posters reaches the tile's edge and the titles have room.
*/
export function FitCard({ picture, children }: { picture: ReactNode; children: ReactNode }) {
  return (
    <Box className={pick(classes, 'card')}>
      {picture}
      <Box className={pick(classes, 'words')}>{children}</Box>
    </Box>
  );
}
