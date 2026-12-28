import { createContext, use } from 'react';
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
The one thing a board is for. kind is 'person' or '<module>.<noun>'; id
is that thing's id, as its module names it.
*/
export interface BoardSubject {
  kind: string;
  id: string;
}

/**
The subject in force for a board given either a subject or, as a
shorthand, the person it is for.
*/
export function subjectOf(
  subject: BoardSubject | undefined,
  personId: number | undefined,
): BoardSubject | undefined {
  return subject ?? (personId === undefined ? undefined : { kind: 'person', id: String(personId) });
}

/**
What the frame says about a board's subject: the subject itself and, on a
board that is one person's, that person's id.
*/
export function framedSubject(
  subject: BoardSubject | undefined,
): Pick<Frame, 'subject' | 'personId'> {
  if (subject === undefined) return {};
  return {
    subject,
    ...(subject.kind === 'person' && { personId: Number(subject.id) }),
  };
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
  The one thing the board is for, on a board for one thing.
  */
  subject?: BoardSubject;
  /**
  The person the board is for, on a board that is one person's: set
  whenever the subject's kind is 'person'.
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
  Makes the tile begin a row, or not. Left out on the first tile and on a
  board of squares.
  */
  onRowStart?: (isRowStart: boolean) => void;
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
  Opens when the tile shows on its own, for any widget: the icon of a tile the
  server hid or kept opens it.
  */
  onTimes: (from?: TileBox) => void;
  /**
  Asks to take it off the board, by the name the tile shows: the board asks
  before it does. Left out on a board whose tiles follow its data.
  */
  onRemove?: (name: string) => void;
}

export const FrameContext = createContext<Frame | undefined>(undefined);

/**
The board's side of the tile being drawn, or undefined for a widget drawn
outside a board (the design page, a test).
*/
export function useFrame(): Frame | undefined {
  return use(FrameContext);
}
