import { useQuery } from '@tanstack/react-query';
import { keysFor } from '@/lib/queryKeys';
import { sampleReading } from './weatherReading';
import type { WeatherReading } from './weatherReading';

const calendarKeys = keysFor('calendar');

/**
The weather reading for the household. Until the weather endpoint (COL-219)
merges, this answers with the seeded sample; then only `queryFn` changes to
`api('GET /weather')`.
*/
export function useWeather() {
  return useQuery<WeatherReading>({
    queryKey: calendarKeys.sub('weather'),
    queryFn: () => Promise.resolve(sampleReading),
    staleTime: 10 * 60_000,
  });
}
