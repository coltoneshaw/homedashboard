import { Box, SimpleGrid } from '@mantine/core';
import type { SimpleGridProps } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import { Children, isValidElement, useLayoutEffect, useRef, useState } from 'react';
import type { Dispatch, ReactNode, RefObject, SetStateAction } from 'react';
import { pick } from '../internal/pick';
import {
  claimRows,
  FIT_QUERY,
  hasFreeCell,
  hasHoles,
  mostRows,
  pagedRows,
  rowEnds,
  pagesOf,
  planBoard,
  px,
  grownRows,
  rowsFor,
  rowsShown,
} from './boardFit';
import type { Offer, Plan, Room, Shape } from './boardFit';
import { FittedSizeContext, TilePlaceContext } from './fittedSize';
import { placedTiles } from './placedTiles';
import classes from './TileGrid.module.css';
import { useGrowing } from './useGrowing';
import type { Grown } from './useGrowing';
import { tileSpan } from './tileSize';
import type { TileSize } from './tileSize';

/**
How wide a square cell is where the tiles were drawn: the wall, six across.
A cell of another width shows its tile that much bigger or smaller.
*/
const DRAWN_CELL = 300;

interface TileGridProperties {
  /**
  With `most`: the board fits its window. On a window wider than tall its
  rows share the room between the header and the dock, down to
  --wall-row-least, and below that it scrolls a whole row at a time and rests
  only on whole tiles. Left out, the board is as tall as its rows and the page
  scrolls.
  */
  fits?: boolean;
  /**
  The board is being arranged: a held tile scrolls it, so it does not snap to rows.
  */
  isArranging?: boolean;
  /**
  How many cells across, by screen width. The wall default is four.
  */
  columns?: SimpleGridProps['cols'];
  /**
  content: rows are as tall as what is in them. fixed: every row is one
  unit tall, so a tile's size alone decides how big it is and its content
  scales to fit. fit: the rows share whatever height the screen has left, for
  a screen that never scrolls.
  */
  rows?: 'content' | 'fixed' | 'fit';
  /**
  In place of `columns`: the grid counts its columns from its own width,
  as many cells at least a narrow cell wide as fit, and never more than
  this many. A slightly narrower window then loses a column, not the
  layout, and the grid follows the box it is in, not the screen.
  */
  most?: 1 | 2 | 3 | 4 | 5 | 6;
  /**
  A grid of squares in place of `rows`: this many across and this many down
  fill what room the screen has, each cell as big a square as lets them all
  show, and every tile is drawn bigger or smaller to suit its cell. More
  rows than `down` scroll. A phone, where tiles stack, uses `columns` and
  draws tiles as they are.
  */
  squares?: { across: number; down: number };
  /**
  With `most`: the shape of every tile in it, in order, so the grid can count
  its rows and fit them to the window.
  */
  sizes?: readonly TileSize[];
  /**
  With `sizes`: every size each tile offers, by the same places. A board
  that does not fit on one page then steps a tile down, or draws a later
  tile first, so that no page but the last keeps an empty cell a later tile
  could fill, and the last page does not hold one tile alone (planBoard).
  */
  offers?: readonly Offer[];
  /**
  With `most`, on a window the board fits: one cell after the tiles (the
  picked tile's "Move here"), shown only where a cell is free in the rows the
  tiles take, so it never adds a row of its own. A grid that is not fitted
  cannot tell, so it draws none.
  */
  spare?: ReactNode;
  /**
  With `sizes`: which tiles begin a row, by the same places. A fitted board
  packs each stretch on its own (packPlaces).
  */
  starts?: readonly boolean[];
  /**
  Drawn in the room left at the end of each stretch (rowEnds), on a fitted
  board: what arranging shows where a row ends early.
  */
  rowEnd?: ReactNode;
  /**
  With `fits`: what sits at the right edge of a board that does not fit, given
  its room (the part that moves) and how many pages it has: the board's page
  dots. The rows are worked out beside it, so it never covers a tile.
  */
  pager?: (room: RefObject<HTMLDivElement | null>, pages: number) => ReactNode;
  children: ReactNode;
}

