import { Group } from '@mantine/core';
import type { ChoreItem } from '@/lib/wire';
import { ActionRow, Badge, Button, Text } from '@/shared/ds';

interface GrabRowProperties {
  job: ChoreItem;
  onTake: () => void;
  /**
  A tick is on its way.
  */
  isPending?: boolean;
  /**
  Drawn as a boxed row, as in a pop-out. The tile keeps the plain row.
  */
  isBoxed?: boolean;
}

/**
A job nobody owns, with its stars and "I'll do it". Once it is done the button goes.
*/
export function GrabRow({ job, onTake, isPending = false, isBoxed = false }: GrabRowProperties) {
  const stars = <Badge tone={job.isDone ? 'plain' : 'family'}>{`${job.stars} ★`}</Badge>;
  const take = job.isDone ? null : (
    <Button kind="soft" size="sm" loading={isPending} onClick={onTake}>
      I'll do it
    </Button>
  );
  if (isBoxed) return <ActionRow label={job.title} aside={stars} action={take} />;
  return (
    <Group wrap="nowrap" justify="space-between" gap="sm">
      <Text kind="strong" flex={1}>
        {job.title}
      </Text>
      {stars}
      {take}
    </Group>
  );
}
