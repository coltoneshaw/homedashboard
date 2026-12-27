import type { OutputAsk } from './wire';

/**
Turns a board's asks into the `ask` query value of GET /outputs/read:
one JSON array of 1 to 32 asks.
*/
export function outputAsks(asks: readonly OutputAsk[]): { ask: string } {
  return { ask: JSON.stringify(asks) };
}
