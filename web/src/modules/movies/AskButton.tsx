import { Stack } from '@mantine/core';
import type { Film } from '@/lib/wire';
import { Button, Callout } from '@/shared/ds';
import { canAsk } from './filmState';
import { useAskFilm } from './useAskFilm';

/**
"Ask for this" for one film, drawn only when it can be asked for. When the
server says no, its own sentence shows under the button as sent.
*/
export function AskButton({
  film,
  size = 'md',
}: {
  film: Pick<Film, 'id' | 'title' | 'state'>;
  size?: 'sm' | 'md' | 'lg';
}) {
  const ask = useAskFilm();
  if (!canAsk(film.state)) return null;
  return (
    <Stack gap="sm" align="flex-start">
      <Button
        kind="family"
        size={size}
        aria-label={`Ask for ${film.title}`}
        loading={ask.isPending}
        onClick={() => {
          ask.mutate(film.id);
        }}
      >
        Ask for this
      </Button>
      {ask.error ? (
        <Callout kind="error" title="Could not ask">
          {ask.error.message}
        </Callout>
      ) : null}
    </Stack>
  );
}
