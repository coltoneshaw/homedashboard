import { useSyncExternalStore } from 'react';
import type { TileSize } from '@/shared/ds';
import type { Placement } from './widget';

const state: { stored: Readonly<Record<string, readonly Placement[]>> } = { stored: {} };
const listeners = new Set<() => void>();

function write(key: string, items: readonly Placement[]) {
  state.stored = { ...state.stored, [key]: items };
  for (const listener of listeners) listener();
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
One board's layout. It lasts while the app is open until the Boards
endpoints exist; the shape of this hook is what they will fill.
*/
export function useBoardLayout(key: string, { defaults, follows }: LayoutOptions): BoardLayout {
  const kept = useSyncExternalStore(subscribe, () => state.stored[key]) ?? defaults;
  const items = follows ? following(kept, follows) : kept;
  return {
    items,
    isFollowing: follows !== undefined,
    has: (id) => items.some((placement) => placement.id === id),
    add: (placement) => {
      if (items.some((each) => each.id === placement.id)) return;
      write(key, [...items, placement]);
    },
    remove: (id) => {
      write(
        key,
        items.filter((placement) => placement.id !== id),
      );
    },
    moveBefore: (id, beforeId) => {
      const moving = items.find((placement) => placement.id === id);
      if (!moving || id === beforeId) return;
      const rest = items.filter((placement) => placement.id !== id);
      const at =
        beforeId === undefined ? -1 : rest.findIndex((placement) => placement.id === beforeId);
      write(key, at === -1 ? [...rest, moving] : [...rest.slice(0, at), moving, ...rest.slice(at)]);
    },
    resize: (id, size) => {
      write(
        key,
        items.map((placement) => (placement.id === id ? { ...placement, size } : placement)),
      );
    },
  };
}
