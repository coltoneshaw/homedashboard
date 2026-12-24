import { useChange } from '@/lib/useChange';

/**
Brings a container back that was put away itself. Its goals stay as they were.
*/
export function useBringBackContainer() {
  return useChange('DELETE /goal-containers/{id}/put-away', (id: number) => ({ path: { id } }));
}
