import type { GoalEntryLog } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Logs one entry on a goal: an amount, a reading or a tick. The server says no, in words, when the person may not log it.
*/
export function useLogGoalEntry() {
  return useChange('POST /goals/{id}/entries', (given: { id: number; entry: GoalEntryLog }) => ({
    path: { id: given.id },
    body: given.entry,
  }));
}