/**
What a board's room measures on a window it fits into: the height between
the header and the dock, how many columns its CSS gave it, the gap, the unit
and a cell's width. Nothing on a window where the tiles stack.
*/
function useRoom() {
  const room = useRef<HTMLDivElement>(null);
  const grid = useRef<HTMLDivElement>(null);
  const probe = useRef<HTMLDivElement>(null);
  const floor = useRef<HTMLDivElement>(null);
  const counter = useRef<HTMLDivElement>(null);
  const [measured, setMeasured] = useState<Room & { natural: number }>();
  useLayoutEffect(() => {
    const box = room.current;
    const inner = grid.current;
    const unit = probe.current;
    const least = floor.current;
    const count = counter.current;
    if (!box || !inner || !unit || !least || !count) return undefined;
    const media = matchMedia(FIT_QUERY);
    const read = () => {
      if (!media.matches) {
        setMeasured(undefined);
        return;
      }
      const frame = getComputedStyle(box);
      const tiles = getComputedStyle(inner);
      const across = Number(tiles.getPropertyValue('--sg-cols')) || 1;
      const natural = Number(getComputedStyle(count).getPropertyValue('--sg-cols')) || 1;
      const next = {
        natural: Math.max(1, Math.trunc(natural)),
        space: box.clientHeight - px(frame.paddingTop) - px(frame.paddingBottom),
        columns: Math.max(1, Math.trunc(across)),
        gap: px(tiles.rowGap),
        unit: unit.offsetHeight,
        cell: unit.offsetWidth,
        least: least.offsetHeight,
      };
      setMeasured((before) =>
        before?.natural === next.natural &&
        before.space === next.space &&
        before.columns === next.columns &&
        before.gap === next.gap &&
        before.unit === next.unit &&
        before.cell === next.cell &&
        before.least === next.least
          ? before
          : next,
      );
    };
    read();
    const observer = new ResizeObserver(read);
    observer.observe(box);
    observer.observe(unit);
    observer.observe(least);
    media.addEventListener('change', read);
    return () => {
      observer.disconnect();
      media.removeEventListener('change', read);
    };
  }, []);
  return { room, grid, probe, floor, counter, measured };
}

/**
The sized tiles of a grid, in order: the places `sizes` counts.
*/
function sizedTiles(inner: HTMLElement): HTMLElement[] {
  return [...inner.children].filter(
    (child): child is HTMLElement =>
      child instanceof HTMLElement && child.dataset['sized'] !== undefined,
  );
}

/**
The rows a tile needs to show even its first thing, by its place among the
board's own tiles, for the room in `key`.
*/
interface Floors {
  key: string;
  rows: Readonly<Record<number, number>>;
}

/**
Reads what each list lacks to show its first thing (data-first, in px, set by
useFitting when it shows none) into floors for planBoard: the tile's rows at
the size it is drawn plus that lack, by its own place. A floor only rises
while `key` stays the same, so a size the plan changes for it never takes
the floor away and the plan cannot flip back.
*/
function useFloors({
  grid,
  key,
  isOn,
  plan,
  row,
  setFloors,
}: {
  grid: RefObject<HTMLDivElement | null>;
  key: string;
  isOn: boolean;
  plan: Plan;
  row: number;
  setFloors: Dispatch<SetStateAction<Floors>>;
}) {
  const drawn = useRef(plan);
  useLayoutEffect(() => {
    drawn.current = plan;
  }, [plan]);
  const count = plan.order.length;
  useLayoutEffect(() => {
    const inner = grid.current;
    if (!inner || !isOn || row <= 0) return undefined;
    const counted = new WeakMap<HTMLElement, string>();
    const read = () => {
      const { order, sizes } = drawn.current;
      const asks: Record<number, number> = {};
      for (const [step, tile] of placedTiles(inner, count).entries()) {
        const at = order[step];
        const size = at === undefined ? undefined : sizes[at];
        if (!tile || at === undefined || !size) continue;
        for (const list of tile.querySelectorAll<HTMLElement>('[data-first]')) {
          const lack = list.dataset['first'] ?? '';
          if (counted.get(list) === lack) continue;
          counted.set(list, lack);
          const rows = tileSpan(size).rows + Math.ceil((Number(lack) || 0) / row - 0.01);
          asks[at] = Math.max(asks[at] ?? 0, rows);
        }
      }
      if (Object.keys(asks).length === 0) return;
      setFloors((before) => {
        const kept = before.key === key ? before.rows : {};
        const next: Record<number, number> = { ...kept };
        for (const [at, rows] of Object.entries(asks)) {
          next[Number(at)] = Math.max(next[Number(at)] ?? 0, rows);
        }
        const isSame = before.key === key && JSON.stringify(next) === JSON.stringify(kept);
        return isSame ? before : { key, rows: next };
      });
    };
    let frame = 0;
    const later = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(read);
    };
    later();
    const watch = new MutationObserver(later);
    watch.observe(inner, { subtree: true, childList: true, attributeFilter: ['data-first'] });
    return () => {
      cancelAnimationFrame(frame);
      watch.disconnect();
    };
  }, [grid, key, isOn, row, count, setFloors]);
}

