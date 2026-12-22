import { useRef } from 'react';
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
  // A second tap before the first is answered is not sent: pending state reaches the screen a beat late.
  const sending = useRef(false);
  return {
    untick: (tap: ChoreTap) => {
      who.ask(() => {
        if (sending.current) return;
        sending.current = true;
        untick.mutate(tap, {
          onSettled: () => {
            sending.current = false;
          },
        });
      });
    },
    dialog: who.dialog,
    isPending: untick.isPending,
    error: untick.error,
  };
}
