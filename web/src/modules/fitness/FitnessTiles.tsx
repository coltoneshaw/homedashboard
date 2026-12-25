import { Group, Stack, UnstyledButton } from '@mantine/core';
import type { ReactNode } from 'react';
import type { FitnessPerson, FitnessWeek, FitnessWorkout } from '@/lib/wire';
import { WEEKDAYS, weekdayOf } from '@/lib/dates';
import { MoreForParentsLine, useFamily, useOpenSheet, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { FitList, Icon, Notice, PersonAvatar, Text, Tile, Title, pick } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { AddButtons } from './AddButtons';
import classes from './FitnessTiles.module.css';
import { kindIcon } from './kinds';
import { WORKOUT_SHEET } from './sheetIds';
import { lastWeekText, milesText, workoutDetail, workoutName } from './fitnessWords';
import { previewPeople, previewPerson } from './previewWeek';
import { BigScore, PaceBadge, ScoreLine } from './Score';
import { useFitnessWeek } from './useFitnessWeek';
import { WeekFit, WeekStrip } from './WeekStrip';
import { useShownUnit } from './shownUnit';
import { WithWeightUnit } from './WithWeightUnit';

/**
What a per-person tile keeps: whose training it shows.
*/
export interface PersonSettings {
  personId: number;
}

/**
The quiet tile for a reader who is sent nothing: one control, no names, no count.
*/
export function Kept({ isKept }: { isKept: boolean }) {
  return isKept ? (
    <Stack flex={1} justify="center">
      <MoreForParentsLine isMore form="tile" />
    </Stack>
  ) : (
    <Notice kind="not-shown" title="Not shown here" />
  );
}

interface PersonTileProperties {
  personId: number;
  label: string;
  emptyTitle: string;
  isEmpty: (person: FitnessPerson) => boolean;
  children: (person: FitnessPerson) => ReactNode;
}

/**
One parent's tile on the week the server sent. A parent the reader is not
sent draws the quiet tile and nothing about them.
*/
export function PersonTile({
  personId,
  label,
  emptyTitle,
  isEmpty,
  children,
}: PersonTileProperties) {
  const week = useFitnessWeek();
  const who = useFamily().people.find((person) => person.id === personId);
  const find = (data: FitnessWeek) => data.people.find((person) => person.personId === personId);
  const shown = week.data && find(week.data);
  // The name and the color only for someone the server sent.
  const frame = shown !== undefined &&
    who !== undefined && {
      hint: who.name,
      owner: { color: who.color },
      title: `${who.name}: ${label}`,
    };
  return (
    <WidgetTile
      label={label}
      {...(frame === false ? {} : frame)}
      query={week}
      isEmpty={(data) => {
        const person = find(data);
        return person !== undefined && isEmpty(person);
      }}
      emptyTitle={emptyTitle}
    >
      {(data) => {
        const person = find(data);
        return person ? (
          <WithWeightUnit>{children(person)}</WithWeightUnit>
        ) : (
          <Kept isKept={data.isKept} />
        );
      }}
    </WidgetTile>
  );
}

function hasNothing(person: FitnessPerson): boolean {
  return person.plan.length === 0 && person.days.every((day) => day.workouts.length === 0);
}

function workoutsOf(person: FitnessPerson): FitnessWorkout[] {
  // Newest first: the days are Monday first and each day's sessions oldest first.
  return person.days.flatMap((day) => day.workouts).toReversed();
}

// ------------------------------------------------------------ done

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <Group gap="md" wrap="nowrap">
      <Text tone="quiet" w="6em">
        {label}
      </Text>
      <Text kind="strong">{value}</Text>
    </Group>
  );
}

function DoneBody({ person, size }: { person: FitnessPerson; size: TileSize }) {
  const last = lastWeekText(person.lastWeek);
  if (size === '1x1') {
    return (
      <Stack gap="xs" flex={1} miw={0}>
        <BigScore person={person} />
        <Group>
          <PaceBadge person={person} />
        </Group>
        <Stack gap={0} mt="auto" miw={0}>
          {person.hundredthMiles > 0 ? (
            <Text truncate>{milesText(person.hundredthMiles)} mi run</Text>
          ) : null}
          {last === undefined ? null : (
            <Text tone="quiet" truncate>
              Last week {last}
            </Text>
          )}
        </Stack>
      </Stack>
    );
  }
  return (
    <Stack gap="sm" flex={1}>
      <Group gap="md" wrap="nowrap">
        <BigScore person={person} />
        <PaceBadge person={person} />
      </Group>
      <Stack gap="xs">
        {person.hundredthMiles > 0 ? (
          <Fact label="Run" value={`${milesText(person.hundredthMiles)} mi`} />
        ) : null}
        {last === undefined ? null : <Fact label="Last week" value={last} />}
      </Stack>
    </Stack>
  );
}

