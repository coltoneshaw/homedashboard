import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { minutesOf } from '@/lib/dates';
import { keysFor } from '@/lib/queryKeys';
import type { Sun } from '@/lib/wire';

const basicsKeys = keysFor('basics');

/**
Sunrise and sunset today, in minutes after midnight in the household's zone.
*/
export interface Daylight {
  sunrise: number;
  sunset: number;
}

/**
What the sample household's day looks like: up at 7:18, down at 4:21.
*/
export const sampleDaylight: Daylight = { sunrise: 438, sunset: 981 };

/**
Reads the server's sun times in the household's zone: `null` when no place
is set, or when the sun does not rise or set today, and the bar is then not
drawn.
*/
export function daylightFrom(sun: Sun, timezone: string): Daylight | null {
  if (!sun.configured || sun.polar) return null;
  return {
    sunrise: minutesOf(sun.sunrise, timezone),
    sunset: minutesOf(sun.sunset, timezone),
  };
}

/**
Today's sun times for the household's place, kept for an hour.
*/
export function useSun() {
  return useQuery<Sun>({
    queryKey: basicsKeys.sub('sun'),
    queryFn: () => api('GET /sun'),
    staleTime: 60 * 60_000,
  });
}
