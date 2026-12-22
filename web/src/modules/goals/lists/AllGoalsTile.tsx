import { Box, Group, SimpleGrid, Stack } from '@mantine/core';
import { IconPointFilled } from '@tabler/icons-react';
import { useFamily, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { Goal } from '@/lib/wire';
import { countOf, Icon, ListRow, RowList, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useGoalList } from '../api/useGoalList';
import { GoalStatus } from '../parts/GoalStatus';
import { cost, fitting, room } from './fit';
import { ownersOf, standingOf, trackOf } from './goalLines';
import type { Who } from './goalLines';
import { WhoMark } from './WhoMark';

/**
A goal as a small dot: coral when it needs a look, the active colour once reached, quiet otherwise.
*/
function Dot({ goal }: { goal: Goal }) {
  const track = trackOf(goal);
  const health = track?.health;
  const isUrgent = health === 'push' || health === 'behind' || health === 'over';
  const isDone = track?.hasReachedTarget === true;
  const calm = isDone ? 'active' : 'quiet';
  const tone = isUrgent ? 'attention' : calm;
  const said = track?.healthLabel ?? '';
  const fallback = isDone ? 'Done' : 'Going';
  return <Icon of={IconPointFilled} tone={tone} label={said === '' ? fallback : said} />;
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
  const perColumn = fitting(goals, room['2x1'], cost.row).length;
  const rows = byNeed(goals).slice(0, perColumn * 2);
  return (
    <SimpleGrid
      cols={{ base: 1, sm: 2 }}
      spacing="lg"
      verticalSpacing={0}
      role="list"
      aria-label="Goals"
    >
      {rows.map((goal) => (
        <Box key={goal.id} role="listitem" miw={0}>
          <ListRow
            name={goal.title}
            value={
              <>
                <WhoMark owners={ownersOf(goal, people)} />
                <Dot goal={goal} />
              </>
            }
          />
        </Box>
      ))}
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
              const track = trackOf(goal);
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
      {goals.length > drawn ? (
        <Text size="sm" tone="quiet">{`And ${goals.length - drawn} more`}</Text>
      ) : null}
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

/**
Every goal at a glance: two columns with a status dot when small, grouped under Together and each person with how far along and its status when there is room.
*/
export function AllGoalsTile({ size }: WidgetProperties<Record<string, never>>) {
  const { people } = useFamily();
  const query = useGoalList({ state: 'active' });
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
