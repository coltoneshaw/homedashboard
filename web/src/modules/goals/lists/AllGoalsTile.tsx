import { Box, Group, SimpleGrid, Stack } from '@mantine/core';
import { IconPointFilled } from '@tabler/icons-react';
import { useFamily, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { Goal } from '@/lib/wire';
import { countOf, Icon, ListRow, MoreLine, RowList, Text, useFitting } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useGoalList } from '../api/useGoalList';
import { GoalStatus } from '../parts/GoalStatus';
import { toneOfChip } from '../parts/chipTone';
import { listedTrack, trackOf } from '../parts/trackOf';
import { ownersOf } from '../parts/owners';
import { cost, fitting, room } from './fit';
import { standingOf } from './goalLines';
import type { Who } from './goalLines';
import { WhoMark } from './WhoMark';

/**
A goal as a small dot: coral when it needs a look, the active color once reached, quiet otherwise.
*/
function Dot({ goal }: { goal: Goal }) {
  const track = listedTrack(goal);
  const said = track?.healthLabel ?? '';
  const chip = toneOfChip(track?.tone ?? 'quiet');
  const dots = {
    good: 'active',
    attention: 'attention',
    urgent: 'attention',
    plain: 'quiet',
  } as const;
  return <Icon of={IconPointFilled} tone={dots[chip]} label={said === '' ? goal.title : said} />;
}

/**
The goals that need a look come first.
*/
function byNeed(goals: readonly Goal[]): readonly Goal[] {
  const rank = (goal: Goal) => {
    const health = trackOf(goal)?.health;
    if (health === 'behind' || health === 'over') return 0;
    return health === 'push' ? 1 : 2;
  };
  return goals.toSorted((a, b) => rank(a) - rank(b));
}

interface GoalGroup {
  key: string;
  name: string;
  owners: readonly Who[];
  goals: readonly Goal[];
}

/**
Goals of the whole family and of more than one person under Together, then each person's own.
*/
function groupsOf(goals: readonly Goal[], people: readonly Who[]): readonly GoalGroup[] {
  const together = goals.filter((goal) => goal.ownerIds.length !== 1);
  const groups: GoalGroup[] = [];
  if (together.length > 0) {
    groups.push({ key: 'together', name: 'Together', owners: [], goals: together });
  }
  for (const person of people) {
    const own = goals.filter(
      (goal) => goal.ownerIds.length === 1 && goal.ownerIds[0] === person.id,
    );
    if (own.length > 0)
      groups.push({ key: String(person.id), name: person.name, owners: [person], goals: own });
  }
  return groups;
}

interface ViewProperties {
  goals: readonly Goal[];
  size: TileSize;
  people: readonly Who[];
}

function Columns({ goals, people }: { goals: readonly Goal[]; people: readonly Who[] }) {
  const ordered = byNeed(goals);
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    ordered.map((goal) => `${goal.id}:${goal.title}`).join('|'),
  );
  const count = shown ?? ordered.length;
  return (
    <SimpleGrid
      ref={ref}
      cols={{ base: 1, sm: 2 }}
      spacing="lg"
      verticalSpacing="xs"
      role="list"
      aria-label="Goals"
      flex={1}
      mih={0}
      style={{ overflow: 'hidden', alignContent: 'start' }}
    >
      {ordered.slice(0, count).map((goal) => (
        <Group key={goal.id} role="listitem" gap="sm" wrap="nowrap" miw={0}>
          <Text kind="strong" lineClamp={2} flex="1 1 0" miw={0}>
            {goal.title}
          </Text>
          <WhoMark owners={ownersOf(goal, people)} />
          <Dot goal={goal} />
        </Group>
      ))}
      {count < ordered.length ? (
        <Box style={{ gridColumn: '1 / -1' }} data-more>
          <MoreLine count={ordered.length - count} />
        </Box>
      ) : null}
    </SimpleGrid>
  );
}

interface Layout {
  shown: { group: GoalGroup; goals: readonly Goal[] }[];
  drawn: number;
}

/**
Which goals fit under which heading in a budget of rows.
*/
function layout(groups: readonly GoalGroup[], budget: number): Layout {
  const shown: Layout['shown'] = [];
  let left = budget;
  let drawn = 0;
  for (const group of groups) {
    if (left < cost.heading + cost.row) break;
    left -= cost.heading;
    const kept = fitting(group.goals, left, cost.row);
    left -= kept.length * cost.row;
    drawn += kept.length;
    shown.push({ group, goals: kept });
  }
  return { shown, drawn };
}

function Grouped({ goals, people }: { goals: readonly Goal[]; people: readonly Who[] }) {
  const groups = groupsOf(goals, people);
  const whole = layout(groups, room['2x2']);
  const { shown, drawn } =
    whole.drawn === goals.length ? whole : layout(groups, room['2x2'] - cost.more);
  return (
    <Stack gap="sm">
      {shown.map(({ group, goals: kept }) => (
        <Stack key={group.key} gap="xs">
          <Group gap="xs" wrap="nowrap">
            <WhoMark owners={group.owners} />
            <Text kind="label">{group.name}</Text>
          </Group>
          <RowList label={group.name} isRuled>
            {kept.map((goal) => {
              const track = listedTrack(goal);
              return (
                <ListRow
                  key={goal.id}
                  name={goal.title}
                  {...(track
                    ? { detail: standingOf(goal, track), value: <GoalStatus track={track} /> }
                    : {})}
                />
              );
            })}
          </RowList>
        </Stack>
      ))}
      {goals.length > drawn ? <MoreLine count={goals.length - drawn} /> : null}
    </Stack>
  );
}

function AllGoalsView({ goals, size, people }: ViewProperties) {
  return size === '2x2' ? (
    <Grouped goals={goals} people={people} />
  ) : (
    <Columns goals={goals} people={people} />
  );
}

export interface AllGoalsSettings {
  // A module's id: only the goals that follow that module. Empty for every goal.
  module: string;
}

/**
Every goal at a glance: two columns with a status dot when small, grouped under Together and each person with how far along and its status when there is room.
*/
export function AllGoalsTile({ size, settings }: WidgetProperties<AllGoalsSettings>) {
  const { people } = useFamily();
  const query = useGoalList({
    state: 'active',
    ...(settings.module !== '' && { module: settings.module }),
  });
  return (
    <WidgetTile
      label="Our goals"
      query={query}
      isEmpty={(data) => data.goals.length === 0}
      emptyTitle="No goals yet"
      {...(query.data ? { hint: countOf(query.data.goals.length, 'goal') } : {})}
    >
      {(data) => <AllGoalsView goals={data.goals} size={size} people={people} />}
    </WidgetTile>
  );
}

export { AllGoalsView };
