import { useSyncExternalStore } from 'react';
import type { BoardItem, Schedule } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { useSaveBoard, useSavedBoard } from './useSavedBoard';
import type { Placement } from './widget';

/**
A board's grid of squares: how many cells go across the screen and how many down.
*/
export interface BoardGrid {
  across: number;
  down: number;
}

/**
The most and the fewest cells a grid can have each way. The server holds the same lines.
*/
export const gridLimits = { across: { min: 4, max: 8 }, down: { min: 2, max: 4 } } as const;

// A board as one screen holds it: its tiles, and its grid when it has one.
interface Held {
  items: readonly Placement[];
  grid?: BoardGrid;
  schedule?: Schedule;
}

const state: { stored: Readonly<Record<string, Held>> } = { stored: {} };
const listeners = new Set<() => void>();

function hold(key: string, held: Held) {
  state.stored = { ...state.stored, [key]: held };
  for (const listener of listeners) listener();
}

/**
Drops the arrangement this screen holds for a board, once the server holds the same one.
*/
function settle(key: string, held: Held) {
  if (state.stored[key] !== held) return;
  state.stored = Object.fromEntries(Object.entries(state.stored).filter(([each]) => each !== key));
  for (const listener of listeners) listener();
}

const SHAPE = /^[12346]x[123]$/;

function isShape(size: string): size is TileSize {
  return SHAPE.test(size);
}

