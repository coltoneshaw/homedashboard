import { Box, Stack } from '@mantine/core';
import type { GoalDetail, GoalType } from '@/lib/wire';
import { fullDay } from '@/lib/dates';
import { useFamily, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Badge, pick, Text, Title } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useGoalTypes } from '../api/useGoalTypes';
import { Facts } from './Facts';
import { OneGoal } from './OneGoal';
import { SourceLines } from './SourceLines';
import type { OneGoalSettings } from './oneGoalSettings';
import classes from './oneGoal.module.css';

/**
How the goal is counted, in words.
*/
function countedBy(goal: GoalDetail, type: GoalType | undefined): string {
  if (!goal.can.canLogByHand) return 'Counted for you';
  if (goal.shape === 'steps') return 'Ticked off step by step';
  return type?.quickAddsMilli.length === 0 ? 'Counted by typing' : 'Counted by a tap';
}

/**
Whose the goal is, in words: the owners by name, or the whole family.
*/
function whoseWords(goal: GoalDetail, people: readonly { id: number; name: string }[]): string {
  const names = people
    .filter((person) => goal.ownerIds.includes(person.id))
    .map((person) => person.name);
  return goal.audience === 'household' || names.length === 0
    ? 'For the whole family'
    : `For ${names.join(' and ')}`;
}

interface AboutViewProperties {
  goal: GoalDetail;
  size: TileSize;
  /**
  The goal's kind, from the types the server offers.
  */
  type?: GoalType | undefined;
  /**
  Who the goal is for, in words.
  */
  whose: string;
}

/**
What a goal is: its kind, what it asks, how it is counted and whose it is; with room, why, the pillar and when it started.
*/
export function AboutView({ goal, size, type, whose }: AboutViewProperties) {
  const track = goal.tracks[0];
  const asks = track?.pace?.text ?? track?.ask?.text ?? goal.title;
  const pillar = goal.containerPath[1]?.name ?? goal.containerPath.at(-1)?.name;
  const facts = [
    ...(goal.why ? [{ name: 'Why', value: goal.why }] : []),
    ...(pillar ? [{ name: 'Pillar', value: pillar }] : []),
    { name: 'Started', value: fullDay(goal.startOn) },
  ];
  return (
    <WidgetTile label="About this goal" title={`About ${goal.title}`}>
      <Box className={pick(classes, 'body')}>
        <Box>
          <Badge size="lg">{type?.label ?? goal.typeKey}</Badge>
        </Box>
        <Box className={pick(classes, 'row')}>
          <Title order={3} className={pick(classes, 'grow')}>
            {asks}
          </Title>
          {size === '2x1' ? (
            <Box className={pick(classes, 'grow')}>
              <Facts label="The goal" facts={facts} />
            </Box>
          ) : null}
        </Box>
        <Stack gap={0}>
          <Text size="sm">{countedBy(goal, type)}</Text>
          <SourceLines source={goal.source} />
          <Text size="sm">{whose}</Text>
        </Stack>
      </Box>
    </WidgetTile>
  );
}

/**
One goal described, on a board.
*/
export function AboutTile(properties: WidgetProperties<OneGoalSettings>) {
  const types = useGoalTypes();
  const { people } = useFamily();
  return (
    <OneGoal {...properties}>
      {({ goal }) => (
        <AboutView
          goal={goal}
          size={properties.size}
          type={types.data?.types.find((type) => type.key === goal.typeKey)}
          whose={whoseWords(
            goal,
            people.map((person) => ({ id: person.id, name: person.name })),
          )}
        />
      )}
    </OneGoal>
  );
}
