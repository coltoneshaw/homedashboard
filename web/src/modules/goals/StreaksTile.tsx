import { Box, Group, Stack } from '@mantine/core';
import { IconFlame } from '@tabler/icons-react';
import { useFamily, useFrame, WidgetTile } from '@/shared/board';
import type { FamilyPerson } from '@/shared/board';
import { Badge, BigNumber, Icon, PersonAvatar, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { Fit } from './Fit';
import { useGoalList } from './api/useGoalList';
import { streaksOf } from './goalSummary';
import type { Streak } from './goalSummary';
import { previewList, previewPeople } from './previewGoals';

function Faces({ people }: { people: readonly FamilyPerson[] }) {
  return (
    <Group gap="xs" wrap="nowrap">
      {people.map((person) => (
        <PersonAvatar key={person.id} name={person.name} color={person.color} size="sm" />
      ))}
    </Group>
  );
}

function StreaksView({ streaks, size }: { streaks: readonly Streak[]; size: TileSize }) {
  const [top] = streaks;
  if (!top) return <Text tone="quiet">No streaks going</Text>;
  if (size === '1x1') {
    const [count = String(top.count), ...rest] = top.label.split(' ');
    const rows = streaks.length - 1;
    return (
      <Fit max={3}>
        {(level) => (
          <Stack gap="md" justify="space-between" flex={1} miw={0}>
            <Group gap="sm" wrap="nowrap">
              <Icon of={IconFlame} size="lg" tone="active" />
              <BigNumber big={count} small={rest.join(' ')} />
            </Group>
            {level >= 1 ? (
              <Group gap="xs" wrap="nowrap">
                <Faces people={top.owners} />
                <Text kind="strong">
                  {[top.owners.map((o) => o.name).join(' and '), top.title.toLowerCase()]
                    .filter((part) => part !== '')
                    .join(', ')}
                </Text>
              </Group>
            ) : null}
            {top.isNewBest && level >= 2 ? (
              <Box>
                <Badge tone="good">New best</Badge>
              </Box>
            ) : null}
            {rows > 0 && level >= 3 ? (
              <Text size="sm">{`${String(rows)} more ${rows === 1 ? 'streak' : 'streaks'} going`}</Text>
            ) : null}
          </Stack>
        )}
      </Fit>
    );
  }
  return (
    <Fit max={6}>
      {(level) => {
        const shown = streaks.slice(0, Math.max(1, level));
        return (
          <Stack gap="sm" role="list" aria-label="Streaks" miw={0}>
            {shown.map((streak) => (
              <Group key={streak.key} gap="sm" wrap="nowrap" role="listitem" miw={0}>
                <Icon of={IconFlame} tone="active" />
                <Text kind="strong" flex="none">
                  {streak.label}
                </Text>
                <Faces people={streak.owners} />
                <Text miw={0} flex="1 1 0">
                  {streak.title}
                </Text>
                {streak.isNewBest ? (
                  <Badge tone="good">New best</Badge>
                ) : (
                  <Text size="sm" tone="quiet" flex="none">{`best ${String(streak.best)}`}</Text>
                )}
              </Group>
            ))}
            {streaks.length > shown.length ? (
              <Text
                size="sm"
                tone="quiet"
              >{`And ${String(streaks.length - shown.length)} more`}</Text>
            ) : null}
          </Stack>
        );
      }}
    </Fit>
  );
}

/**
The streaks going, longest first: the longest alone when small, every one beside its best when wide.
*/
export function StreaksTile({ size }: { size: TileSize }) {
  const { people } = useFamily();
  const goals = useGoalList({ state: 'active' });
  return (
    <WidgetTile label="Streaks">
      <QueryState query={goals} errorTitle="Could not load the streaks">
        {(list) => <StreaksView streaks={streaksOf(list.goals, people)} size={size} />}
      </QueryState>
    </WidgetTile>
  );
}

/**
The gallery's drawing of the tile.
*/
export function StreaksPreview() {
  const size = useFrame()?.placement.size ?? '1x1';
  return (
    <WidgetTile label="Streaks">
      <StreaksView streaks={streaksOf(previewList.goals, previewPeople)} size={size} />
    </WidgetTile>
  );
}
