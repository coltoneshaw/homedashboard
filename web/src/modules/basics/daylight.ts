import { useQuery } from '@tanstack/react-query';
import { keysFor } from '@/lib/queryKeys';

const basicsKeys = keysFor('basics');

/**
Sunrise and sunset today, in minutes after midnight in the household's zone.
This stands in for the wire type Todd's endpoint (COL-219) will send; when it
merges, `useDaylight` calls the route and returns its type.
*/
export interface Daylight {
  sunrise: number;
  sunset: number;
}

/**
What the seeded household has until the endpoint is merged: up at 7:18, down at 4:21.
*/
export const sampleDaylight: Daylight = { sunrise: 438, sunset: 981 };

export function useDaylight() {
  return useQuery<Daylight>({
    queryKey: basicsKeys.sub('daylight'),
    queryFn: () => Promise.resolve(sampleDaylight),
    staleTime: 60 * 60_000,
  });
}
