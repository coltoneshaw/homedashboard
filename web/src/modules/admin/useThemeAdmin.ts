import { useChange } from '@/lib/useChange';
import type { ThemeCopyInput, ThemeCustomInput, ThemeRun } from '@/lib/wire';

/**
What a parent can change about the wall's theme. Each change is the
server's: this screen shows its answer, and every other screen is told.
*/
export function useThemeAdmin() {
  const show = useChange('PUT /themes/shown', (theme: string) => ({ body: { theme } }));
  const follow = useChange('DELETE /themes/shown');
  const run = useChange(
    'PUT /themes/{key}/run',
    ({ key, run }: { key: string; run: ThemeRun }) => ({
      path: { key },
      body: run,
    }),
  );
  const copy = useChange('POST /themes', (body: ThemeCopyInput) => ({ body }));
  const save = useChange(
    'PUT /themes/{key}',
    ({ key, body }: { key: string; body: ThemeCustomInput }) => ({ path: { key }, body }),
  );
  const remove = useChange('DELETE /themes/{key}', (key: string) => ({ path: { key } }));
  const stopRun = useChange('DELETE /themes/{key}/run', (key: string) => ({ path: { key } }));
  return {
    show,
    follow,
    run,
    stopRun,
    copy,
    save,
    remove,
    error: show.error ?? follow.error ?? run.error ?? stopRun.error,
    isBusy:
      show.isPending || follow.isPending || run.isPending || stopRun.isPending || remove.isPending,
  };
}
