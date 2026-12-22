import { useChange } from '@/lib/useChange';

/**
Takes back an entry that was logged: it stays on record as voided and is not counted.
*/
export function useVoidEntry() {
  return useChange('DELETE /goal-entries/{id}', (id: number) => ({ path: { id } }));
}
