import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { useChange } from '@/lib/useChange';
import { houseKeys } from './useHouse';

/**
Every thing in the house a parent can mark as asking for a PIN, gone ones
included. Parents only: the server refuses anyone else.
*/
export function useHouseThings() {
  return useQuery({
    queryKey: houseKeys.sub('things'),
    queryFn: () => api('GET /house/things'),
    select: (list) => list.things,
  });
}

/**
Marks a thing as asking for a parent's PIN, or not. Clearing it on a lock,
the garage or the heating takes the PIN on the write itself, which the
platform's pad asks for.
*/
export function useSetNeedsPin() {
  return useChange('PUT /house/things/{id}', (given: { id: string; needsPin: boolean }) => ({
    path: { id: given.id },
    body: { needsPin: given.needsPin },
  }));
}

/**
Every area of the house with whether one vacuum offers to clean it. Parents
only.
*/
export function useVacuumRooms(id: string) {
  return useQuery({
    queryKey: houseKeys.sub(`vacuum-rooms-${id}`),
    queryFn: () => api('GET /house/vacuums/{id}/rooms', { path: { id } }),
  });
}

/**
Sets which areas a vacuum offers to clean.
*/
export function useSetVacuumRooms() {
  return useChange('PUT /house/vacuums/{id}/rooms', (given: { id: string; roomIds: string[] }) => ({
    path: { id: given.id },
    body: { roomIds: given.roomIds },
  }));
}

/**
Picks a camera as a vacuum's map.
*/
export function usePickVacuumMap() {
  return useChange('PUT /house/vacuums/{id}/map', (given: { id: string; cameraId: string }) => ({
    path: { id: given.id },
    body: { cameraId: given.cameraId },
  }));
}

/**
Takes a vacuum's map away.
*/
export function useClearVacuumMap() {
  return useChange('DELETE /house/vacuums/{id}/map', (id: string) => ({ path: { id } }));
}
