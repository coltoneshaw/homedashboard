import { Box, SimpleGrid } from '@mantine/core';
import type { SimpleGridProps } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import { useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode, RefObject } from 'react';
import { pick } from '../internal/pick';
import { FIT_QUERY, growRows, hasFreeCell, packRows, px, rowsFor } from './boardFit';
import type { Room, Shape } from './boardFit';
import classes from './TileGrid.module.css';
import { tileSpan } from './tileSize';
import type { TileSize } from './tileSize';

/**
How wide a square cell is where the tiles were drawn: the wall, six across.
A cell of another width shows its tile that much bigger or smaller.
*/
const DRAWN_CELL = 300;

interface TileGridProperties {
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
  const [measured, setMeasured] = useState<Room>();
  useLayoutEffect(() => {
    const box = room.current;
    const inner = grid.current;
    const unit = probe.current;
    const least = floor.current;
    if (!box || !inner || !unit || !least) return undefined;
    const media = matchMedia(FIT_QUERY);
    const read = () => {
      if (!media.matches) {
        setMeasured(undefined);
        return;
      }
      const frame = getComputedStyle(box);
      const tiles = getComputedStyle(inner);
      const across = Number(tiles.getPropertyValue('--sg-cols')) || 1;
      const next: Room = {
        space: box.clientHeight - px(frame.paddingTop) - px(frame.paddingBottom),
        columns: Math.max(1, Math.trunc(across)),
        gap: px(tiles.rowGap),
        unit: unit.offsetHeight,
        cell: unit.offsetWidth,
        least: least.offsetHeight,
      };
      setMeasured((before) =>
        before?.space === next.space &&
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
  return { room, grid, probe, floor, measured };
}

/**
On a fitted board every row is one height, so a tile whose content cannot
shrink (data-grows) takes more rows instead of a taller one. Each time the
rows change, each such tile is measured at its own size and given the rows
that hold it, as --grow-rows (TileGrid.module.css).
*/
function useGrowing({
  grid,
  sizes,
  height,
  gap,
  setGrown,
}: {
  grid: RefObject<HTMLDivElement | null>;
  sizes: readonly TileSize[];
  height: number;
  gap: number;
  setGrown: (next: Readonly<Record<number, number>>) => void;
}) {
  useLayoutEffect(() => {
    const inner = grid.current;
    if (!inner) return;
    const tiles = [...inner.children].filter(
      (child): child is HTMLElement =>
        child instanceof HTMLElement && child.dataset['sized'] !== undefined,
    );
    const next: Record<number, number> = {};
    for (const [at, tile] of tiles.entries()) {
      tile.style.removeProperty('--grow-rows');
      const size = sizes[at];
      if (size === undefined || height <= 0 || tile.dataset['grows'] === undefined) continue;
      const base = tileSpan(size).rows;
      const need = tile.firstElementChild?.scrollHeight ?? 0;
      const tall = growRows({ base, need, height, gap });
      if (tall > base) next[at] = tall;
    }
    for (const [at, tall] of Object.entries(next)) {
      tiles[Number(at)]?.style.setProperty('--grow-rows', String(tall));
    }
    setGrown(next);
  }, [grid, sizes, height, gap, setGrown]);
}

/**
A grid that counts its own columns, fitted to the window it is on: on a
window wider than tall its rows fill the room between the header and the
dock, or scroll a whole row at a time; elsewhere the tiles stack and the page scrolls.
*/
function FittedGrid({
  rows,
  most,
  sizes = [],
  spare,
  children,
}: {
  rows: 'content' | 'fixed' | 'fit';
  most: NonNullable<TileGridProperties['most']>;
  sizes?: readonly TileSize[] | undefined;
  spare?: ReactNode;
  children: ReactNode;
}) {
  const { room, grid, probe, floor, measured } = useRoom();
  // Rows given to growing tiles past their size, by their place among the tiles.
  const [grown, setGrownState] = useState<Readonly<Record<number, number>>>({});
  const setGrown = (next: Readonly<Record<number, number>>) => {
    setGrownState((before) => (JSON.stringify(before) === JSON.stringify(next) ? before : next));
  };
  const shapes: Shape[] = sizes.map((size, at) => {
    const tall = grown[at];
    return tall === undefined ? size : { cols: tileSpan(size).cols, rows: tall };
  });
  const fitted = measured ? rowsFor(measured, shapes, rows) : undefined;
  const isSpareShown = !measured || hasFreeCell(shapes, measured.columns);
  // Where a scrolling board comes to rest: the top of each row, not of each
  // tile, so a tile taller than the room cannot leave it resting mid-row.
  const lines = measured && fitted?.scrolls ? packRows(shapes, measured.columns) : 0;
  const height = fitted?.height ?? 0;
  const gap = measured?.gap ?? 0;
  useGrowing({ grid, sizes, height, gap, setGrown });
  return (
    <Box
      ref={room}
      className={pick(classes, 'room')}
      mod={{ rows, board: true, scrolls: fitted?.scrolls === true }}
    >
      <Box
        ref={grid}
        className={pick(classes, 'grid')}
        mod={{ rows, most, fill: true, fitted: fitted !== undefined }}
        {...(fitted && { __vars: { '--row-fit': `${fitted.height}px` } })}
      >
        <Box ref={probe} className={pick(classes, 'unit')} aria-hidden />
        <Box ref={floor} className={pick(classes, 'least')} aria-hidden />
        {Array.from({ length: lines }, (_, line) => (
          <Box
            key={line}
            className={pick(classes, 'line')}
            __vars={{ '--line': String(line + 1) }}
            aria-hidden
          />
        ))}
        {children}
        {isSpareShown ? spare : null}
      </Box>
    </Box>
  );
}

/**
Lays tiles out on one even grid. Each Tile says its own shape with `size`,
and the grid packs them, so a screen is a list of tiles and not a layout.
*/
export function TileGrid({
  columns = { base: 1, md: 4 },
  rows = 'content',
  most,
  squares,
  sizes,
  spare,
  children,
}: TileGridProperties) {
  // The grid's CSS works out the cell; this reads it back off a cell-wide
  // box, because how much to zoom a tile is a number and CSS only has the length.
  const { ref: probe, width: cellWidth } = useElementSize();
  if (most !== undefined) {
    return (
      <FittedGrid rows={rows} most={most} sizes={sizes} spare={spare}>
        {children}
      </FittedGrid>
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
