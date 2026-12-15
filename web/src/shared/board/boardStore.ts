import { useSyncExternalStore } from 'react';
import type { BoardItem } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { useSaveBoard, useSavedBoard } from './useSavedBoard';
import type { Placement } from './widget';

const state: { stored: Readonly<Record<string, readonly Placement[]>> } = { stored: {} };
const listeners = new Set<() => void>();

function hold(key: string, items: readonly Placement[]) {
  state.stored = { ...state.stored, [key]: items };
  for (const listener of listeners) listener();
}

/**
Drops the arrangement this screen holds for a board, once the server holds the same one.
*/
function settle(key: string, items: readonly Placement[]) {
  if (state.stored[key] !== items) return;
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
  for (const { id, widget, size, settings } of items) {
    if (isShape(size))
      placements.push({ id, widget, size, ...(settings !== undefined && { settings }) });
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
}

/**
A board's layout and what arranging can do to it.
*/
export interface BoardLayout {
  items: readonly Placement[];
  /**
  True when the tiles follow the board's data, so none can be added or removed.
  */
  isFollowing: boolean;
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
export function useBoardLayout(key: string, { defaults, follows }: LayoutOptions): BoardLayout {
  const here = useSyncExternalStore(subscribe, () => state.stored[key]);
  const saved = useSavedBoard(key);
  const save = useSaveBoard(key);
  const there = saved.data?.isArranged ? placementsOf(saved.data.items) : undefined;
  const kept = here ?? there ?? defaults;
  const items = follows ? following(kept, follows) : kept;
  const write = (next: readonly Placement[]) => {
    hold(key, next);
    save.mutate(
      { items: next.map((placement) => ({ ...placement })) },
      {
        onSuccess: () => {
          settle(key, next);
        },
      },
    );
  };
  return {
    items,
    isFollowing: follows !== undefined,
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
    configure: (id, settings) => {
      write(
        items.map((placement) => (placement.id === id ? { ...placement, settings } : placement)),
      );
    },
  };
}