/**
The rows each tile asks for past its shape, by place: the rows that cover
what its lists say they lack (data-need, in px, set by useFitting while it
draws every row), on top of what it was given. Never for a tile that grows to
its content. A tile given rows that now shows everything keeps them while
`key` stays the same; asked afresh when the room or the tiles change.
*/
function useWants(
  grid: RefObject<HTMLDivElement | null>,
  key: string,
  given: Readonly<Record<number, number>>,
  row: number,
  count: number,
): Readonly<Record<number, number>> {
  const [wants, setWants] = useState<{ key: string; rows: Readonly<Record<number, number>> }>({
    key,
    rows: {},
  });
  // What the tiles hold now, read when a list says what it lacks: a new grant
  // alone asks for nothing, as the lists have not measured at their new size yet.
  const held = useRef(given);
  useLayoutEffect(() => {
    held.current = given;
  }, [given]);
  useLayoutEffect(() => {
    const inner = grid.current;
    if (!inner || row <= 0) return undefined;
    // The need each list last said, once acted on: read again (another list
    // wrote, the list has not measured at its new size yet), it asks for nothing.
    const counted = new WeakMap<HTMLElement, string>();
    const read = () => {
      const granted = held.current;
      const asks: Record<number, number> = {};
      // By each tile's own place: a tile not drawn yet is skipped, and never
      // puts the need of the tile after it on another.
      for (const [at, tile] of placedTiles(inner, count).entries()) {
        if (!tile || tile.dataset['grows'] !== undefined) continue;
        let lack = 0;
        for (const list of tile.querySelectorAll<HTMLElement>('[data-need]')) {
          const need = list.dataset['need'] ?? '';
          if (counted.get(list) === need) continue;
          counted.set(list, need);
          lack = Math.max(lack, Number(need) || 0);
        }
        if (lack > 0) asks[at] = (granted[at] ?? 0) + Math.ceil(lack / row - 0.01);
      }
      setWants((before) => {
        const kept = before.key === key ? before.rows : {};
        const next: Record<number, number> = { ...kept };
        for (const [at, rows] of Object.entries(asks)) {
          next[Number(at)] = Math.max(next[Number(at)] ?? 0, rows);
        }
        const isSame = before.key === key && JSON.stringify(next) === JSON.stringify(kept);
        return isSame ? before : { key, rows: next };
      });
    };
    let frame = 0;
    const later = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(read);
    };
    later();
    const watch = new MutationObserver(later);
    watch.observe(inner, { subtree: true, attributeFilter: ['data-need'] });
    // A tile drawn late is read when it comes.
    const drawn = new MutationObserver(later);
    drawn.observe(inner, { childList: true });
    return () => {
      cancelAnimationFrame(frame);
      watch.disconnect();
      drawn.disconnect();
    };
  }, [grid, key, row, count]);
  return wants.key === key ? wants.rows : {};
}

