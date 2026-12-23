import { Group, Stack } from '@mantine/core';
import { useRef } from 'react';
import { Button, Dialog, Text } from '@/shared/ds';

interface SeriesChoiceProperties {
  /**
  Set while a repeating event waits to be told which: "Delete" or "Save".
  */
  doing: 'Delete' | 'Save' | undefined;
  title: string;
  onPick: (isEvery: boolean) => void;
  onClose: () => void;
}

/**
The two answers. Drawn afresh each time it is asked, and it answers once: a
double tap while the dialog closes sends one change.
*/
function Choices({
  doing,
  onPick,
}: {
  doing: 'Delete' | 'Save';
  onPick: (isEvery: boolean) => void;
}) {
  const sent = useRef(false);
  const pick = (isEvery: boolean) => {
    if (sent.current) return;
    sent.current = true;
    onPick(isEvery);
  };
  return (
    <Stack gap="md">
      <Text>{doing === 'Delete' ? 'It repeats. Delete which?' : 'It repeats. Change which?'}</Text>
      <Group justify="flex-end" gap="sm">
        <Button
          kind={doing === 'Delete' ? 'soft-danger' : 'soft'}
          onClick={() => {
            pick(false);
          }}
        >
          This one
        </Button>
        <Button
          kind={doing === 'Delete' ? 'danger' : 'primary'}
          onClick={() => {
            pick(true);
          }}
        >
          Every one
        </Button>
      </Group>
    </Stack>
  );
}

/**
Which of a repeating event a change is for: this one, or every one.
*/
export function SeriesChoice({ doing, title, onPick, onClose }: SeriesChoiceProperties) {
  return (
    <Dialog opened={doing !== undefined} onClose={onClose} title={title} centered size="sm">
      {doing === undefined ? null : <Choices doing={doing} onPick={onPick} />}
    </Dialog>
  );
}
