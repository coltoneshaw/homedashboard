import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { Settings, SettingsInput } from '@/lib/wire';

/**
The household's settings: its zone, the day of the weekly reset, dinner
time, how long a screen waits before it forgets who is here, and its place
when the reader is a parent.
*/
export function useHousehold() {
  return useQuery({
    queryKey: qk.settings.list(),
    queryFn: () => api('GET /settings'),
    retry: false,
  });
}

/**
Changes the seconds a screen waits before it forgets who is here. The
server takes every setting at once, so the others go back as they were
read; the place is left out, so the stored one is kept. Every screen reads
its session again and its timer follows.
*/
export function useSaveIdleSeconds() {
  return useChange(
    'PUT /settings',
    ({ held, idleSeconds }: { held: Settings; idleSeconds: number }) => ({
      body: {
        householdName: held.householdName,
        timezone: held.timezone,
        resetWeekday: held.resetWeekday,
        dinnerTime: held.dinnerTime,
        idleSeconds,
      },
    }),
  );
}

/**
Saves the household's settings. The server replaces the whole record, so
the caller always sends every field, the place included.
*/
export function useSaveHousehold() {
  return useChange('PUT /settings', (body: SettingsInput) => ({ body }));
}