/**
Gives each tile the rows it claimed, as --claim-rows, and the row it starts
on, as --at-row, where the board is paged (TileGrid.module.css).
*/
function useClaims(
  grid: RefObject<HTMLDivElement | null>,
  sizes: readonly TileSize[],
  claims: Readonly<Record<number, number>>,
  starts: readonly number[] | undefined,
) {
  const said = JSON.stringify(claims);
  const rowsAt = starts?.join(' ') ?? '';
  const shape = sizes.join(' ');
  useLayoutEffect(() => {
    const inner = grid.current;
    if (!inner) return undefined;
    const given = JSON.parse(said) as Record<string, number>;
    const kinds = shape.split(' ').filter(Boolean) as TileSize[];
    const apply = () => {
      // By each tile's own place, so a claim lands on the tile it was given to.
      const placed = placedTiles(inner, kinds.length);
      for (const tile of sizedTiles(inner)) {
        const at = placed.indexOf(tile);
        const start = at === -1 ? undefined : rowsAt.split(' ')[at];
        if (start === undefined || start === '') tile.style.removeProperty('--at-row');
        else tile.style.setProperty('--at-row', String(Number(start) + 1));
        const extra = at === -1 ? undefined : given[String(at)];
        const size = kinds[at];
        if (extra === undefined || size === undefined) {
          tile.style.removeProperty('--claim-rows');
          delete tile.dataset['claims'];
        } else {
          tile.style.setProperty('--claim-rows', String(tileSpan(size).rows + extra));
          tile.dataset['claims'] = '';
        }
      }
    };
    apply();
    // A tile drawn late, or gone, is set again in its place.
    const drawn = new MutationObserver(apply);
    drawn.observe(inner, { childList: true });
    return () => {
      drawn.disconnect();
    };
  }, [grid, shape, said, rowsAt]);
}

