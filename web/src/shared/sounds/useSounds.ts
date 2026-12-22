import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { addDays } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { SoundsInput } from '@/lib/wire';

const keys = keysFor('calendar');

/**
The wall's sound settings, read again every minute so quiet hours begin and
end on time.
*/
export function useSounds() {
  return useQuery({
    queryKey: keys.sub('sounds'),
    queryFn: () => api('GET /calendar/sounds'),
    retry: false,
    refetchInterval: 60_000,
  });
}

/**
Saves everything a parent set: mute, quiet hours and every calendar's chime.
*/
export function useSaveSounds() {
  return useChange('PUT /calendar/sounds', (body: SoundsInput) => ({ body }));
}

/**
The events the chime watches: today and tomorrow, asked for only while some
calendar chimes.
*/
export function useChimeEvents(today: Day, isOn: boolean) {
  return useQuery({
    queryKey: keys.sub('chime-events', { from: today }),
    queryFn: () => api('GET /calendar/events', { query: { from: today, to: addDays(today, 1) } }),
    enabled: isOn,
    refetchInterval: 60_000,
  });
}
