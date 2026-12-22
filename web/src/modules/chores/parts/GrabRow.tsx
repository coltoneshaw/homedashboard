import { Group } from '@mantine/core';
import type { ChoreItem } from '@/lib/wire';
import { Badge, Button, Text } from '@/shared/ds';

interface GrabRowProperties {
  job: ChoreItem;
  onTake: () => void;
  /**
  A tick is on its way.
  */
  isPending?: boolean;
}

/**
A job nobody owns, with its stars and "I'll do it". Once it is done the button goes.
*/
export function GrabRow({ job, onTake, isPending = false }: GrabRowProperties) {
  return (
    <Group wrap="nowrap" justify="space-between" gap="sm">
      <Text kind="strong" flex={1}>
        {job.title}
      </Text>
      <Badge tone={job.isDone ? 'plain' : 'family'}>{`${job.stars} ★`}</Badge>
      {job.isDone ? null : (
        <Button kind="soft" size="sm" loading={isPending} onClick={onTake}>
          I'll do it
        </Button>
      )}
    </Group>
  );
}
