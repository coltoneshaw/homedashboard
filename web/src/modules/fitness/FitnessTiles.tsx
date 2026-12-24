import { Group, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import type { FitnessPerson, FitnessWeek, FitnessWorkout } from '@/lib/wire';
import { WEEKDAYS, weekdayOf } from '@/lib/dates';
import { MoreForParentsLine, useFamily, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { FitList, Icon, Notice, PersonAvatar, Text, Tile } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { kindIcon } from './kinds';
import { lastWeekText, milesText, workoutDetail, workoutName } from './fitnessWords';
import { previewPeople, previewPerson } from './previewWeek';
import { BigScore, PaceBadge, ScoreLine } from './Score';
import { useFitnessWeek } from './useFitnessWeek';
import { WeekColumns, WeekStrip } from './WeekStrip';

/**
What a per-person tile keeps: whose training it shows.
*/
export interface PersonSettings {
  personId: number;
}

/**
The quiet tile for a reader who is sent nothing: one control, no names, no count.
*/
function Kept({ isKept }: { isKept: boolean }) {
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
function PersonTile({ personId, label, emptyTitle, isEmpty, children }: PersonTileProperties) {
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
        return person ? children(person) : <Kept isKept={data.isKept} />;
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

export function DoneBody({ person, size }: { person: FitnessPerson; size: TileSize }) {
  const last = lastWeekText(person.lastWeek);
  if (size === '1x1') {
    return (
      <Stack gap="xs" flex={1}>
        <BigScore person={person} />
        <Group>
          <PaceBadge person={person} />
        </Group>
        {last === undefined ? null : (
          <Text tone="quiet" mt="auto">
            Last week {last}
          </Text>
        )}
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

export function WeekBody({ person, size }: { person: FitnessPerson; size: TileSize }) {
  const last = lastWeekText(person.lastWeek);
  if (size === '4x2') {
    return (
      <Stack gap="sm" flex={1} miw={0}>
        <WeekColumns days={person.days} />
        <Group gap="lg" wrap="wrap">
          <ScoreLine person={person} />
          {person.hundredthMiles > 0 ? (
            <Text>{milesText(person.hundredthMiles)} mi run</Text>
          ) : null}
          {last === undefined ? null : <Text>Last week {last}</Text>}
        </Group>
      </Stack>
    );
  }
  return (
    <Stack gap="sm" flex={1} justify="space-between" miw={0}>
      <WeekStrip days={person.days} words={size === '4x1'} />
      <Group gap="lg" wrap="wrap">
        <ScoreLine person={person} />
        {size === '4x1' && person.hundredthMiles > 0 ? (
          <Text>{milesText(person.hundredthMiles)} mi run</Text>
        ) : null}
      </Group>
    </Stack>
  );
}

/**
One parent's week, Monday to Sunday: what was done and what is still planned.
*/
export function WeekTile({ settings, size }: WidgetProperties<PersonSettings>) {
  return (
    <PersonTile
      personId={settings.personId}
      label="This week"
      emptyTitle="No plan yet"
      isEmpty={hasNothing}
    >
      {(person) => <WeekBody person={person} size={size} />}
    </PersonTile>
  );
}

// ------------------------------------------------------------ the log

function LogRow({ workout }: { workout: FitnessWorkout }) {
  const detail = workoutDetail(workout);
  return (
    <Group gap="sm" wrap="nowrap" align="flex-start" miw={0} py="xs">
      <Text kind="strong" w="2.5em">
        {WEEKDAYS.short[weekdayOf(workout.day) - 1]}
      </Text>
      <Stack gap={0} miw={0}>
        <Group gap="xs" wrap="nowrap" miw={0}>
          <Icon of={kindIcon(workout.kind)} size="sm" tone="quiet" />
          <Text kind="strong" truncate>
            {workoutName(workout)}
          </Text>
        </Group>
        {detail === '' ? null : (
          <Text size="sm" tone="quiet" truncate>
            {detail}
          </Text>
        )}
      </Stack>
    </Group>
  );
}

export function LogBody({ person }: { person: FitnessPerson }) {
  const last = lastWeekText(person.lastWeek);
  return (
    <Stack gap="sm" flex={1} miw={0} mih={0}>
      <FitList
        label="This week's workouts"
        items={workoutsOf(person)}
        keyOf={(workout) => String(workout.id)}
        noun="workouts"
      >
        {(workout) => <LogRow workout={workout} />}
      </FitList>
      {last === undefined ? null : (
        <Text tone="quiet" mt="auto">
          Last week {last}
        </Text>
      )}
    </Stack>
  );
}

/**
One parent's sessions this week, newest first, as many as fit.
*/
export function LogTile({ settings }: WidgetProperties<PersonSettings>) {
  return (
    <PersonTile
      personId={settings.personId}
      label="Log"
      emptyTitle="Nothing yet this week"
      isEmpty={(person) => workoutsOf(person).length === 0}
    >
      {(person) => <LogBody person={person} />}
    </PersonTile>
  );
}

// ------------------------------------------------------------ everyone

function PersonRow({
  person,
  name,
  color,
}: {
  person: FitnessPerson;
  name: string;
  color: string;
}) {
  return (
    <Group justify="space-between" wrap="nowrap" gap="sm" miw={0} py="xs">
      <Group gap="sm" wrap="nowrap" miw={0}>
        <PersonAvatar name={name} color={color} />
        <Text kind="strong" truncate>
          {name}
        </Text>
      </Group>
      <ScoreLine person={person} />
    </Group>
  );
}

export function PeopleBody({
  people,
  nameOf,
}: {
  people: readonly FitnessPerson[];
  nameOf: (personId: number) => { name: string; color: string } | undefined;
}) {
  return (
    <Stack gap={0} miw={0}>
      {people.flatMap((person) => {
        const who = nameOf(person.personId);
        return who ? [<PersonRow key={person.personId} person={person} {...who} />] : [];
      })}
    </Stack>
  );
}

/**
Each parent's score this week on one tile, for Today and the wall.
*/
export function PeopleTile() {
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
          <Kept isKept={data.isKept} />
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
      <DoneBody person={previewPerson} size="2x1" />
    </Tile>
  );
}

export function WeekPreview() {
  return (
    <Tile label="This week">
      <WeekBody person={previewPerson} size="4x1" />
    </Tile>
  );
}

export function LogPreview() {
  return (
    <Tile label="Log" hint="this week">
      <LogBody person={previewPerson} />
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
