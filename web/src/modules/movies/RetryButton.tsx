import { Stack, VisuallyHidden } from '@mantine/core';
import type { Film } from '@/lib/wire';
import { Button, FailCallout } from '@/shared/ds';
import { useRetryFilm } from './useRetryFilm';

/**
"Try again" for a film whose request failed. It is drawn only where the server
says this reader may retry (`canRetry`): no role is read here. When the server
says no, its own sentence shows under the button as sent.
*/
export function RetryButton({ film }: { film: Pick<Film, 'id' | 'title' | 'canRetry'> }) {
  const retry = useRetryFilm();
  if (!film.canRetry) return null;
  return (
    <Stack gap="sm" align="flex-start">
      <Button
        kind="family"
        size="lg"
        aria-label={`Try again: ${film.title}`}
        loading={retry.isPending}
        onClick={() => {
          retry.mutate(film.id);
        }}
      >
        Try again
      </Button>
      {retry.isPending ? <VisuallyHidden role="status">Sending.</VisuallyHidden> : null}
      <FailCallout error={retry.error} />
    </Stack>
  );
}
