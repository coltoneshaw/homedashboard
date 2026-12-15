import { useMutation, useQueryClient } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { ThemeRun } from '@/lib/wire';

/**
What a parent can change about the wall's theme. Each change is the
server's: this screen shows its answer, and every other screen is told.
*/
export function useThemeAdmin() {
  const client = useQueryClient();
  const settle = { onSettled: () => client.invalidateQueries({ queryKey: qk.themes.all() }) };
  const show = useMutation({
    mutationFn: (theme: string) => api('PUT /themes/shown', { body: { theme } }),
    ...settle,
  });
  const follow = useMutation({
    mutationFn: () => api('DELETE /themes/shown'),
    ...settle,
  });
  const run = useMutation({
    mutationFn: ({ key, run }: { key: string; run: ThemeRun }) =>
      api('PUT /themes/{key}/run', { path: { key }, body: run }),
    ...settle,
  });
  const stopRun = useMutation({
    mutationFn: (key: string) => api('DELETE /themes/{key}/run', { path: { key } }),
    ...settle,
  });
  return {
    show,
    follow,
    run,
    stopRun,
    error: show.error ?? follow.error ?? run.error ?? stopRun.error,
    isBusy: show.isPending || follow.isPending || run.isPending || stopRun.isPending,
  };
}
