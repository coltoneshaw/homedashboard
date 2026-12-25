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
