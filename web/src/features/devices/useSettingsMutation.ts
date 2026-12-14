import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Settings, SettingsInput } from '@/lib/wire';

/**
Saves the household settings. The timezone and the idle time ride in the
session too, so that is asked for again with them.
*/
export function useSettingsMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: SettingsInput) => apiJson<Settings>('PUT', '/settings', input),
    onSuccess: (saved) => {
      client.setQueryData(qk.settings.all(), saved);
      return Promise.all([
        client.invalidateQueries({ queryKey: qk.settings.all() }),
        client.invalidateQueries({ queryKey: qk.session.all() }),
      ]);
    },
  });
}
