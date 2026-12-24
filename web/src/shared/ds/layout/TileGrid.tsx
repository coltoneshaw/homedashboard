import { Box, SimpleGrid } from '@mantine/core';
import type { SimpleGridProps } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import { useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode, RefObject } from 'react';
import { pick } from '../internal/pick';
import {
  FIT_QUERY,
  hasFreeCell,
  hasHoles,
  mostRows,
  packPlaces,
  pagesOf,
  px,
  rowsFor,
  rowsShown,
} from './boardFit';
import type { Room, Shape } from './boardFit';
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
  With `most`: one cell after the tiles (the "Add a widget" square). On a
  window the board fits, it shows only where a cell is free in the rows the
  tiles take, so it never adds a row of its own.
  */
  spare?: ReactNode;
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
A grid that counts its own columns, fitted to the window it is on: on a
window wider than tall its rows fill the room between the header and the
dock, or scroll a whole row at a time; elsewhere the tiles stack and the page scrolls.
*/
function FittedGrid({
  isArranging,
  rows,
  most,
  sizes = [],
  spare,
  pager,
  children,
}: {
  pager?: TileGridProperties['pager'];
  isArranging: boolean;
  rows: 'content' | 'fixed' | 'fit';
  most: NonNullable<TileGridProperties['most']>;
  sizes?: readonly TileSize[] | undefined;
  spare?: ReactNode;
  children: ReactNode;
}) {
  const { room, grid, probe, floor, counter, measured } = useRoom();
  // More columns, only narrower, when as many as the width counts would drop
  // a wide tile under a tall one and leave the room beside it empty: the
  // fewest that do not. Read from the tiles' own sizes, so what grows never
  // changes the columns.
  const columns =
    measured !== undefined && hasHoles(sizes, measured.natural)
      ? Array.from({ length: most - measured.natural }, (_, at) => measured.natural + at + 1).find(
          (count) => !hasHoles(sizes, count),
        )
      : undefined;
  // Rows given to growing tiles past their size, by their place among the tiles.
  const [grown, setGrownState] = useState<Grown>({});
  const setGrown = (next: Grown) => {
    setGrownState((before) => (JSON.stringify(before) === JSON.stringify(next) ? before : next));
  };
  // No tile is taller than the room can show: a tall tile, or one grown to
  // hold its content, takes at most that many rows and steps down inside them.
  const pageRows = measured ? mostRows(measured) : Infinity;
  const shapes: Shape[] = sizes.map((size, at) => {
    const span = tileSpan(size);
    const tall = grown[at] ?? span.rows;
    return { cols: span.cols, rows: Math.min(tall, pageRows) };
  });
  const fitted = measured ? rowsFor(measured, shapes, rows) : undefined;
  // A board whose rows do not all fit is pages of whole rows, with its pager
  // (`pager`) in a strip at its right edge.
  const isScrolling = fitted?.scrolls === true;
  const isSpareShown = !measured || hasFreeCell(shapes, measured.columns);
  // Where a scrolling board comes to rest: rows where no tile is cut at the
  // top or the bottom of the room, not the top of each tile.
  const pages =
    fitted && measured
      ? pagesOf(fitted.rests, fitted.height, measured, packPlaces(shapes, measured.columns))
      : [0];
  const rests = isScrolling ? pages : (fitted?.rests ?? []);
  // Room to scroll the last page to the top: its tiles keep their size there.
  let end = fitted?.end ?? 0;
  if (fitted && isScrolling) end = (pages.at(-1) ?? 0) + rowsShown(fitted.height, measured);
  const height = fitted?.height ?? 0;
  const gap = measured?.gap ?? 0;
  const roomKey = measured ? `${measured.space} ${measured.columns} ${measured.cell}` : '';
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
          {children}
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
  spare,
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
        spare={spare}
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
          {spare}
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
