import { Box, Group, Progress, Stack } from '@mantine/core';
import { Link } from 'react-router';
import type { ChorePerson } from '@/lib/wire';
import { shortDay } from '@/lib/dates';
import type { WidgetProperties } from '@/shared/board';
import { useFamily } from '@/shared/board';
import {
  Callout,
  PersonAvatar,
  Text,
  TextLink,
  Tile,
  Title,
  personColours,
  MoreLine,
  useFitting,
  tileSpan,
} from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from '../api/useChoresBoard';
import { useTickChore } from '../api/useTickChore';
import { useUntickChore } from '../api/useUntickChore';
import { AddJobButton } from '../parts/AddJobButton';
import { JobRow } from '../parts/JobRow';
import { PlaceBadge } from '../parts/PlaceBadge';
import { ordinal } from '../parts/ordinal';
import { useReader } from '../parts/useReader';

interface PersonJobsProperties {
  name: string;
  color: string;
  person: ChorePerson;
  size: TileSize;
  /**
  Called with the job and what its tick should become.
  */
  onTick: (jobId: number, isDone: boolean) => void;
  /**
  What the server said when a tick was refused.
  */
  error?: string | undefined;
  /**
  The person's page when this reader may open it, so the name is a link.
  */
  href?: string | undefined;
  /**
  Draws the + for a parent. Off in the gallery.
  */
  isAddable?: boolean | undefined;
}

function Head({
  name,
  color,
  person,
  href,
  isAddable = false,
}: Pick<PersonJobsProperties, 'name' | 'color' | 'person' | 'href' | 'isAddable'>) {
  return (
    <Group justify="space-between" wrap="nowrap" gap="sm" miw={0}>
      <Group gap="sm" wrap="nowrap" miw={0}>
        <PersonAvatar name={name} color={color} />
        <Title order={3}>
          {href === undefined ? (
            name
          ) : (
            <TextLink kind="plain" component={Link} to={href}>
              {name}
            </TextLink>
          )}
        </Title>
      </Group>
      <Group gap="xs" wrap="nowrap">
        <PlaceBadge place={person.place} stars={person.starsThisWeek} />
        {isAddable ? <AddJobButton personId={person.personId} name={name} /> : null}
      </Group>
    </Group>
  );
}

/**
The 1x1 view: how many of the jobs due so far are done, and what is still to do, as many as fit.
*/
function Glance({ person }: { person: ChorePerson }) {
  const open = person.jobs.filter((job) => !job.isDone);
  const percent = person.dueSoFar === 0 ? 0 : (person.doneSoFar / person.dueSoFar) * 100;
  const { ref, shown } = useFitting<HTMLDivElement>(1, open.map((job) => job.id).join('|'));
  const count = shown ?? open.length;
  const more = open.length - count;
  return (
    <>
      <Stack gap="xs" justify="center">
        <Group gap="xs" align="baseline" wrap="wrap">
          <Title order={1}>{`${person.doneSoFar} of ${person.dueSoFar}`}</Title>
          <Text kind="strong">done</Text>
        </Group>
        <Progress value={percent} aria-label="Jobs done so far" />
      </Stack>
      <Text size="sm" tone="quiet">
        {open.length === 0 ? 'All done' : 'Still to do'}
      </Text>
      <Stack ref={ref} gap={0} flex={1} mih={0} miw={0} style={{ overflow: 'hidden' }}>
        {open.slice(0, count).map((job) => (
          <Text key={job.id} kind="strong">
            {job.title}
          </Text>
        ))}
        {more > 0 ? <MoreLine count={more} /> : null}
      </Stack>
    </>
  );
}

function againstLast(stars: number, lastWeek: number): string {
  return stars >= lastWeek
    ? `+${stars - lastWeek} on last week`
    : `${stars - lastWeek} on last week`;
}

/**
The last four weeks and this one, for the 2x2 view.
*/
function Summary({ person }: { person: ChorePerson }) {
  const weeks = person.weeks ?? [];
  const lastWeek = person.starsLastWeek;
  const stars = person.starsThisWeek;
  return (
    <Stack gap="xs">
      {weeks.length > 0 ? (
        <>
          <Text kind="label">Last four weeks</Text>
          <Group gap="md" align="flex-start" wrap="wrap">
            {weeks.map((week) => (
              <Box key={week.weekStart}>
                <Text size="sm" tone="quiet">{`Week of ${shortDay(week.weekStart)}`}</Text>
                <Text kind="strong">
                  {week.place > 0 ? `${week.stars} ★, ${ordinal(week.place)}` : `${week.stars} ★`}
                </Text>
              </Box>
            ))}
          </Group>
        </>
      ) : null}
      <Group justify="space-between" wrap="nowrap" gap="sm">
        <Text>Done so far this week</Text>
        <Text kind="strong">{`${person.doneSoFar} of ${person.dueSoFar}`}</Text>
      </Group>
      {stars === undefined ? null : (
        <Group justify="space-between" wrap="nowrap" gap="sm">
          <Text>Stars this week</Text>
          <Text kind="strong">
            {lastWeek === undefined ? `${stars} ★` : `${stars} ★, ${againstLast(stars, lastWeek)}`}
          </Text>
        </Group>
      )}
      <Group justify="space-between" wrap="nowrap" gap="sm">
        <Text>Still to do</Text>
        <Text kind="strong">
          {person.leftThisWeek === 0
            ? 'Nothing'
            : `${person.leftThisWeek} ${person.leftThisWeek === 1 ? 'job' : 'jobs'}, up to ${person.leftStars} ★`}
        </Text>
      </Group>
    </Stack>
  );
}

