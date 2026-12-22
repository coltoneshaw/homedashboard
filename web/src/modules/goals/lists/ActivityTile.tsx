import { Group, SimpleGrid, Stack } from '@mantine/core';
import { useFamily, useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { Goal, GoalEntry } from '@/lib/wire';
import { addDays, dayOf, minutesOf, weekdayName, weekOf } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { Figure, PersonAvatar, RowList, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useAllGoalEntries } from '../api/useAllGoalEntries';
import { useGoalList } from '../api/useGoalList';
import { cost, fitting, room } from './fit';
import { EntryWords } from './EntryWords';
import { hasWords } from './goalLines';
import type { Who } from './goalLines';
import { WhoMark } from './WhoMark';

/**
Entries that count, newest first.
*/
function lately(entries: readonly GoalEntry[]): readonly GoalEntry[] {
  return entries
    .filter((entry) => !entry.isVoided)
    .toSorted((a, b) => b.enteredAt.localeCompare(a.enteredAt));
}

interface Context {
  goals: readonly Goal[];
  people: readonly Who[];
  timezone: string;
  today: Day;
}

function timeOf(entry: GoalEntry, { timezone }: Context): string {
  const minutes = minutesOf(entry.enteredAt, timezone);
  return `${String(Math.floor(minutes / 60))}:${String(minutes % 60).padStart(2, '0')}`;
}

function Line({
  entry,
  context,
  withDay,
}: {
  entry: GoalEntry;
  context: Context;
  withDay?: boolean;
}) {
  const goal = context.goals.find((each) => each.id === entry.goalId);
  const who = context.people.filter((person) => person.id === entry.personId);
  const day = dayOf(entry.enteredAt, context.timezone);
  const when =
    withDay && day !== context.today
      ? `${weekdayName(day).slice(0, 3)} ${timeOf(entry, context)}`
      : timeOf(entry, context);
  return (
    <Group gap="sm" wrap="nowrap" role="listitem">
      <WhoMark owners={who} />
      <Stack gap={0} miw={0} flex="1 1 0">
        <Text kind="strong" phone="itemName" truncate="end">
          {entry.goalTitle ?? goal?.title ?? ''}
        </Text>
        {hasWords(entry, goal) ? (
          <Text size="sm" tone="quiet" truncate="end">
            <EntryWords entry={entry} goal={goal} />
          </Text>
        ) : null}
      </Stack>
      <Text size="sm" tone="quiet">
        {when}
      </Text>
    </Group>
  );
}

function dayName(day: Day, today: Day): string {
  if (day === today) return 'Today';
  if (day === addDays(today, -1)) return 'Yesterday';
  return weekdayName(day);
}

interface ViewProperties extends Context {
  entries: readonly GoalEntry[];
  size: TileSize;
}

/**
Lately, by size: how much was logged this week and who logged it; the last entries; and with room, the last days' entries under each day.
*/
export function ActivityView({ entries, size, ...context }: ViewProperties) {
  const list = lately(entries);
  const [last] = list;
  if (size === '1x1') {
    const week = weekOf(context.today);
    const thisWeek = list.filter(
      (entry) => entry.on >= (week[0] ?? '') && entry.on <= context.today,
    );
    const who = context.people
      .map((person) => ({
        person,
        count: thisWeek.filter((entry) => entry.personId === person.id).length,
      }))
      .filter((item) => item.count > 0);
    const lastGoal = last ? context.goals.find((goal) => goal.id === last.goalId) : undefined;
    const lastPerson = last
      ? context.people.find((person) => person.id === last.personId)
      : undefined;
    return (
      <Stack gap="md" flex={1}>
        <Group gap="sm" align="baseline" wrap="nowrap">
          <Text size="xl" kind="strong">
            <Figure value={String(thisWeek.length)} />
          </Text>
          <Text kind="strong">logged this week</Text>
        </Group>
        <Group gap="sm" wrap="wrap" aria-label="Logged by each">
          {who.map(({ person, count }) => (
            <Group key={person.id} gap="xs" wrap="nowrap">
              <PersonAvatar name={person.name} color={person.color} size="sm" />
              <Text kind="strong">{count}</Text>
            </Group>
          ))}
        </Group>
        {last ? (
          <Stack gap={0} mt="auto">
            <Text size="sm" tone="quiet">{`Last, at ${timeOf(last, context)}`}</Text>
            <Text kind="strong" truncate="end">
              {[lastPerson?.name, last.goalTitle ?? lastGoal?.title]
                .filter((part) => part !== undefined && part !== '')
                .join(', ')}
              {hasWords(last, lastGoal) ? ', ' : ''}
              <EntryWords entry={last} goal={lastGoal} />
            </Text>
          </Stack>
        ) : null}
      </Stack>
    );
  }
  if (size === '2x1') {
    const shown = fitting(list, room['2x1'], cost.twoLines).length * 2;
    return (
      <SimpleGrid
        cols={{ base: 1, sm: 2 }}
        spacing="lg"
        verticalSpacing="sm"
        role="list"
        aria-label="Lately"
      >
        {list.slice(0, shown).map((entry) => (
          <Line key={entry.id} entry={entry} context={context} withDay />
        ))}
      </SimpleGrid>
    );
  }
  // 2x2: the last days' entries under each day, as far as the room goes.
  const sections: { day: Day; items: readonly GoalEntry[] }[] = [];
  let left = room['2x2'];
  for (const entry of list) {
    const day = dayOf(entry.enteredAt, context.timezone);
    const last = sections.at(-1);
    const isNeedsHeading = last?.day !== day;
    const spent = cost.twoLines + (isNeedsHeading ? cost.heading : 0);
    if (left < spent) break;
    left -= spent;
    if (last && !isNeedsHeading) last.items = [...last.items, entry];
    else sections.push({ day, items: [entry] });
  }
  return (
    <Stack gap="sm">
      {sections.slice(0, 4).map(({ day, items }) => (
        <Stack key={day} gap="xs">
          <Text kind="label">{dayName(day, context.today)}</Text>
          <RowList label={dayName(day, context.today)} isRuled>
            {items.map((entry) => (
              <Line key={entry.id} entry={entry} context={context} />
            ))}
          </RowList>
        </Stack>
      ))}
    </Stack>
  );
}

/**
What the family logged lately, across every goal and person.
*/
export function ActivityTile({ size }: WidgetProperties<Record<string, never>>) {
  const { people } = useFamily();
  const { today, timezone } = useNow();
  const goals = useGoalList({ state: 'active' });
  const query = useAllGoalEntries({ from: addDays(today, -6), to: today });
  return (
    <WidgetTile
      label="Lately"
      query={query}
      isEmpty={(data) => lately(data.entries).length === 0}
      emptyTitle="Nothing logged yet"
    >
      {(data) => (
        <ActivityView
          entries={data.entries}
          size={size}
          goals={goals.data?.goals ?? []}
          people={people}
          timezone={timezone}
          today={today}
        />
      )}
    </WidgetTile>
  );
}
