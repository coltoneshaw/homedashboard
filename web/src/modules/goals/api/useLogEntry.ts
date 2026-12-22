import type { GoalEntryLog } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Logs one entry on a goal: a tick, an amount or a reading. The server says who may, and its refusal is the mutation's error.
*/
export function useLogEntry() {
  return useChange('POST /goals/{id}/entries', (given: { id: number; entry: GoalEntryLog }) => ({
    path: { id: given.id },
    body: given.entry,
  }));
}
