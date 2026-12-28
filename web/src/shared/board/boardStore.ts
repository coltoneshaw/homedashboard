import { useState, useSyncExternalStore } from 'react';
import { ApiError } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { BoardItem, Schedule } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { useResetBoard, useSaveBoard, useSaveBoardAs, useSavedBoard } from './useSavedBoard';
import { offeredSizes } from './nearestSize';
import { useRegistry } from './registry';
import { useAskAgain } from './useAskAgain';
import type { Placement, TileWhen } from './widget';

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
Drops whatever arrangement this screen holds for a board.
*/
function drop(key: string) {
  if (state.stored[key] === undefined) return;
  state.stored = Object.fromEntries(Object.entries(state.stored).filter(([each]) => each !== key));
  for (const listener of listeners) listener();
}

/**
Drops the arrangement this screen holds for a board, once the server holds the same one.
*/
function settle(key: string, held: Held) {
  if (state.stored[key] === held) drop(key);
}

const SHAPE = /^[12346]x[123]$/;

function isShape(size: string): size is TileSize {
  return SHAPE.test(size);
}

/**
A saved board as placements. A tile whose shape this build does not know is left off.
*/
export function placementsOf(items: readonly BoardItem[]): readonly Placement[] {
  const placements: Placement[] = [];
  for (const { id, widget, size, settings, schedule, showWhen, shown, isRowStart } of items) {
    if (isShape(size))
      placements.push({
        id,
        widget,
        size,
        ...(settings !== undefined && { settings }),
        ...(schedule && { schedule }),
        ...(showWhen && { showWhen }),
        ...(shown && { shown }),
        ...(isRowStart && { isRowStart }),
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
  Tiles for things that came into being, each with the moment (RFC3339) it did. On a board
  that has been arranged, one made after the board was last saved and not on it yet is shown
  after the saved tiles; one made before was left off on purpose and stays off. Nothing is
  written until someone arranges: every save then sends the board as drawn, these included.
  A board nobody has arranged shows `defaults` and ignores this.
  */
  added?: readonly { placement: Placement; madeAt: string }[];
  /**
  Says a tile's thing is gone (a goal deleted or closed): such a tile is not drawn and the
  next save leaves it out. Left out, every tile is drawn.
  */
  isGone?: (placement: Placement) => boolean;
  /**
  Tiles the board always carries: nobody can take one off it. A kept tile
  missing from the arrangement in force is put first, in this order; one
  that is there keeps the place, shape and settings it was given. Ignored
  when `follows` is given.
  */
  keeps?: readonly Placement[];
  /**
  The key of the board this one starts from: its template. A board nobody
  has arranged shows the template's stored arrangement, on the template's
  grid, before it falls back to `defaults`. The first change made on it
  saves the whole list under its own key, and from then on it keeps its own.
  */
  startsFrom?: string;
  /**
  Puts this board's own thing into the template's tiles: the template is
  shared by every board of its kind, so a tile there that names one thing
  names the thing of whichever board saved it.
  */
  rewrite?: (template: readonly Placement[]) => readonly Placement[];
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
  True for a tile the board keeps: it can be moved and resized, never removed.
  */
  isKept: (id: string) => boolean;
  /**
  Whether whoever is at this screen may arrange the board: the server's
  answer, never this screen's guess. A parent may arrange any board, and a
  person their own page unless a parent has locked it. False until the
  server has said; true on a screen with no server to ask, which arranges
  for itself and saves nothing.
  */
  canArrange: boolean;
  /**
  A parent has locked this person's page, as the server says. Only that
  page; every other board answers false.
  */
  isLocked: boolean;
  /**
  The server does not send this board to this reader (404): the page is not
  theirs to open. An unarranged board is not this; it answers isArranged false.
  */
  isNotFound: boolean;
  /**
  The server has answered for this board, or failed to. Until then a board
  mounts none of its tiles: a page that turns out not to be this reader's
  (404) reads nothing for them.
  */
  isAnswered: boolean;
  /**
  Asks the server for this board again (the way out of a board that waits for its answer).
  */
  retry: () => void;
  /**
  Someone arranged this board (here, saved, or the template it starts from):
  its sizes and order are theirs, and a fitted board draws them as set.
  False while it shows its defaults.
  */
  isArranged: boolean;
  has: (id: string) => boolean;
  /**
  The gallery of widgets is open over this board. Its Add a widget square and the arrange
  pill's Add a tile open the same one, so a tile is set up and announced the same way.
  */
  isPicking: boolean;
  setPicking: (isOpen: boolean) => void;
  add: (placement: Placement) => void;
  remove: (id: string) => void;
  /**
  Moves a tile to just before another one, or to the end.
  */
  moveBefore: (id: string, beforeId?: string) => void;
  resize: (id: string, size: TileSize) => void;
  /**
  Makes a tile begin a row, or go back to following the tile before it.
  */
  setRowStart: (id: string, isRowStart: boolean) => void;
  /**
  Keeps a tile's own settings: whatever its widget's settings panel gave.
  */
  configure: (id: string, settings: unknown) => void;
  /**
  Saves these tiles, on this board's grid, as another board's arrangement:
  makes them the template every board that starts from it shows.
  */
  saveAs: (key: string, items: readonly Placement[]) => void;
  /**
  Forgets how this board was arranged, here and on the server, so it shows
  its starting layout again: its template's, or its defaults.
  */
  reset: () => void;
  /**
  Whether whoever is at this screen may arrange the board this one starts
  from, as the server answered for it. False with no template, and until
  the server has said.
  */
  canArrangeTemplate: boolean;
  /**
  Sets when a tile shows, or with nothing given makes it always shown.
  */
  setTileSchedule: (id: string, when: TileWhen) => void;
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
The tiles of things made after the board was last saved, after those it has. Without a save stamp nothing is newer.
*/
function withNewer(
  items: readonly Placement[],
  added: readonly { placement: Placement; madeAt: string }[],
  savedAt: string | undefined,
): readonly Placement[] {
  if (savedAt === undefined || added.length === 0) return items;
  const saved = Date.parse(savedAt);
  const fresh = added.filter(
    ({ placement, madeAt }) =>
      Date.parse(madeAt) > saved && items.every((each) => each.id !== placement.id),
  );
  return fresh.length === 0 ? items : [...items, ...fresh.map(({ placement }) => placement)];
}

/**
The arrangement in force with every kept tile on it: those it lacks go first.
*/
function keeping(items: readonly Placement[], keeps: readonly Placement[]): readonly Placement[] {
  const missing = keeps.filter((kept) => items.every((placement) => placement.id !== kept.id));
  return missing.length === 0 ? items : [...missing, ...items];
}

/**
One board's layout. The server keeps it for every screen; a board nobody
has arranged shows `defaults`. A change shows here at once and is saved
behind it. Until the save lands, or when there is no server to take it, this
screen keeps showing what was arranged on it.
*/
export function useBoardLayout(
  key: string,
  {
    defaults,
    follows,
    added = [],
    isGone,
    keeps = [],
    startsFrom,
    rewrite,
    grid: startingGrid,
  }: LayoutOptions,
): BoardLayout {
  const registry = useRegistry();
  const askAgain = useAskAgain();
  const here = useSyncExternalStore(subscribe, () => state.stored[key]);
  // Whose gallery is open is this layout's own: a sheet over a page of the same board opens only its own.
  const [isPicking, setPicking] = useState(false);
  const saved = useSavedBoard(key);
  const template = useSavedBoard(startsFrom ?? key, { isWanted: startsFrom !== undefined });
  const save = useSaveBoard(key);
  const saveAs = useSaveBoardAs();
  const reset = useResetBoard(key);
  const there: Held | undefined = saved.data?.isArranged
    ? {
        items: placementsOf(saved.data.items),
        ...(saved.data.grid && { grid: saved.data.grid }),
        ...(saved.data.schedule && { schedule: saved.data.schedule }),
      }
    : undefined;
  const shared = startsFrom === undefined ? undefined : template.data;
  const started: Held | undefined = shared?.isArranged
    ? {
        items: rewrite ? rewrite(placementsOf(shared.items)) : placementsOf(shared.items),
        ...(shared.grid && { grid: shared.grid }),
      }
    : undefined;
  const inForce: Held = here ??
    there ??
    started ?? { items: defaults, ...(startingGrid && { grid: startingGrid }) };
  // Nothing is saved for a kept tile put back: the next change saves it with the rest.
  const arranged = follows ? following(inForce.items, follows) : keeping(inForce.items, keeps);
  // While a change of this screen's is held, it is the whole board as drawn: nothing is added to it.
  const current = isGone ? arranged.filter((placement) => !isGone(placement)) : arranged;
  const newest =
    there && here === undefined ? withNewer(current, added, saved.data?.savedAt) : current;
  // What is drawn is what a write saves: a size its widget no longer offers is the nearest offered
  // one (`offeredSizes`) in both, and the saved layout is only rewritten when a parent arranges.
  const items = offeredSizes(newest, (widget) => registry.widget(widget)?.sizes);
  const isKept = (id: string) => !follows && keeps.some((placement) => placement.id === id);
  const { grid, schedule } = inForce;
  const failed = save.error ?? saveAs.error ?? reset.error;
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
    isKept,
    canArrange: saved.data?.canArrange ?? false,
    isLocked: saved.data?.isLocked ?? false,
    isNotFound: saved.error instanceof ApiError && saved.error.status === 404,
    isAnswered: saved.data !== undefined || saved.isError,
    retry: () => {
      askAgain([qk.dashboard.detail(key)]);
    },
    isArranged: (here ?? there ?? started) !== undefined,
    canArrangeTemplate: shared?.canArrange ?? false,
    ...(failed && { saveError: failed.message }),
    has: (id) => items.some((placement) => placement.id === id),
    isPicking,
    setPicking,
    add: (placement) => {
      if (items.some((each) => each.id === placement.id)) return;
      write([...items, placement]);
    },
    remove: (id) => {
      if (isKept(id)) return;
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
    setRowStart: (id, isRowStart) => {
      write(
        items.map((placement) => {
          if (placement.id !== id) return placement;
          const { isRowStart: _was, ...rest } = placement;
          return isRowStart ? { ...rest, isRowStart } : rest;
        }),
      );
    },
    setTileSchedule: (id, { schedule: next, showWhen }) => {
      write(
        items.map((placement) => {
          if (placement.id !== id) return placement;
          // A new number has no answer yet: the tile shows until the server says.
          const { schedule: _gone, showWhen: _off, shown: _stale, ...rest } = placement;
          return { ...rest, ...(next && { schedule: next }), ...(showWhen && { showWhen }) };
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
    saveAs: (other, tiles) => {
      saveAs.mutate({
        key: other,
        input: { items: tiles.map((placement) => ({ ...placement })), ...(grid && { grid }) },
      });
    },
    reset: () => {
      drop(key);
      reset.mutate();
    },
  };
}
