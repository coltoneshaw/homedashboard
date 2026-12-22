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
  A short mark the board puts on the tile, such as that it shows sample
  content. It sits at the end of the tile's label row, or in its top right
  corner over the padding when the tile has no label, and takes no height.
  */
  mark?: ReactNode;
  /**
  The tile has a schedule: its times in words, and whether it is off right
  now. Only drawn while arranging, where an off tile stays on the page dashed.
  */
  when?: { words: string; isOff: boolean };
  /**
  Present while the board is being arranged.
  */
  arranging?: {
    /**
    What the tile's root takes so it can be dragged into a new place.
    */
    drag: Pick<
      ComponentProps<'div'>,
      'onPointerDown' | 'onPointerMove' | 'onPointerUp' | 'onPointerCancel'
    > & {
      'data-placement': string;
      'data-arranging': true;
      'data-dragging'?: true;
    };
    /**
    The move and remove buttons, named after the tile. They place
    themselves over the tile, so it keeps its layout while being arranged.
    */
    controls: (name: string) => ReactNode;
    /**
    The corner that is dragged to resize.
    */
    corner: (name: string) => ReactNode;
  };
}

export const TileFrameContext = createContext<TileFrame | undefined>(undefined);
