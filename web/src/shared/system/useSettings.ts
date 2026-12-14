import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Settings } from '@/lib/wire';

/**
The household's settings: timezone, the day of the weekly reset, dinner time
and how long a screen waits before going home.
*/
export function useSettings() {
  return useQuery({
    queryKey: qk.settings.all(),
    queryFn: () => apiJson<Settings>('GET', '/settings'),
  });
}
