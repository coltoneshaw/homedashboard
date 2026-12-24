import { Box, Group, TextInput } from '@mantine/core';
import { useRef, useState } from 'react';
import { Button } from '@/shared/ds';
import { useAddTask } from '../api/useTasks';

/**
A title and Add, for one person's list. One write per Add however the key is
held or the button tapped, and the field empties only once the server took it.
A refusal shows under the field in the server's words.
*/
export function AddTask({ personId }: { personId: number }) {
  const add = useAddTask();
  const [draft, setDraft] = useState('');
  const [error, setError] = useState<string>();
  // Set at once, not on the next draw, so a held Enter sends once.
  const sending = useRef(false);
  return (
    <Box
      component="form"
      mt="auto"
      onSubmit={(event) => {
        event.preventDefault();
        if (sending.current) return;
        sending.current = true;
        setError(undefined);
        add.mutate(
          { title: draft.trim(), personId },
          {
            onSuccess: () => {
              setDraft('');
            },
            onError: (failed) => {
              setError(failed.message);
            },
            onSettled: () => {
              sending.current = false;
            },
          },
        );
      }}
    >
      <Group gap="sm" wrap="nowrap" align="flex-start">
        <TextInput
          flex={1}
          size="md"
          aria-label="New to-do"
          placeholder="Add a to-do"
          value={draft}
          error={error}
          onChange={(event) => {
            setDraft(event.currentTarget.value);
          }}
        />
        <Button type="submit" size="md" kind="family" disabled={add.isPending}>
          Add
        </Button>
      </Group>
    </Box>
  );
}
