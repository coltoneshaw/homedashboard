import { queryOptions, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import type { Weather } from '@/lib/wire';

const calendarKeys = keysFor('calendar');

/**
The read of the household's weather: what `useWeather` runs and what a board
fetches before it is opened.
*/
export function weatherQuery() {
  return queryOptions<Weather>({
    queryKey: calendarKeys.sub('weather'),
    queryFn: () => api('GET /weather'),
    staleTime: 10 * 60_000,
  });
}

/**
The weather reading for the household.
*/
export function useWeather() {
  return useQuery(weatherQuery());
}