/**
A grid that counts its own columns, fitted to the window it is on: on a
window wider than tall its rows fill the room between the header and the
dock, or scroll a whole row at a time; elsewhere the tiles stack and the page scrolls.
*/
function FittedGrid({
  isArranging,
  rows,
  most,
  sizes: own = [],
  offers,
  spare,
  starts: ownStarts,
  rowEnd,
  pager,
  children,
}: {
  starts?: readonly boolean[] | undefined;
  rowEnd?: ReactNode;
  offers?: readonly Offer[] | undefined;
  pager?: TileGridProperties['pager'];
  isArranging: boolean;
  rows: 'content' | 'fixed' | 'fit';
  most: NonNullable<TileGridProperties['most']>;
  sizes?: readonly TileSize[] | undefined;
  spare?: ReactNode;
  children: ReactNode;
}) {
  const { room, grid, probe, floor, counter, measured } = useRoom();
  // The tiles in the order and at the sizes they are drawn (planBoard): as
  // they are while the board is arranged, with no sizes offered, or where a
  // tile begins a row (planBoard knows no breaks, and would move a tile
  // across one).
  const roomKey = measured ? `${measured.space} ${measured.columns} ${measured.cell}` : '';
  const isBroken = ownStarts?.some((each, at) => each && at > 0) === true;
  const isPlanned =
    !isArranging && !isBroken && measured !== undefined && offers?.length === own.length;
  const floorsKey = `${own.join(' ')}|${roomKey}|${rows}`;
  const [floorState, setFloors] = useState<Floors>({ key: floorsKey, rows: {} });
  const floors = floorState.key === floorsKey ? floorState.rows : {};
  const plan = isPlanned
    ? planBoard({ room: measured, sizes: own, offers, rows, floors })
    : { order: own.map((_, at) => at), sizes: [...own] };
  const sizes = plan.order.map((at) => plan.sizes[at] ?? own[at] ?? '1x1');
  const startsAt = plan.order.map((at) => ownStarts?.[at] === true);
  const hasStarts = startsAt.some((each, at) => each && at > 0);
  const tiles = Children.toArray(children);
  // Whatever follows the tiles (the free place a picked tile is moved to, the
  // add square) is drawn as it is. It is there or not as arranging goes, and
  // must not change how the tiles before it are wrapped: that would draw them
  // again, and a tile just picked would lose the focus.
  const drawn =
    tiles.length >= own.length
      ? [
          ...plan.order.map((at, step) => {
            const tile = tiles[at];
            const size = plan.sizes[at];
            return isValidElement(tile) ? (
              <FittedSizeContext key={tile.key} value={size}>
                <TilePlaceContext value={step}>{tile}</TilePlaceContext>
              </FittedSizeContext>
            ) : (
              tile
            );
          }),
          ...tiles.slice(own.length),
        ]
      : tiles;
  // More columns, only narrower, when as many as the width counts would drop
  // a wide tile under a tall one and leave the room beside it empty: the
  // fewest that do not. Read from the tiles' own sizes and order, never the
  // plan's: the plan reads the columns, so columns read from it could flip
  // the two back and forth. What grows never changes the columns either.
  const columns =
    measured !== undefined && hasHoles(own, measured.natural)
      ? Array.from({ length: most - measured.natural }, (_, at) => measured.natural + at + 1).find(
          (count) => !hasHoles(own, count),
        )
      : undefined;
  // Rows given to growing tiles past their size, by their place among the tiles.
  const [grown, setGrownState] = useState<Grown>({});
  const [needs, setNeeds] = useState<Grown>({});
  const setGrown = (next: Grown, needed: Grown) => {
    setGrownState((before) => (JSON.stringify(before) === JSON.stringify(next) ? before : next));
    setNeeds((before) => (JSON.stringify(before) === JSON.stringify(needed) ? before : needed));
  };
  // No tile is taller than the room can show: a tall tile, or one grown to
  // hold its content, takes at most that many rows and steps down inside them.
  const pageRows = measured ? mostRows(measured) : Infinity;
  const asked: Shape[] = sizes.map((size, at) => {
    const span = tileSpan(size);
    const tall = grown[at] ?? span.rows;
    return {
      cols: span.cols,
      rows: Math.min(tall, pageRows),
      ...(startsAt[at] && { isRowStart: true }),
    };
  });
  // A tile whose list left rows out takes a free cell under it, where the
  // board has one (claimRows); asked again whenever the room or the tiles change.
  const wantsKey = `${sizes.join(' ')}|${roomKey}|${rows}`;
  const [given, setGiven] = useState<Readonly<Record<number, number>>>({});
  // A row and its gap, as the tiles stand before any claim: what a list's lack is counted in.
  const pitch = measured ? rowsFor(measured, asked, rows).height + measured.gap : 0;
  const wants = useWants(grid, wantsKey, given, pitch, sizes.length);
  useFloors({ grid, key: floorsKey, isOn: isPlanned, plan, row: pitch, setFloors });
  const claims =
    measured && !hasStarts && Object.keys(wants).length > 0
      ? claimRows({ room: measured, shapes: asked, wants, rows, most: pageRows })
      : {};
  if (JSON.stringify(claims) !== JSON.stringify(given)) setGiven(claims);
  const shapes: Shape[] = asked.map((shape, at) =>
    typeof shape === 'string' ? shape : { ...shape, rows: shape.rows + (claims[at] ?? 0) },
  );
  // Rows a growing tile takes past its size never squeeze the rows under
  // the shortest (grownRows).
  const isGrown = Object.keys(grown).length > 0;
  const ungrown: Shape[] = asked.map((shape, at) =>
    typeof shape === 'string' || grown[at] === undefined
      ? shape
      : { ...shape, rows: Math.min(tileSpan(sizes[at] ?? '1x1').rows, pageRows) },
  );
  // Rows shared at a height that leaves a grown tile short would grow it again.
  const canHold = (height: number) =>
    Object.entries(grown).every(
      ([at, tall]) => tall * height + (tall - 1) * (measured?.gap ?? 0) >= (needs[Number(at)] ?? 0),
    );
  const rowsOf = isGrown
    ? (room: Room) => grownRows(room, ungrown, shapes, rows, canHold)
    : undefined;
  // A board that scrolls is packed in pages: a tile never crosses a page's end (pagedRows).
  const paged = measured
    ? pagedRows(measured, shapes, rows, rowsOf?.(measured) ?? rowsFor(measured, shapes, rows))
    : undefined;
  const fitted = paged?.fitted;
  // A board whose rows do not all fit is pages of whole rows, with its pager
  // (`pager`) in a strip at its right edge.
  const isScrolling = fitted?.scrolls === true;
  // Not on a board with row starts: its free cell may sit in a stretch before
  // the end, where a tile moved to the end never goes.
  const isSpareShown =
    measured !== undefined && !hasStarts && hasFreeCell(shapes, measured.columns);
  // Where a scrolling board comes to rest: rows where no tile is cut at the
  // top or the bottom of the room, not the top of each tile.
  const pages =
    paged && measured
      ? pagesOf(paged.fitted.rests, paged.fitted.height, measured, paged.places)
      : [0];
  // Where each tile starts, by its place, drawn so: the grid's own flow would
  // let a tile cross a page's end, or move one up past a row start.
  const starts = isScrolling || hasStarts ? paged?.places.map((place) => place.row) : undefined;
  const ends =
    rowEnd !== undefined && hasStarts && paged && measured
      ? rowEnds(shapes, paged.places, measured.columns)
      : [];
  useClaims(grid, sizes, claims, starts);
  const rests = isScrolling ? pages : (fitted?.rests ?? []);
  // Room to scroll the last page to the top: its tiles keep their size there.
  let end = fitted?.end ?? 0;
  if (fitted && isScrolling) end = (pages.at(-1) ?? 0) + rowsShown(fitted.height, measured);
  const height = fitted?.height ?? 0;
  const gap = measured?.gap ?? 0;
  useGrowing({ grid, sizes, room: roomKey, height, gap, setGrown });
  return (
    <Box className={pick(classes, 'frame')} mod={{ paged: isScrolling && pager !== undefined }}>
      <Box
        ref={room}
        className={pick(classes, 'room')}
        mod={{ rows, board: true, scrolls: isScrolling, arranging: isArranging }}
      >
        {/* Never seen: how many columns the width alone gives. */}
        <Box ref={counter} className={pick(classes, 'grid')} mod={{ most, fill: true }} hidden />
        <Box
          ref={grid}
          className={pick(classes, 'grid')}
          mod={{
            rows,
            most,
            fill: true,
            fitted: fitted !== undefined,
            cols: columns,
          }}
          {...(fitted && {
            __vars: {
              '--row-fit': `${fitted.height}px`,
              '--rows-end': String(end),
              '--page-rows': String(pageRows),
            },
          })}
        >
          <Box ref={probe} className={pick(classes, 'unit')} aria-hidden />
          <Box ref={floor} className={pick(classes, 'least')} aria-hidden />
          {rests.map((line) => (
            <Box
              key={line}
              className={pick(classes, 'line')}
              data-rest=""
              __vars={{ '--line': String(line + 1) }}
              aria-hidden
            />
          ))}
          {drawn}
          {ends.map((end) => (
            <Box
              key={`${String(end.row)} ${String(end.col)}`}
              className={pick(classes, 'rowEnd')}
              __vars={{
                '--end-row': `${String(end.row + 1)} / span ${String(end.rows)}`,
                '--end-col': `${String(end.col + 1)} / span ${String(end.cols)}`,
              }}
            >
              {rowEnd}
            </Box>
          ))}
          {isSpareShown ? spare : null}
        </Box>
      </Box>
      {isScrolling && pager ? (
        <Box className={pick(classes, 'pager')}>{pager(room, pages.length)}</Box>
      ) : null}
    </Box>
  );
}

