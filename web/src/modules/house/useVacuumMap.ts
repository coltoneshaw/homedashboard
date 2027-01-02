import { useQuery } from '@tanstack/react-query';
import { apiBlob } from '@/lib/api';
import { houseKeys } from './useHouse';

/**
How often a vacuum's map is asked for again while the pop-out is open. The
server keeps one for a few seconds, so asking faster only asks for the same.
*/
const MAP_EVERY = 10_000;

/**
A vacuum's map picture, asked for only while `isWatched` (the pop-out is
open) and again every 10 seconds. The answer is the picture's bytes.
*/
export function useVacuumMap(id: string, isWatched: boolean) {
  return useQuery({
    queryKey: houseKeys.sub('vacuum-map', { id }),
    queryFn: () => apiBlob('GET /house/vacuums/{id}/map', { path: { id } }),
    enabled: isWatched,
    refetchInterval: isWatched ? MAP_EVERY : false,
    staleTime: MAP_EVERY,
    gcTime: 0,
    retry: false,
  });
}
