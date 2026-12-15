import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiJson, apiVoid } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { ThemeRun, Themes, ThemeShownInput } from '@/lib/wire';

/**
What a parent can change about the wall's theme. Each change is the
server's: this screen shows its answer, and every other screen is told.
*/
export function useThemeAdmin() {
  const client = useQueryClient();
  const settle = { onSettled: () => client.invalidateQueries({ queryKey: qk.themes.all() }) };
  const show = useMutation({
    mutationFn: (theme: string) =>
      apiJson<Themes>('PUT', '/themes/shown', { theme } satisfies ThemeShownInput),
    ...settle,
  });
  const follow = useMutation({
    mutationFn: () => apiVoid('DELETE', '/themes/shown'),
    ...settle,
  });
  const run = useMutation({
    mutationFn: ({ key, run }: { key: string; run: ThemeRun }) =>
      apiJson<Themes>('PUT', `/themes/${encodeURIComponent(key)}/run`, run),
    ...settle,
  });
  const stopRun = useMutation({
    mutationFn: (key: string) => apiVoid('DELETE', `/themes/${encodeURIComponent(key)}/run`),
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
