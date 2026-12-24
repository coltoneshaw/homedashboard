import { hashKey } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';
import { readerTurn } from '@/lib/readerTurn';
import { placementsOf } from './boardStore';
import type { Module } from './module';
import { savedBoardQuery } from './useSavedBoard';
import type { Now } from './useNow';
import type { Placement, TileRead, Widget } from './widget';

/**
How many reads the warm pass has on their way at once, per client, whatever
asked for them (the pass, a tab's intent): few, so the page on the screen
and the server never wait behind it.
*/
const MOST_AT_ONCE = 2;

/**
The reads each client has on their way, and those waiting for a place.
*/
const places = new WeakMap<QueryClient, { taken: number; waiting: (() => void)[] }>();

/**
Runs `ask` once fewer than `MOST_AT_ONCE` warm reads are on their way for
this client.
*/
async function inTurn(client: QueryClient, ask: () => Promise<void>): Promise<void> {
  let held = places.get(client);
  if (!held) {
    held = { taken: 0, waiting: [] };
    places.set(client, held);
  }
  const line = held;
  if (line.taken >= MOST_AT_ONCE) {
    await new Promise<void>((resolve) => {
      line.waiting.push(resolve);
    });
  } else line.taken += 1;
  try {
    await ask();
  } finally {
    const next = line.waiting.shift();
    if (next) next();
    else line.taken -= 1;
  }
}

/**
A board a reader's dock offers: the page's address, its key and the tiles it
starts with.
*/
export interface Warmable {
  to: string;
  key: string;
  defaults: readonly Placement[];
}

/**
The boards behind a reader's dock, in dock order. Only what the dock shows:
the server's list of pages for this reader (`GET /modules`) is what made the
dock, so a page they may not open is never among them.
*/
export function warmableOf(modules: readonly Module[]): readonly Warmable[] {
  return modules.flatMap((module) => {
    const to = module.nav?.to;
    const board = module.routes?.find((route) => route.path === to)?.board;
    return to !== undefined && board ? { to, ...board } : [];
  });
}

/**
Whether the browser asks for less data: then nothing is fetched ahead.
*/
export function isSavingData(): boolean {
  const connection: unknown = Reflect.get(navigator, 'connection');
  return (
    typeof connection === 'object' &&
    connection !== null &&
    Reflect.get(connection, 'saveData') === true
  );
}

interface WarmOptions {
  widget: (id: string) => Widget | undefined;
  now: Now;
  /**
  The reader turn the pass belongs to (`lib/readerTurn`). It stops, and
  starts nothing more, once the turn has changed.
  */
  turn: number;
  /**
  Says the pass is no longer wanted: the page went, the screen went idle.
  */
  isStopped?: () => boolean;
}

/**
Fetches what a board's tiles read on their first draw, so the board is drawn
from the cache when it is opened: its arrangement first, then each tile's
reads, at most two at a time. A read already fresh is not asked again, so a
second pass costs nothing. Everything is asked as the reader the screen is
now, and nothing after the reader changes: a read in flight then is called
off by the drop (`forget.ts`).
*/
export async function warmBoard(
  client: QueryClient,
  board: Warmable,
  { widget, now, turn, isStopped = () => false }: WarmOptions,
): Promise<void> {
  const isOver = () => isStopped() || readerTurn(client) !== turn;
  if (isOver()) return;
  let placements = board.defaults;
  try {
    const saved = await client.query({ ...savedBoardQuery(board.key), retry: false });
    if (saved.isArranged) placements = placementsOf(saved.items);
  } catch {
    // The board's own read says what went wrong when it is opened.
  }
  if (isOver()) return;
  // Each read once, however many tiles share it.
  const named = new Set<string>();
  const waiting: TileRead[] = [];
  for (const placement of placements) {
    // The registry holds only the widgets the server sent this reader: one it
    // left out is never asked for.
    const each = widget(placement.widget);
    if (!each) continue;
    for (const read of readsOf(each, placement, now)) {
      const name = hashKey(read.queryKey);
      if (named.has(name)) continue;
      named.add(name);
      waiting.push(read);
    }
  }
  await Promise.all(
    waiting.map((read) =>
      inTurn(client, async () => {
        if (isOver()) return;
        try {
          await read.fetch(client);
        } catch {
          // A read that fails says so when its tile is drawn.
        }
      }),
    ),
  );
}

/**
What one tile reads, or nothing when its `reads` fails: the tile says what
went wrong when it is drawn.
*/
function readsOf(widget: Widget, placement: Placement, now: Now): readonly TileRead[] {
  try {
    return widget.readsFor(placement, now);
  } catch {
    return [];
  }
}
