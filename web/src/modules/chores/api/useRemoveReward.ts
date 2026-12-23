import { useChange } from '@/lib/useChange';

/**
Removes a reward. A reward kids have already bought is refused in the server's words.
*/
export function useRemoveReward() {
  return useChange('DELETE /rewards/{id}', (id: number) => ({ path: { id } }));
}
