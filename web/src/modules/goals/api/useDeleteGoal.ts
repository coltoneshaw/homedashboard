import { useChange } from '@/lib/useChange';

/**
Deletes a goal that has nothing logged. The server refuses one with entries.
*/
export function useDeleteGoal() {
  return useChange('DELETE /goals/{id}', (id: number) => ({ path: { id } }));
}
