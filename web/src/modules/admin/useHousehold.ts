import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { SettingsInput } from '@/lib/wire';

/**
The household's settings, with its place when the reader is a parent.
*/
export function useHousehold() {
  return useQuery({
    queryKey: qk.settings.list(),
    queryFn: () => api('GET /settings'),
    retry: false,
  });
}

/**
Saves the household's settings. The server replaces the whole record, so
the caller always sends every field, the place included.
*/
export function useSaveHousehold() {
  return useChange('PUT /settings', (body: SettingsInput) => ({ body }));
}
