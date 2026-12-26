import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import { useSession } from '../useSession';

/**
True while the house is away and this screen is a wall: the wall shows only
the clock, and the server hides everything else from it.
*/
export function useIsAwayWall() {
  const session = useSession().data;
  return session?.away === true && session.deviceKind === 'wall';
}

/**
Whether this screen may offer Away: a wall, where the pad asks a parent, or
a parent signed in on a phone or a computer.
*/
export function useCanSetAway() {
  const session = useSession().data;
  return session?.deviceKind === 'wall' || session?.role === 'parent';
}

/**
The house's away state (GET /away): on or off, since when and who set it.
Kept under the session's key, so the session topic reads it again.
*/
export function useAway() {
  return useQuery({
    queryKey: qk.session.sub('away'),
    queryFn: () => api('GET /away'),
  });
}

/**
Turns away on or off (PUT /away). Off always asks a parent's PIN: the
server says so and the pad asks.
*/
export function useSetAway() {
  return useChange('PUT /away', (isAway: boolean) => ({ body: { away: isAway } }));
}
