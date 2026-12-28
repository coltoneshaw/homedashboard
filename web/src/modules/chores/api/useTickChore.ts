import type { ChoreTickResult } from '@/lib/wire';
import { useChange } from '@/lib/useChange';
import { useAskWho } from '@/shared/board';
import { useOnce } from '../parts/useOnce';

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
Ticks a job for whoever is here. When nobody is, it asks "Who is it?" with faces first; the person picked is then here, and the server credits them; on a locked wall they are picked, not signed in, and named. `personId` is only for a parent naming who gets a grab. `onDone` gets the answer.

On a person's page, pass `pageId`: a parent here who takes a grab names that person, so the stars are theirs. A kid, the bare wall (until someone is here) and a page that is nobody's name no one: the server credits the person who is here. For a job that has an owner the server ignores the name, and an untick names no one.
*/
export function useTickChore(onDone?: (result: ChoreTickResult) => void, pageId?: number) {
  const tick = useChoreTick();
  const who = useAskWho('tick a job');
  const once = useOnce();
  return {
    tick: (tap: ChoreTap) => {
      who.ask((_here, arrived) => {
        once((settled) => {
          const picked = arrived.isPicked === true ? arrived.forId : undefined;
          const named = tap.personId ?? (arrived.isParent ? pageId : picked);
          tick.mutate(named === undefined ? tap : { ...tap, personId: named }, {
            onSuccess: (result) => onDone?.(result),
            ...settled,
          });
        });
      });
    },
    dialog: who.dialog,
    isPending: tick.isPending,
    error: tick.error,
  };
}
