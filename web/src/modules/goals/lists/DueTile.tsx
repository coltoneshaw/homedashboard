import { Group, SimpleGrid, Stack } from '@mantine/core';
import { useFamily, useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { Goal, GoalEntry } from '@/lib/wire';
import { addDays, shortDay, weekdayName, weekOf } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { Figure, ListRow, PersonAvatar, RowList, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useAllGoalEntries } from '../api/useAllGoalEntries';
import { useGoalList } from '../api/useGoalList';
import { LogButton } from '../parts/LogButton';
import { cost, fitting, room } from './fit';
import { askOf, openAsks, ownersOf } from './goalLines';
import type { Ask, Who } from './goalLines';
import { WhoMark } from './WhoMark';

/**
What a group of asks is headed: "By Sunday" inside this week, a date after.
*/
function headingOf(by: Day, sunday: Day): string {
  return by <= sunday ? 'By Sunday' : `By ${shortDay(by)}`;
}

function AskRow({
  item,
  people,
  isLoggable,
}: {
  item: Ask;
  people: readonly Who[];
  isLoggable: boolean;
}) {
  const person =
    item.track.personId === undefined
      ? undefined
      : people.find((who) => who.id === item.track.personId);
  const owners = person ? [person] : ownersOf(item.goal, people);
  return (
    <Group gap="sm" wrap="nowrap" role="listitem">
      <WhoMark owners={owners} />
      <Stack gap={0} miw={0} flex="1 1 0">
        <Text kind="strong" phone="itemName" truncate="end">
          {item.goal.title}
        </Text>
        <Text size="sm" tone="quiet" truncate="end">
          {askOf(item.goal, item.ask)}
        </Text>
      </Stack>
      {isLoggable ? <LogButton goal={item.goal} track={item.track} /> : null}
    </Group>
  );
}

/**
Whose an ask is: the person its number is for, else the goal's owners; nobody for a goal of the whole family.
*/
function askersOf(item: Ask, people: readonly Who[]): readonly Who[] {
  const own = people.filter((who) => who.id === item.track.personId);
  return own.length > 0 ? own : ownersOf(item.goal, people);
}

/**
How many asks each person has left, a face with a count; the family's beside All.
*/
function CountFaces({ asks, people }: { asks: readonly Ask[]; people: readonly Who[] }) {
  const together = asks.filter((item) => askersOf(item, people).length === 0).length;
  return (
    <Group gap="sm" wrap="wrap" aria-label="Left for each">
      {people.map((person) => {
        const left = asks.filter((item) =>
          askersOf(item, people).some((who) => who.id === person.id),
        ).length;
        return left === 0 ? null : (
          <PersonAvatar
            key={person.id}
            name={person.name}
            color={person.color}
            size="md"
            left={left}
          />
        );
      })}
      {together > 0 ? (
        <Group gap="xs" wrap="nowrap">
          <WhoMark owners={[]} />
          <Text kind="strong">{together}</Text>
        </Group>
      ) : null}
    </Group>
  );
}

interface ViewProperties {
  /**
  Draws a Log button on each ask. Left out in the gallery, which asks the server for nothing.
  */
  isLoggable?: boolean;
  goals: readonly Goal[];
  entries: readonly GoalEntry[];
  size: TileSize;
  people: readonly Who[];
  today: Day;
}

/**
Still to do, by size: how many are left and the soonest; this week's asks; and with room, the asks by the end of the month and what was done this week.
*/
export function DueView({
  goals,
  entries,
  size,
  people,
  today,
  isLoggable = false,
}: ViewProperties) {
  const asks = openAsks(goals);
  const [soonest] = asks;
  if (size === '1x1') {
    return (
      <Stack gap="md" flex={1}>
        <Group gap="sm" align="baseline" wrap="nowrap">
          <Text size="xl" kind="strong">
            <Figure value={String(asks.length)} />
          </Text>
          <Text kind="strong">still to do</Text>
        </Group>
        <CountFaces asks={asks} people={people} />
        {soonest ? (
          <Stack gap={0} mt="auto">
            <Text size="sm" tone="quiet">
              Soonest
            </Text>
            <Text kind="strong" truncate="end">
              {`${soonest.goal.title}, ${askOf(soonest.goal, soonest.ask)}`}
            </Text>
          </Stack>
        ) : null}
      </Stack>
    );
  }
  if (size === '2x1') {
    const shown = fitting(asks, room['2x1'], cost.twoLines).length * 2;
    return (
      <SimpleGrid
        cols={{ base: 1, sm: 2 }}
        spacing="lg"
        verticalSpacing="sm"
        role="list"
        aria-label="Still to do"
      >
        {asks.slice(0, shown).map((item) => (
          <AskRow
            key={`${item.goal.id}-${item.track.trackId}`}
            item={item}
            people={people}
            isLoggable={isLoggable}
          />
        ))}
      </SimpleGrid>
    );
  }
  const sunday = weekOf(today).at(-1) ?? today;
  // 2x2: under a heading each, then what was done this week, as far as the room goes.
  const sections: { heading: string; items: readonly Ask[] }[] = [];
  let left = room['2x2'] - cost.more;
  for (const item of asks) {
    const heading = headingOf(item.ask.by, sunday);
    const last = sections.at(-1);
    const isNeedsHeading = last?.heading !== heading;
    const spent = cost.twoLines + (isNeedsHeading ? cost.heading : 0);
    if (left < spent) break;
    left -= spent;
    if (last && !isNeedsHeading) last.items = [...last.items, item];
    else sections.push({ heading, items: [item] });
  }
  const drawn = sections.reduce((sum, section) => sum + section.items.length, 0);
  const doneRoom = left - cost.heading;
  const done = fitting(
    entries.filter((entry) => !entry.isVoided),
    doneRoom,
    cost.row,
  ).slice(0, 3);
  return (
    <Stack gap="sm">
      {sections.map(({ heading, items }) => (
        <Stack key={heading} gap="xs">
          <Text kind="label">{heading}</Text>
          <RowList label={heading} isRuled>
            {items.map((item) => (
              <AskRow
                key={`${item.goal.id}-${item.track.trackId}`}
                item={item}
                people={people}
                isLoggable={isLoggable}
              />
            ))}
          </RowList>
        </Stack>
      ))}
      {asks.length > drawn ? (
        <Text size="sm" tone="quiet">{`And ${asks.length - drawn} more`}</Text>
      ) : null}
      {done.length > 0 && asks.length === drawn ? (
        <Stack gap="xs">
          <Text kind="label">Done this week</Text>
          <RowList label="Done this week" isRuled>
            {done.map((entry) => (
              <ListRow
                key={entry.id}
                name={entry.goalTitle ?? ''}
                detail={entry.on === today ? 'Today' : weekdayName(entry.on).slice(0, 3)}
              />
            ))}
          </RowList>
        </Stack>
      ) : null}
    </Stack>
  );
}

/**
What is still asked of the family this week and this month, with what was done.
*/
export function DueTile({ size }: WidgetProperties<Record<string, never>>) {
  const { people } = useFamily();
  const { today } = useNow();
  const goals = useGoalList({ state: 'active' });
  const week = weekOf(today);
  const entries = useAllGoalEntries({ from: week[0] ?? addDays(today, -6), to: today });
  return (
    <WidgetTile
      label="Still to do"
      query={goals}
      isEmpty={(data) => openAsks(data.goals).length === 0}
      emptyTitle="Nothing left to do"
    >
      {(data) => (
        <DueView
          goals={data.goals}
          entries={entries.data?.entries ?? []}
          size={size}
          people={people}
          today={today}
          isLoggable
        />
      )}
    </WidgetTile>
  );
}
