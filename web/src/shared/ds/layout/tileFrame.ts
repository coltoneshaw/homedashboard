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
  The place's id on its board, on the tile's root as `data-tile-id`, so the
  board can find the tile it just put on.
  */
  id?: string;
  /**
  The tile is drawn inside another tile: only what is in it shows, with no
  surface, label or controls of its own.
  */
  isEmbedded?: boolean;
  /**
  How many more things the dashboard is saying about this tile, beyond what
  the tile counts for itself. Added to the tile's coral count.
  */
  noticed?: number;
  /**
  The tile has a schedule: its times in words, and whether it is off right
  now. Only drawn while arranging, where an off tile stays on the page, faded.
  */
  when?: { words: string; isOff: boolean };
  /**
  The server hid the tile, or kept it because it could not say: a small icon
  while arranging, named by `words`, that opens when it shows.
  */
  shown?: { words: string; isHidden: boolean; onOpen: () => void };
  /**
  Present while the board is being arranged.
  */
  arranging?: {
    /**
    What the tile's root takes so it can be picked and dragged into a new
    place. `data-picked` is the one tile picked; `data-resting` every other
    tile while one is; `data-dragging` the one being carried.
    */
    drag: Pick<
      ComponentProps<'div'>,
      'onPointerDown' | 'onPointerMove' | 'onPointerUp' | 'onPointerCancel'
    > & {
      'data-placement': string;
      'data-arranging': true;
      'data-dragging'?: true;
      'data-picked'?: true;
      'data-resting'?: true;
    };
    /**
    What arranging lays over the tile, named after it: the press that picks
    it and, on the picked tile, its resize corner (the rest of its controls are
    in the arrange bar). They place themselves over the tile, so it keeps its
    layout while being arranged.
    */
    controls: (name: string) => ReactNode;
  };
}

export const TileFrameContext = createContext<TileFrame | undefined>(undefined);

/**
How a Tile tells the board's place it has been drawn: called when the Tile
mounts, it returns what to call when the Tile goes. Only given while the board
is being arranged, where a place whose widget draws no Tile (it is waiting, has
failed, is locked or has nothing to show) is given a plain one so it can still
be picked. Unlike the frame, it reaches a Tile drawn anywhere under the place.
*/
export type TileClaim = () => () => void;

export const TileClaimContext = createContext<TileClaim | undefined>(undefined);
