import { useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import { readerTurn } from '@/lib/readerTurn';
import { useIsIdle } from './idle/idleState';
import { useRegistry } from './registry';
import { useModuleSwitches } from './useModuleSwitches';
import { useNow } from './useNow';
import { readerOf, useSession } from './useSession';
import { isSavingData, warmableOf, warmBoard } from './warm';

/**
How long the warm pass waits for the main thread to be idle before it starts
anyway.
*/
const IDLE_WAIT_MS = 2000;

/**
Calls `start` once the main thread is idle, or after `IDLE_WAIT_MS` at most.
The answer stops the wait.
*/
function whenIdle(start: () => void): () => void {
  if (typeof requestIdleCallback === 'function') {
    const asked = requestIdleCallback(start, { timeout: IDLE_WAIT_MS });
    return () => {
      cancelIdleCallback(asked);
    };
  }
  const timer = setTimeout(start, IDLE_WAIT_MS);
  return () => {
    clearTimeout(timer);
  };
}

/**
Readies the boards behind the dock so a tap draws one from the cache.

Once the page on the screen has drawn and the main thread is idle, the
boards of the reader's dock tabs are fetched (`warm.ts`), in dock order, one
board at a time. Again after a sign-in (a new reader) and after a wake. Not
while the idle photos show, not when the browser asks to save data, not
before the server has said which pages this reader has, and never for a
page it did not give them. What is warmed stays fresh the usual way: the
events and the routes' tells. No polling.

The answer is a handler for a dock tab's intent (a pointer over it, a focus,
a touch starting): that one board is fetched at once.
*/
export function useWarm(): (to: string) => void {
  const client = useQueryClient();
  const { modules, widget } = useRegistry();
  const said = useModuleSwitches();
  const session = useSession().data;
  const now = useNow();
  const isIdle = useIsIdle();
  const reader = readerOf(session);
  const isParent = session?.role === 'parent';
  // Only what the server said to this reader: until it answers, nothing.
  const boards = said.data ? warmableOf(modules) : [];
  const isWanted = !isIdle && reader !== undefined && boards.length > 0 && !isSavingData();
  const options = { widget, now, isParent };
  const named = boards.map((board) => board.key).join(' ');

  useEffect(() => {
    if (!isWanted) return;
    let isStopped = false;
    const turn = readerTurn(client);
    const run = async () => {
      for (const board of boards) {
        if (isStopped) return;
        await warmBoard(client, board, { ...options, turn, isStopped: () => isStopped });
      }
    };
    const start = () => {
      void run();
    };
    const stopWaiting = whenIdle(start);
    return () => {
      isStopped = true;
      stopWaiting();
    };
    // The pass runs again for a new reader, a wake, or another set of boards;
    // not for each tick of the clock.
    // eslint-disable-next-line react-hooks/exhaustive-deps -- `boards` and `options` are read fresh at the start; `named`, `reader` and `isWanted` say when to run
  }, [client, isWanted, named, reader]);

  return (to: string) => {
    if (!isWanted) return;
    const board = boards.find((each) => each.to === to);
    if (board) void warmBoard(client, board, { ...options, turn: readerTurn(client) });
  };
}
