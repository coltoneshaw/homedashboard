import { Group, Stack, VisuallyHidden } from '@mantine/core';
import { useState } from 'react';
import type { Film } from '@/lib/wire';
import { Button, Callout } from '@/shared/ds';
import { useAnswerFilm } from './useAnswerFilm';

/**
"Yes" and "Not this one" for a waiting film. They are drawn only where the
server says this reader may answer (`canAnswer`): no role is read here. When
the server says no, its own sentence shows under the buttons as sent. Once the
film has moved the buttons are gone and focus moves to a hidden note, so a
keyboard or a screen reader is not dropped back on the page.
*/
export function AnswerButtons({ film }: { film: Pick<Film, 'id' | 'title' | 'canAnswer'> }) {
  const { yes, no } = useAnswerFilm();
  const [didAnswer, setDidAnswer] = useState(false);
  if (!film.canAnswer) {
    return didAnswer ? (
      <VisuallyHidden
        tabIndex={-1}
        role="status"
        ref={(note: HTMLElement | null) => {
          note?.focus();
        }}
      >
        Answered.
      </VisuallyHidden>
    ) : null;
  }
  const isBusy = yes.isPending || no.isPending;
  const failure = yes.error ?? no.error;
  const answered = {
    onSuccess: () => {
      setDidAnswer(true);
    },
  };
  return (
    <Stack gap="sm" align="flex-start">
      <Group gap="md">
        <Button
          kind="family"
          size="lg"
          aria-label={`Yes to ${film.title}`}
          loading={yes.isPending}
          disabled={isBusy}
          onClick={() => {
            no.reset();
            yes.mutate(film.id, answered);
          }}
        >
          Yes
        </Button>
        <Button
          kind="quiet"
          size="lg"
          aria-label={`Not this one for ${film.title}`}
          loading={no.isPending}
          disabled={isBusy}
          onClick={() => {
            yes.reset();
            no.mutate(film.id, answered);
          }}
        >
          Not this one
        </Button>
      </Group>
      {isBusy ? <VisuallyHidden role="status">Sending.</VisuallyHidden> : null}
      {failure ? (
        <Callout kind="error" title="Could not answer">
          {failure.message}
        </Callout>
      ) : null}
    </Stack>
  );
}
