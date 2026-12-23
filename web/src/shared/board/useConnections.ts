import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { remember, remembered } from '@/lib/remembered';
import type { ConnectionState } from '@/lib/wire';

const REMEMBERED = 'wall.connections';

/**
What the server last said to this screen, if it is still in a shape this
build reads.
*/
function lastSaid(): readonly ConnectionState[] | undefined {
  try {
    const kept: unknown = JSON.parse(remembered(REMEMBERED) ?? 'null');
    if (!Array.isArray(kept)) return undefined;
    const isState = (each: unknown): each is ConnectionState =>
      typeof each === 'object' && each !== null && 'key' in each && 'state' in each;
    return kept.every((each) => isState(each)) ? kept : undefined;
  } catch {
    return undefined;
  }
}

/**
Every outside system and whether it is on, for any reader: the same state
Admin reads, cut to the key and the state. It refetches when an integration
changes, so a widget leaves or returns without a reload.
*/
function useConnectionStates() {
  return useQuery({
    queryKey: qk.integrations.sub('states'),
    queryFn: async () => {
      const list = await api('GET /integrations/states');
      remember(REMEMBERED, JSON.stringify(list.states));
      return list;
    },
    // A screen with no server behind it has every connection on, at once.
    retry: false,
    staleTime: 30_000,
  });
}

/**
The connections as the server says they are. Until it answers, what it last
said to this screen. Undefined when there is no server: nothing is hidden.
*/
export function useConnectionsSaid(): readonly ConnectionState[] | undefined {
  const states = useConnectionStates();
  if (states.data) return states.data.states;
  return states.isPending ? lastSaid() : undefined;
}

/**
Whether a connection is on. Set up and not tried yet counts as on; failing
counts as on too, so its widgets stay and show the error.
*/
export function isConnectionOn(state: string | undefined): boolean {
  return (
    state === 'ready' || state === 'connected' || state === 'failing' || state === 'needs_choice'
  );
}