function JobList({
  person,
  rows,
  onTick,
}: Pick<PersonJobsProperties, 'person' | 'onTick'> & { rows: number }) {
  // As many jobs as the tile has room for, then how many were left out.
  const { ref, shown: fitted } = useFitting<HTMLDivElement>(
    1,
    person.jobs.map((job) => `${job.id}${job.isDone ? 'd' : ''}`).join('|'),
  );
  const count = fitted ?? person.jobs.length;
  const more = person.jobs.length - count;
  return (
    <Stack ref={ref} gap="xs" flex={1} mih={0} miw={0} style={{ overflow: 'hidden' }}>
      {person.jobs.slice(0, count).map((job) => (
        <JobRow
          key={job.id}
          job={job}
          size={rows > 1 ? 'lg' : 'md'}
          onTick={(isDone) => {
            onTick(job.id, isDone);
          }}
        />
      ))}
      {more > 0 ? <MoreLine count={more} /> : null}
      {person.jobs.length === 0 ? <Text tone="quiet">No jobs this week</Text> : null}
    </Stack>
  );
}

function PersonJobs({
  name,
  color,
  person,
  size,
  onTick,
  error,
  href,
  isAddable,
}: PersonJobsProperties) {
  const { cols, rows } = tileSpan(size);
  const isGlance = cols === 1;
  return (
    <Tile color={color} name={`${name}'s jobs`}>
      <Head name={name} color={color} person={person} href={href} isAddable={isAddable} />
      {error ? (
        <Callout kind="error" title="Could not tick it">
          {error}
        </Callout>
      ) : null}
      {isGlance ? (
        <Glance person={person} />
      ) : (
        <JobList person={person} rows={rows} onTick={onTick} />
      )}
      {rows > 1 && cols > 1 ? <Summary person={person} /> : null}
    </Tile>
  );
}

/**
The jobs with their ticks wired to the server, and the face step a tick asks for when nobody is here.
*/
function Ticking(properties: Omit<PersonJobsProperties, 'onTick' | 'error'>) {
  const ticking = useTickChore(undefined, properties.person.personId);
  const unticking = useUntickChore();
  const error = ticking.error ?? unticking.error;
  const here = useReader();
  const id = properties.person.personId;
  // A parent opens anyone's page; anyone else only their own.
  const href = here.isParent || here.personId === id ? `/me/${String(id)}` : undefined;
  return (
    <>
      <PersonJobs
        {...properties}
        href={href}
        isAddable
        error={error?.message}
        onTick={(jobId, isDone) => {
          (isDone ? ticking.tick : unticking.untick)({ jobId });
        }}
      />
      {ticking.dialog}
      {unticking.dialog}
    </>
  );
}

/**
One person's jobs on a board, in their color: at 1x1 how many are done and what is left, at 2x1 each job with its tick and stars, at 2x2 the week against last week.
*/
export function PersonJobsTile({ settings, size }: WidgetProperties<{ personId: number }>) {
  const { people } = useFamily();
  const board = useChoresBoard();
  const who = people.find((candidate) => candidate.id === settings.personId);
  return (
    <QueryState query={board} errorTitle="Could not load the chores">
      {({ people: shares }) => {
        const person = shares.find((candidate) => candidate.personId === settings.personId);
        return person && who ? (
          <Ticking name={who.name} color={who.color} person={person} size={size} />
        ) : (
          <Tile name="A person's jobs">
            <Text tone="quiet">No jobs to show</Text>
          </Tile>
        );
      }}
    </QueryState>
  );
}

const made: ChorePerson = {
  personId: 0,
  starsThisWeek: 9,
  place: 1,
  doneSoFar: 2,
  dueSoFar: 3,
  leftThisWeek: 1,
  leftStars: 1,
  jobs: [
    {
      id: 1,
      title: 'Feed the dogs',
      note: '',
      cadence: 'daily',
      stars: 1,
      dayPart: 'anytime',
      sortOrder: 1,
      due: 'today',
      isDone: true,
    },
    {
      id: 2,
      title: 'Tidy my room',
      note: '',
      cadence: 'daily',
      stars: 1,
      dayPart: 'anytime',
      sortOrder: 2,
      due: 'today',
      isDone: false,
    },
  ],
};

function noop() {
  // The gallery's tile is not for ticking.
}

/**
The tile with made-up jobs, for the gallery.
*/
export function PersonJobsPreview() {
  return (
    <PersonJobs name="Fi" color={personColours[2].value} person={made} size="2x1" onTick={noop} />
  );
}