/**
A saved board as placements. A tile whose shape this build does not know is left off.
*/
function placementsOf(items: readonly BoardItem[]): readonly Placement[] {
  const placements: Placement[] = [];
  for (const { id, widget, size, settings, schedule } of items) {
    if (isShape(size))
      placements.push({
        id,
        widget,
        size,
        ...(settings !== undefined && { settings }),
        ...(schedule && { schedule }),
      });
  }
  return placements;
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
Puts every board back to its starting layout. For tests.
*/
export function resetBoards() {
  state.stored = {};
  for (const listener of listeners) listener();
}

interface LayoutOptions {
  /**
  What the board shows until a parent changes it.
  */
  defaults: readonly Placement[];
  /**
  For a board whose tiles follow its data (one person's goals): exactly the
  tiles it must show. The stored layout then only keeps their order and
  shapes; anything new joins at the end and nothing can be added or removed by hand.
  */
  follows?: readonly Placement[];
  /**
  The grid of squares the board starts on, until a parent changes it. Left
  out, it starts with none: its rows share the height of the screen.
  */
  grid?: BoardGrid;
}

/**
A board's layout and what arranging can do to it.
*/
export interface BoardLayout {
  items: readonly Placement[];
  /**
  The board's grid of squares, when it has one.
  */
  grid?: BoardGrid;
  /**
  When the whole board shows. Left out, always.
  */
  schedule?: Schedule;
  /**
  Puts the board on a grid of squares, or with nothing given takes it off one.
  */
  setGrid: (grid?: BoardGrid) => void;
  /**
  True when the tiles follow the board's data, so none can be added or removed.
  */
  isFollowing: boolean;
  /**
  Whether whoever is at this screen may arrange the board: the server's
  answer, never this screen's guess. A parent may arrange any board, and a
  person their own page unless a parent has locked it. False until the
  server has said; true on a screen with no server to ask, which arranges
  for itself and saves nothing.
  */
  canArrange: boolean;
  has: (id: string) => boolean;
  add: (placement: Placement) => void;
  remove: (id: string) => void;
  /**
  Moves a tile to just before another one, or to the end.
  */
  moveBefore: (id: string, beforeId?: string) => void;
  resize: (id: string, size: TileSize) => void;
  /**
  Keeps a tile's own settings: whatever its widget's settings panel gave.
  */
  configure: (id: string, settings: unknown) => void;
  /**
  Sets when a tile shows, or with nothing given makes it always shown.
  */
  setTileSchedule: (id: string, schedule?: Schedule) => void;
  /**
  Sets when the whole board shows, or with nothing given makes it always shown.
  */
  setSchedule: (schedule?: Schedule) => void;
  /**
  Why the last change did not reach the server, when it did not. The change
  still shows on this screen until it is reloaded.
  */
  saveError?: string;
}

function following(
  kept: readonly Placement[],
  follows: readonly Placement[],
): readonly Placement[] {
  const wanted = new Map(follows.map((placement) => [placement.id, placement]));
  const known: Placement[] = [];
  for (const placement of kept) {
    const now = wanted.get(placement.id);
    // The shape is the family's; what the tile shows is the data's.
    if (now) known.push({ ...now, size: placement.size });
  }
  const seen = new Set(known.map((placement) => placement.id));
  return [...known, ...follows.filter((placement) => !seen.has(placement.id))];
}

/**
One board's layout. The server keeps it for every screen; a board nobody
has arranged shows `defaults`. A change shows here at once and is saved
behind it. Until the save lands, or when there is no server to take it, this
screen keeps showing what was arranged on it.
*/
export function useBoardLayout(
  key: string,
  { defaults, follows, grid: startingGrid }: LayoutOptions,
): BoardLayout {
  const here = useSyncExternalStore(subscribe, () => state.stored[key]);
  const saved = useSavedBoard(key);
  const save = useSaveBoard(key);
  const there: Held | undefined = saved.data?.isArranged
    ? {
        items: placementsOf(saved.data.items),
        ...(saved.data.grid && { grid: saved.data.grid }),
        ...(saved.data.schedule && { schedule: saved.data.schedule }),
      }
    : undefined;
  const kept: Held = here ??
    there ?? { items: defaults, ...(startingGrid && { grid: startingGrid }) };
  const items = follows ? following(kept.items, follows) : kept.items;
  const { grid, schedule } = kept;
  const keep = (next: Held) => {
    hold(key, next);
    save.mutate(
      {
        items: next.items.map((placement) => ({ ...placement })),
        ...(next.grid && { grid: next.grid }),
        ...(next.schedule && { schedule: next.schedule }),
      },
      {
        onSuccess: () => {
          settle(key, next);
        },
      },
    );
  };
  const write = (next: readonly Placement[]) => {
    keep({ items: next, ...(grid && { grid }), ...(schedule && { schedule }) });
  };
  return {
    items,
    ...(grid && { grid }),
    ...(schedule && { schedule }),
    setGrid: (next) => {
      keep({ items, ...(next && { grid: next }), ...(schedule && { schedule }) });
    },
    isFollowing: follows !== undefined,
    canArrange: saved.data ? saved.data.canArrange : saved.isError,
    ...(save.error && { saveError: save.error.message }),
    has: (id) => items.some((placement) => placement.id === id),
    add: (placement) => {
      if (items.some((each) => each.id === placement.id)) return;
      write([...items, placement]);
    },
    remove: (id) => {
      write(items.filter((placement) => placement.id !== id));
    },
    moveBefore: (id, beforeId) => {
      const moving = items.find((placement) => placement.id === id);
      if (!moving || id === beforeId) return;
      const rest = items.filter((placement) => placement.id !== id);
      const at =
        beforeId === undefined ? -1 : rest.findIndex((placement) => placement.id === beforeId);
      write(at === -1 ? [...rest, moving] : [...rest.slice(0, at), moving, ...rest.slice(at)]);
    },
    resize: (id, size) => {
      write(items.map((placement) => (placement.id === id ? { ...placement, size } : placement)));
    },
    setTileSchedule: (id, next) => {
      write(
        items.map((placement) => {
          if (placement.id !== id) return placement;
          const { schedule: _gone, ...rest } = placement;
          return next ? { ...rest, schedule: next } : rest;
        }),
      );
    },
    setSchedule: (next) => {
      keep({ items, ...(grid && { grid }), ...(next && { schedule: next }) });
    },
    configure: (id, settings) => {
      write(
        items.map((placement) => (placement.id === id ? { ...placement, settings } : placement)),
      );
    },
  };
}
