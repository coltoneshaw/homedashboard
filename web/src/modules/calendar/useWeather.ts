import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import type { Weather } from '@/lib/wire';

const calendarKeys = keysFor('calendar');

/**
The weather reading for the household.
*/
export function useWeather() {
  return useQuery<Weather>({
    queryKey: calendarKeys.sub('weather'),
    queryFn: () => api('GET /weather'),
    staleTime: 10 * 60_000,
  });
}
