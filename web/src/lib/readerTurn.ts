import type { QueryClient } from '@tanstack/react-query';

/**
How many times the person signed in at this screen has changed, per client.
Every drop of what a reader was sent (`dropWhatTheyWereSent`) starts a new
turn. A write, or a read that writes the cache by itself, notes the turn
when it starts and writes nothing when it ends in another: its answer was
for whoever was here before.
*/
const turns = new WeakMap<QueryClient, number>();

/**
The turn this client is in now.
*/
export function readerTurn(client: QueryClient): number {
  return turns.get(client) ?? 0;
}

/**
Starts a new turn: someone else is the reader now.
*/
export function nextReaderTurn(client: QueryClient): void {
  turns.set(client, readerTurn(client) + 1);
}
