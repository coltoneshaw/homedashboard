import { createContext } from 'react';
import type { ComponentProps, ReactNode } from 'react';
import type { TileSize } from './tileSize';

/**
What a board gives the tile in one of its places: the shape, and while the
board is being arranged, the controls to move, resize and remove it. The
first Tile drawn in the place takes it; anything inside that tile does not.
*/
export interface TileFrame {
  size: TileSize;
  /**
  Present while the board is being arranged.
  */
  arranging?: {
    drag: Pick<
      ComponentProps<'div'>,
      'draggable' | 'onDragStart' | 'onDragOver' | 'onDrop' | 'onDragEnd'
    >;
    /**
    The move and remove buttons, named after the tile.
    */
    controls: (name: string) => ReactNode;
    /**
    The corner that is dragged to resize.
    */
    corner: (name: string) => ReactNode;
  };
}

export const TileFrameContext = createContext<TileFrame | undefined>(undefined);