/**
Lays tiles out on one even grid. Each Tile says its own shape with `size`,
and the grid packs them, so a screen is a list of tiles and not a layout.
*/
export function TileGrid({
  fits = false,
  isArranging = false,
  columns = { base: 1, md: 4 },
  rows = 'content',
  most,
  squares,
  sizes,
  offers,
  spare,
  starts,
  rowEnd,
  pager,
  children,
}: TileGridProperties) {
  // The grid's CSS works out the cell; this reads it back off a cell-wide
  // box, because how much to zoom a tile is a number and CSS only has the length.
  const { ref: probe, width: cellWidth } = useElementSize();
  if (most !== undefined && fits) {
    return (
      <FittedGrid
        isArranging={isArranging}
        rows={rows}
        most={most}
        sizes={sizes}
        offers={offers}
        spare={spare}
        starts={starts}
        rowEnd={rowEnd}
        pager={pager}
      >
        {children}
      </FittedGrid>
    );
  }
  if (most !== undefined) {
    return (
      <Box className={pick(classes, 'room')} mod={{ rows }}>
        <Box className={pick(classes, 'grid')} mod={{ rows, most, fill: true }}>
          {children}
        </Box>
      </Box>
    );
  }
  if (!squares) {
    return (
      <SimpleGrid cols={columns} spacing="md" className={pick(classes, 'grid')} mod={{ rows }}>
        {children}
      </SimpleGrid>
    );
  }
  return (
    <Box
      className={pick(classes, 'measured')}
      __vars={{ '--tile-across': String(squares.across), '--tile-down': String(squares.down) }}
    >
      <Box ref={probe} className={pick(classes, 'probe')} aria-hidden />
      <SimpleGrid
        cols={columns}
        spacing="md"
        className={pick(classes, 'grid')}
        mod={{ squares: true }}
        {...(cellWidth > 0 && { __vars: { '--tile-zoom': String(cellWidth / DRAWN_CELL) } })}
      >
        {children}
      </SimpleGrid>
    </Box>
  );
}
