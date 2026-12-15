import { Group, Stack } from '@mantine/core';
import { Badge } from '../base/Badge';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { Tile } from '../layout/Tile';
import { PersonAvatar } from '../people/PersonAvatar';
import { TickRow } from './TickRow';

interface Chore {
  id: string;
  title: string;
  /**
  Stars it earns for the family bank.
  */
  stars: number;
  isDone: boolean;
}

interface ChoreCardProperties {
  name: string;
  color: string;
  /**
  Jobs that come round every week.
  */
  weekly: readonly Chore[];
  /**
  Jobs that come round once a month.
  */
  monthly: readonly Chore[];
  onToggle: (id: string, isDone: boolean) => void;
}

function ChoreRows({
  label,
  chores,
  onToggle,
}: {
  label: string;
  chores: readonly Chore[];
  onToggle: ChoreCardProperties['onToggle'];
}) {
  if (chores.length === 0) return null;
  return (
    <Stack gap="xs">
      <Text kind="label">{label}</Text>
      {chores.map((chore) => (
        <TickRow
          key={chore.id}
          label={chore.title}
          isDone={chore.isDone}
          onChange={(isDone) => {
            onToggle(chore.id, isDone);
          }}
          aside={<Badge tone="family">{`${chore.stars} ★`}</Badge>}
        />
      ))}
    </Stack>
  );
}

/**
One person's chores on the Chores screen, on their colour: this week's jobs,
then this month's, each with the stars it earns. A tap counts straight away.
*/
export function ChoreCard({ name, color, weekly, monthly, onToggle }: ChoreCardProperties) {
  const all = [...weekly, ...monthly];
  const earned = all.filter((chore) => chore.isDone).reduce((sum, chore) => sum + chore.stars, 0);
  const left = all.filter((chore) => !chore.isDone).length;
  return (
    <Tile color={color} name={`${name}'s jobs`}>
      <Group gap="sm" wrap="nowrap">
        <PersonAvatar name={name} color={color} />
        <Stack gap={0}>
          <Title order={3}>{name}</Title>
          <Text size="sm">
            {left === 0 ? 'All done' : `${left} left`}
            {` · ${earned} ★ earned`}
          </Text>
        </Stack>
      </Group>
      <ChoreRows label="This week" chores={weekly} onToggle={onToggle} />
      <ChoreRows label="This month" chores={monthly} onToggle={onToggle} />
    </Tile>
  );
}
