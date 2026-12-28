import type { ReactNode } from 'react';
import { Group, Stack } from '@mantine/core';
import { useNavigate } from 'react-router';
import { Figure, Text, Title } from '@/shared/ds';
import { useCanOpen, WidgetTile } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import type { GoalByGoal, GoalRollup } from '@/lib/wire';
import { Fit } from './Fit';
import { useGoalContainers } from './api/useGoalContainers';
import { useGoalList } from './api/useGoalList';
import { yearOf } from './yearContainers';

/**
How the year's goals stand, each count large over its words, read from across
the room: 19 on track, 3 to pick up, 1 behind, 2 done. Each goal is counted
once, as the server groups them; a group with none is left out, and so are
the goals with no pace, which ask nothing of anyone.
*/
const groups: { key: keyof GoalByGoal; words: string }[] = [
  { key: 'onTrack', words: 'on track' },
  { key: 'push', words: 'to pick up' },
  { key: 'behind', words: 'behind' },
  { key: 'over', words: 'over' },
  { key: 'done', words: 'done' },
  { key: 'paused', words: 'paused' },
  { key: 'gone', words: 'no longer there' },
];

function Counts({ rollup }: { rollup: GoalRollup }) {
  const parts = groups
    .map(({ key, words }) => ({ count: rollup.byGoal[key], words }))
    .filter((part) => part.count > 0);
  return parts.length === 0 ? null : (
    <Group gap="xl" mt="md" align="flex-start">
      {parts.map((part) => (
        <Stack key={part.words} gap={0}>
          <Title order={1} isHeading={false}>
            <Figure value={String(part.count)} />
          </Title>
          <Text kind="strong">{part.words}</Text>
        </Stack>
      ))}
    </Group>
  );
}

function YearFace({ name, note, children }: { name: string; note: string; children?: ReactNode }) {
  // In a short tile the note gives way first, then the counts; the name stays.
  return (
    <Fit max={2}>
      {(level) => (
        <Stack gap="xs" flex="1 0 auto" miw={0}>
          <Title order={2}>{name}</Title>
          {note !== '' && level >= 2 ? <Text lineClamp={3}>{note}</Text> : null}
          {level >= 1 ? children : null}
        </Stack>
      )}
    </Fit>
  );
}

/**
The year's name and note and how its goals stand, the loud tile of the goals page. It opens Our year.
*/
export function YearTile() {
  const navigate = useNavigate();
  const canOpen = useCanOpen('/goals/year');
  const containers = useGoalContainers();
  const goals = useGoalList({ state: 'active' });
  return (
    <WidgetTile
      label="Our year"
      emphasis="lead"
      {...(canOpen && {
        onOpen: () => {
          void navigate('/goals/year');
        },
      })}
    >
      <QueryState query={containers} errorTitle="Could not load the year">
        {(list) => {
          const { year } = yearOf(list);
          return (
            <YearFace name={year?.name ?? 'Our year'} note={year?.note ?? ''}>
              <QueryState query={goals} errorTitle="Could not load the goals">
                {(page) => <Counts rollup={page.rollup} />}
              </QueryState>
            </YearFace>
          );
        }}
      </QueryState>
    </WidgetTile>
  );
}

/**
The gallery's drawing of the tile: a year named, not the family's own.
*/
export function YearPreview() {
  return (
    <WidgetTile label="Our year" emphasis="lead">
      <YearFace name="Our year" note="What we want this year to be about." />
    </WidgetTile>
  );
}
