import { createContext, use } from 'react';
import type { PointerEvent } from 'react';
import type { TileSize } from '@/shared/ds';
import type { Placement } from './widget';

/**
How big a tile is on the screen, so it can be drawn the same size elsewhere.
*/
export interface TileBox {
  width: number;
  height: number;
}

/**
What a board tells the tile it is drawing: its place, and what arranging can do to it.
*/
export interface Frame {
  placement: Placement;
  /**
  The shapes the widget allows.
  */
  sizes: readonly TileSize[];
  /**
  The person the board is for, on a board that is one person's.
  */
  personId?: number;
  isArranging: boolean;
  /**
  Move it one place earlier or later. Left out at either end.
  */
  onBack?: () => void;
  onForward?: () => void;
  onResize: (size: TileSize) => void;
  /**
  Opens the tile to be set, beside what can be changed about it. Given how
  big the tile is on the board, it is drawn there the same size.
  Absent for a widget with nothing to set.
  */
  onEdit?: (from?: TileBox) => void;
  /**
  Opens when the tile shows, for a widget with nothing else to set (one with
  settings has this inside `onEdit`'s editor).
  */
  onSchedule?: (from?: TileBox) => void;
  /**
  Picks the tile up to drag it somewhere else: what its grip does when pressed.
  */
  onGrab: (event: PointerEvent) => void;
  /**
  Takes it off the board. Left out on a board whose tiles follow its data.
  */
  onRemove?: () => void;
}

export const FrameContext = createContext<Frame | undefined>(undefined);

/**
The board's side of the tile being drawn, or undefined for a widget drawn
outside a board (the design page, a test).
*/
export function useFrame(): Frame | undefined {
  return use(FrameContext);
}
