import { useChange } from '@/lib/useChange';
import { useAskWho } from '@/shared/board';
import type { ChoreTap } from './useTickChore';

/**
Takes a tick back. The stars go back with it.
*/
export function useChoreUntick() {
  return useChange('DELETE /chores/jobs/{id}/done', ({ jobId, date }: ChoreTap) => ({
    path: { id: jobId },
    query: date === undefined ? {} : { date },
  }));
}

/**
Unticks a job for whoever is here, asking "Who is it?" first when nobody is.
*/
export function useUntickChore() {
  const untick = useChoreUntick();
  const who = useAskWho('untick a job');
  return {
    untick: (tap: ChoreTap) => {
      who.ask(() => {
        untick.mutate(tap);
      });
    },
    dialog: who.dialog,
    isPending: untick.isPending,
    error: untick.error,
  };
}
