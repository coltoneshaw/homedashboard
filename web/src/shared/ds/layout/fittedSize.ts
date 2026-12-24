import { createContext } from 'react';
import type { TileSize } from './tileSize';

/**
The size a fitted board draws a tile at, where it is not the tile's own: a
tile that would cross a page's end, or one that makes room on its page for
the last page's only tile, steps down to a smaller size it offers. Read by
the board, which draws the tile at it.
*/
export const FittedSizeContext = createContext<TileSize | undefined>(undefined);
