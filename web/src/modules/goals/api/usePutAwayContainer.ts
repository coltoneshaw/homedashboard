import { useChange } from '@/lib/useChange';

/**
Puts a container away with everything in it. The server refuses while a goal is still running inside.
*/
export function usePutAwayContainer() {
  return useChange('PUT /goal-containers/{id}/put-away', (id: number) => ({ path: { id } }));
}
