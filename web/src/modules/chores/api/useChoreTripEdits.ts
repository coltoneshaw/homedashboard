import { useChange } from '@/lib/useChange';
import type { ChoreTripInput } from '@/lib/wire';

/**
Adds a trip. A parent's write.
*/
export function useAddChoreTrip() {
  return useChange('POST /chores/trips', (body: ChoreTripInput) => ({ body }));
}

/**
Changes a trip: every field, sent whole.
*/
export function useChangeChoreTrip() {
  return useChange('PUT /chores/trips/{id}', (given: { id: number; trip: ChoreTripInput }) => ({
    path: { id: given.id },
    body: given.trip,
  }));
}

/**
Removes a trip. Its jobs go back to who had them.
*/
export function useRemoveChoreTrip() {
  return useChange('DELETE /chores/trips/{id}', (id: number) => ({ path: { id } }));
}
