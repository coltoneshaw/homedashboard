import { Stack, VisuallyHidden } from '@mantine/core';
import { useState } from 'react';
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
  const [didAsk, setDidAsk] = useState(false);
  if (!canAsk(film.state)) {
    // The button is gone once the film waits; focus moves to this note so a
    // keyboard or a screen reader is not dropped back on the page.
    return didAsk ? (
      <VisuallyHidden
        tabIndex={-1}
        role="status"
        ref={(line: HTMLElement | null) => {
          line?.focus();
        }}
      >
        Asked.
      </VisuallyHidden>
    ) : null;
  }
  return (
    <Stack gap="sm" align="flex-start">
      <Button
        kind="family"
        size={size}
        aria-label={`Ask for ${film.title}`}
        loading={ask.isPending}
        onClick={() => {
          ask.mutate(film.id, {
            onSuccess: () => {
              setDidAsk(true);
            },
          });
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
