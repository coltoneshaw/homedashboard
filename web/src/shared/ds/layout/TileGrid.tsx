import { SimpleGrid } from '@mantine/core';
import type { SimpleGridProps } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import classes from './TileGrid.module.css';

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
  How many cells across on the wall itself, when that is more than a wide laptop gets.
  */
  wallColumns?: number;
  children: ReactNode;
}

/**
Lays tiles out on one even grid. Each Tile says its own shape with `size`,
and the grid packs them, so a screen is a list of tiles and not a layout.
*/
export function TileGrid({
  columns = { base: 1, md: 4 },
  rows = 'content',
  wallColumns,
  children,
}: TileGridProperties) {
  return (
    <SimpleGrid
      cols={columns}
      spacing="md"
      className={pick(classes, 'grid')}
      mod={{ rows, wall: wallColumns !== undefined }}
      {...(wallColumns === undefined
        ? {}
        : { __vars: { '--tile-wall-columns': String(wallColumns) } })}
    >
      {children}
    </SimpleGrid>
  );
}
