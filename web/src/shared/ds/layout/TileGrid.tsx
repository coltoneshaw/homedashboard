import { Box, SimpleGrid } from '@mantine/core';
import type { SimpleGridProps } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import classes from './TileGrid.module.css';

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
  children: ReactNode;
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
  children,
}: TileGridProperties) {
  // The grid's CSS works out the cell; this reads it back off a cell-wide
  // box, because how much to zoom a tile is a number and CSS only has the length.
  const { ref: probe, width: cellWidth } = useElementSize();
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
