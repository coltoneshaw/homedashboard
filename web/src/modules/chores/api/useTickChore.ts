import { useRef } from 'react';
import type { ChoreTickResult } from '@/lib/wire';
import { useChange } from '@/lib/useChange';
import { useAskWho } from '@/shared/board';

/**
What a tick or an untick is given: the job, the day when it is not today, and, for a parent ticking a grab for somebody, who gets the stars.
*/
export interface ChoreTap {
  jobId: number;
  date?: string;
  personId?: number;
}

function ask({ jobId, date, personId }: ChoreTap) {
  return {
    path: { id: jobId },
    query: date === undefined ? {} : { date },
    body: personId === undefined ? {} : { personId },
  };
}

/**
Ticks a job done. The answer carries the job as it now stands, the stars it added and the new balance. What the server tells (`chores`, `todos`, `stars`) is read again.
*/
export function useChoreTick() {
  return useChange('PUT /chores/jobs/{id}/done', ask);
}

/**
Ticks a job for whoever is here. When nobody is, it asks "Who is it?" with faces first; the person picked is then here, and the server credits them. `personId` is only for a parent naming who gets a grab. `onDone` gets the answer.
*/
export function useTickChore(onDone?: (result: ChoreTickResult) => void) {
  const tick = useChoreTick();
  const who = useAskWho('tick a job');
  // A second tap before the first is answered is not sent: pending state reaches the screen a beat late.
  const sending = useRef(false);
  return {
    tick: (tap: ChoreTap) => {
      who.ask(() => {
        if (sending.current) return;
        sending.current = true;
        tick.mutate(tap, {
          onSuccess: (result) => onDone?.(result),
          onSettled: () => {
            sending.current = false;
          },
        });
      });
    },
    dialog: who.dialog,
    isPending: tick.isPending,
    error: tick.error,
  };
}
