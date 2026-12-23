import type { Photo, Slot } from './collage';

/**
Where a picture stands: loading, ready to draw (loaded and decoded), or
failed.
*/
export type PictureState = 'loading' | 'ready' | 'failed';

/**
The pictures one idle screen has asked for, each loaded and decoded once,
off screen, before any slot draws it. A slot never shows a picture this does
not call ready, so nothing turns over to a blank box.
*/
export interface Pictures {
  /**
  Where a picture stands; undefined when nobody has asked for it yet.
  */
  stateOf: (source: string) => PictureState | undefined;
  /**
  Starts the picture loading (once) and resolves true when it is ready,
  false when it failed.
  */
  load: (source: string) => Promise<boolean>;
  /**
  Forgets every picture but these: the ones the wall shows or wants now. A
  photo that comes round again later is loaded and decoded afresh, since a
  small wall may have let its decoded picture go.
  */
  keep: (sources: readonly string[]) => void;
  subscribe: (listener: () => void) => () => void;
  /**
  Counts up whenever a picture changes state, for `useSyncExternalStore`.
  */
  version: () => number;
}

/**
Resolves once the picture is decoded and ready to draw. A browser that
cannot say resolves at once.
*/
async function decoded(source: string) {
  const image = new Image();
  image.src = source;
  if (typeof image.decode !== 'function') return;
  await image.decode();
}

/**
A new, empty set of pictures for one idle screen.
*/
export function createPictures(): Pictures {
  const states = new Map<string, PictureState>();
  const loads = new Map<string, Promise<boolean>>();
  const listeners = new Set<() => void>();
  let count = 0;
  // Which load of each picture counts: a picture forgotten while it loaded
  // stays forgotten, and an old load never settles a newer one.
  const tickets = new Map<string, symbol>();
  const settle = (source: string, state: PictureState, ticket: symbol) => {
    if (tickets.get(source) !== ticket) return;
    states.set(source, state);
    count += 1;
    for (const listener of listeners) listener();
  };
  return {
    stateOf: (source) => states.get(source),
    load: (source) => {
      const held = loads.get(source);
      if (held) return held;
      states.set(source, 'loading');
      const ticket = Symbol(source);
      tickets.set(source, ticket);
      const loading = (async () => {
        try {
          await decoded(source);
        } catch {
          settle(source, 'failed', ticket);
          return false;
        }
        settle(source, 'ready', ticket);
        return true;
      })();
      loads.set(source, loading);
      return loading;
    },
    keep: (sources) => {
      const kept = new Set(sources);
      for (const source of loads.keys()) {
        if (kept.has(source)) continue;
        loads.delete(source);
        states.delete(source);
        tickets.delete(source);
      }
    },
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    version: () => count,
  };
}

/**
The size of the picture a slot asks the server for: the big one is large,
the small squares and talls are small, the wide ones in between.
*/
function sizeFor(slot: Slot) {
  if (slot.isBig) return 'large';
  return slot.shape === 'wide' ? 'medium' : 'small';
}

/**
The address of the picture a slot draws for a photo.
*/
export function sourceOf(photo: Photo, slot: Slot) {
  return `${photo.url}?size=${sizeFor(slot)}`;
}