/**
How far through the week's plan one parent is: the score, On pace or
Behind, the miles run and last week.
*/
export function DoneTile({ settings, size }: WidgetProperties<PersonSettings>) {
  return (
    <PersonTile
      personId={settings.personId}
      label="Done"
      emptyTitle="Nothing yet"
      isEmpty={() => false}
    >
      {(person) => <DoneBody person={person} size={size} />}
    </PersonTile>
  );
}

// ------------------------------------------------------------ the week

function WeekBody({
  person,
  size,
  onOpen,
}: {
  person: FitnessPerson;
  size: TileSize;
  onOpen?: (id: number) => void;
}) {
  // The score is the Done tile's; the week shows the days and what was in them.
  if (size === '2x1') {
    return (
      <Stack flex={1} justify="center" miw={0}>
        <WeekStrip days={person.days} words />
      </Stack>
    );
  }
  return <WeekFit days={person.days} {...(onOpen && { onOpen })} />;
}

/**
One parent's week, Monday to Sunday: what was done and what is still planned.
*/
export function WeekTile({ settings, size }: WidgetProperties<PersonSettings>) {
  const { open } = useOpenSheet();
  return (
    <PersonTile
      personId={settings.personId}
      label="This week"
      emptyTitle="No plan yet"
      isEmpty={hasNothing}
    >
      {(person) => (
        <WeekBody
          person={person}
          size={size}
          onOpen={(id) => {
            open(WORKOUT_SHEET, String(id));
          }}
        />
      )}
    </PersonTile>
  );
}

// ------------------------------------------------------------ the log

function LogRow({
  workout,
  isDense = false,
  onOpen,
}: {
  workout: FitnessWorkout;
  /**
  One line, the day and the name, for a tile with little room.
  */
  isDense?: boolean;
  onOpen?: (() => void) | undefined;
}) {
  const unit = useShownUnit();
  const detail = workoutDetail(workout, unit);
  const weekday = WEEKDAYS.short[weekdayOf(workout.day) - 1] ?? '';
  const row = (
    <Group gap="sm" wrap="nowrap" align="flex-start" miw={0} py={isDense ? 0 : 'xs'}>
      <Text kind="strong" w="2.5em">
        {weekday}
      </Text>
      <Stack gap={0} miw={0}>
        <Group gap="xs" wrap="nowrap" miw={0} align="flex-start">
          <Icon of={kindIcon(workout.kind)} size="sm" tone="quiet" />
          <Text kind="strong">{workoutName(workout)}</Text>
        </Group>
        {isDense || detail === '' ? null : (
          <Text size="sm" tone="quiet">
            {detail}
          </Text>
        )}
      </Stack>
    </Group>
  );
  if (!onOpen) return row;
  return (
    <UnstyledButton
      className={pick(classes, 'press')}
      onClick={onOpen}
      aria-label={`${workoutName(workout)}, ${WEEKDAYS.long[weekdayOf(workout.day) - 1] ?? ''}`}
    >
      {row}
    </UnstyledButton>
  );
}

function LogBody({
  person,
  size,
  onOpen,
  canAdd = false,
}: {
  person: FitnessPerson;
  size: TileSize;
  onOpen?: (id: number) => void;
  canAdd?: boolean;
}) {
  // Last week is the Done tile's; the tall log has room to say it again.
  const last = size === '2x2' ? lastWeekText(person.lastWeek) : undefined;
  const workouts = workoutsOf(person);
  // A wide, short tile keeps the buttons beside the list, so the list has the
  // tile's height for at least one row.
  const isBeside = size === '2x1';
  const add = canAdd ? <AddButtons personId={person.personId} isStacked={isBeside} /> : null;
  const list = (
    <Stack gap="sm" flex={1} miw={0} mih={0}>
      {workouts.length === 0 ? <Text tone="quiet">Nothing yet this week</Text> : null}
      <FitList
        label="This week's workouts"
        items={workouts}
        keyOf={(workout) => String(workout.id)}
        noun="workouts"
        singular="workout"
        levels={2}
      >
        {(workout, level) => (
          <LogRow
            workout={workout}
            isDense={level > 0}
            onOpen={
              onOpen &&
              (() => {
                onOpen(workout.id);
              })
            }
          />
        )}
      </FitList>
      {last === undefined ? null : (
        <Text tone="quiet" mt="auto">
          Last week {last}
        </Text>
      )}
      {isBeside ? null : add}
    </Stack>
  );
  if (!isBeside || add === null) return list;
  return (
    <Group gap="md" flex={1} miw={0} mih={0} align="stretch" wrap="nowrap">
      {list}
      {add}
    </Group>
  );
}

