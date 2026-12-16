import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { Settings } from '@/lib/wire';

/**
The household's settings: its zone, the day of the weekly reset, dinner
time and how long a screen waits before it forgets who is here.
*/
export function useHousehold() {
  return useQuery({
    queryKey: qk.settings.all(),
    queryFn: () => api('GET /settings'),
  });
}

/**
Changes the seconds a screen waits before it forgets who is here. The
server takes every setting at once, so the others go back as they were
read. Every screen reads its session again and its timer follows.
*/
export function useSaveIdleSeconds() {
  return useChange(
    'PUT /settings',
    ({ held, idleSeconds }: { held: Settings; idleSeconds: number }) => ({
      body: {
        timezone: held.timezone,
        resetWeekday: held.resetWeekday,
        dinnerTime: held.dinnerTime,
        idleSeconds,
      },
    }),
  );
}
