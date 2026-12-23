import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { IdleSettings } from '@/lib/wire';

/**
How the idle wall plays the album: its pace, its order and how dim it is.
*/
export function useIdleSettings() {
  return useQuery({
    queryKey: qk.idle.sub('settings'),
    queryFn: () => api('GET /idle/settings'),
    retry: false,
  });
}

/**
Changes the brightness the idle photos play at. The server takes every idle
setting at once, so the others go back as they were read.
*/
export function useSaveDimPercent() {
  return useChange(
    'PUT /idle/settings',
    ({ held, dimPercent }: { held: IdleSettings; dimPercent: number }) => ({
      body: { ...held, dimPercent },
    }),
  );
}