/**
One parent's sessions this week, newest first, as many as fit.
*/
export function LogTile({ settings, size }: WidgetProperties<PersonSettings>) {
  const { open } = useOpenSheet();
  return (
    <PersonTile
      personId={settings.personId}
      label="Log"
      emptyTitle="Nothing yet this week"
      isEmpty={() => false}
    >
      {(person) => (
        <LogBody
          person={person}
          size={size}
          canAdd
          onOpen={(id) => {
            open(WORKOUT_SHEET, String(id));
          }}
        />
      )}
    </PersonTile>
  );
}

// ------------------------------------------------------------ everyone

function PersonRow({
  person,
  who,
}: {
  person: FitnessPerson;
  who: { name: string; color: string } | undefined;
}) {
  return (
    <Group justify="space-between" wrap="nowrap" gap="sm" miw={0} py="xs">
      {/* A person the family list does not name still has the score the server sent. */}
      <Group gap="sm" wrap="nowrap" miw={0}>
        {who ? (
          <>
            <PersonAvatar name={who.name} color={who.color} />
            <Text kind="strong" truncate>
              {who.name}
            </Text>
          </>
        ) : null}
      </Group>
      <ScoreLine person={person} />
    </Group>
  );
}

function PeopleBody({
  people,
  nameOf,
}: {
  people: readonly FitnessPerson[];
  nameOf: (personId: number) => { name: string; color: string } | undefined;
}) {
  return (
    <Stack gap={0} miw={0}>
      {people.map((person) => (
        <PersonRow key={person.personId} person={person} who={nameOf(person.personId)} />
      ))}
    </Stack>
  );
}

/**
The whole page for a reader the server sends nobody, on the Fitness board:
whose screen this is, and the door to the rest.
*/
function ForTheParents() {
  return (
    <Stack flex={1} justify="center" align="center" gap="lg">
      <Title order={2} ta="center">
        Fitness is for the parents
      </Title>
      <MoreForParentsLine isMore form="tile" />
    </Stack>
  );
}

/**
Each parent's score this week on one tile, for Today and the wall. At its wide
size, the one tile of the Fitness board for a reader sent nobody, it fills the
row and says whose screen this is.
*/
export function PeopleTile({ size }: WidgetProperties<Record<string, never>>) {
  const week = useFitnessWeek();
  const { people: family } = useFamily();
  const nameOf = (personId: number) => family.find((person) => person.id === personId);
  return (
    <WidgetTile
      label="Workouts"
      hint="this week"
      query={week}
      isEmpty={(data) => data.people.length === 0 && !data.isKept}
      emptyTitle="Nobody keeps workouts"
    >
      {(data) =>
        data.people.length === 0 ? (
          size === '6x2' && data.isKept ? (
            <ForTheParents />
          ) : (
            <Kept isKept={data.isKept} />
          )
        ) : (
          <Stack gap="sm" flex={1}>
            <PeopleBody people={data.people} nameOf={nameOf} />
            <MoreForParentsLine isMore={data.isKept} />
          </Stack>
        )
      }
    </WidgetTile>
  );
}

// ------------------------------------------------------------ the gallery

export function DonePreview() {
  return (
    <Tile label="Done" hint="this week">
      <DoneBody person={previewPerson} size="1x1" />
    </Tile>
  );
}

export function WeekPreview() {
  return (
    <Tile label="This week">
      <WeekBody person={previewPerson} size="3x1" />
    </Tile>
  );
}

export function LogPreview() {
  return (
    <Tile label="Log" hint="this week">
      <LogBody person={previewPerson} size="2x1" />
    </Tile>
  );
}

export function PeoplePreview() {
  return (
    <Tile label="Workouts" hint="this week">
      <PeopleBody
        people={previewPeople.map((entry) => entry.person)}
        nameOf={(personId) => previewPeople.find((entry) => entry.person.personId === personId)}
      />
    </Tile>
  );
}
