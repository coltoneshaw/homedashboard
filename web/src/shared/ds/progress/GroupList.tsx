import { Group, Stack } from '@mantine/core';
import { Badge } from '../base/Badge';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import type { GoalStatusName } from './GoalStatus';
import classes from './GroupList.module.css';

/**
Short words for how each goal is going, so a row fits in a narrow tile.
*/
const marks = {
  'on-track': { label: 'Good', badge: { variant: 'default' } },
  push: { label: 'Push', badge: { color: 'sun' } },
  behind: { label: 'Behind', badge: { color: 'coral' } },
  done: { label: 'Done', badge: {} },
} as const satisfies Record<GoalStatusName, unknown>;

interface GroupListProperties {
  parts: readonly { id: string; title: string; status: GoalStatusName }[];
}

/**
The goals under an overarching goal, each with how it is going.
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
          <Badge size="sm" {...marks[part.status].badge}>
            {marks[part.status].label}
          </Badge>
        </Group>
      ))}
    </Stack>
  );
}
