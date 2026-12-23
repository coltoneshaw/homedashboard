import { Group, Stack } from '@mantine/core';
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
Which of a repeating event a change is for: this one, or every one.
*/
export function SeriesChoice({ doing, title, onPick, onClose }: SeriesChoiceProperties) {
  return (
    <Dialog opened={doing !== undefined} onClose={onClose} title={title} centered size="sm">
      <Stack gap="md">
        <Text>
          {doing === 'Delete' ? 'It repeats. Delete which?' : 'It repeats. Change which?'}
        </Text>
        <Group justify="flex-end" gap="sm">
          <Button
            kind={doing === 'Delete' ? 'soft-danger' : 'soft'}
            onClick={() => {
              onPick(false);
            }}
          >
            This one
          </Button>
          <Button
            kind={doing === 'Delete' ? 'danger' : 'primary'}
            onClick={() => {
              onPick(true);
            }}
          >
            Every one
          </Button>
        </Group>
      </Stack>
    </Dialog>
  );
}
