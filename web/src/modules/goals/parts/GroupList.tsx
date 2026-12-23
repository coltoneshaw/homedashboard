import { Group, Stack } from '@mantine/core';
import type { GoalTrack } from '@/lib/wire';
import { pick, Text } from '@/shared/ds';
import { GoalStatus } from './GoalStatus';
import classes from './GroupList.module.css';

interface GroupListProperties {
  parts: readonly { id: string; title: string; track: GoalTrack }[];
}

/**
The goals under an overarching goal, each with the chip the server gave it.
*/
export function GroupList({ parts }: GroupListProperties) {
  return (
    <Stack gap="xs" className={pick(classes, 'list')}>
      {parts.length === 0 ? <Text tone="quiet">Nothing under it yet</Text> : null}
      {parts.map((part) => (
        <Group key={part.id} justify="space-between" wrap="nowrap" gap="sm">
          <Text kind="strong" lineClamp={1}>
            {part.title}
          </Text>
          <GoalStatus track={part.track} size="sm" />
        </Group>
      ))}
    </Stack>
  );
}
