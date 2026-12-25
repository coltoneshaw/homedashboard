import { Group, Progress, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { useNavigate } from 'react-router';
import type { ChoreItem, ChorePerson, ChoresBoard } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { Callout, FitList, Text, Tile, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useTickChore } from '../api/useTickChore';
import { useUntickChore } from '../api/useUntickChore';
import { GrabRow } from '../parts/GrabRow';
import { JobRow } from '../parts/JobRow';
import { periodWords, splitJobs } from './mineJobs';
import { useMine, useTileSize } from './useMine';

interface Taps {
  tick: (job: ChoreItem) => void;
  isPending: boolean;
  /**
  A grab is "I'll do it": a tick, never an untick.
  */
  take: (job: ChoreItem) => void;
  /**
  Set when the server says this reader may not tick these jobs: "Fi's job".
  */
  lockedNote?: string | undefined;
}

interface Entry {
  key: string;
  heading?: string;
  node: ReactNode;
  /**
  The same row denser, drawn before a row is left out of a tile short of room.
  */
  dense?: ReactNode;
}

/**
Rows that take the room the tile has left: as many as fit, then "+N more" to the Chores page.
*/
function Fitted({ entries }: { entries: readonly Entry[] }) {
  const navigate = useNavigate();
  return (
    <FitList
      label="Jobs"
      noun="jobs"
      items={entries}
      keyOf={(entry) => entry.key}
      levels={2}
      onMore={() => {
        void navigate('/chores');
      }}
    >
      {(entry, level) => (
        <Stack gap="xs">
          {entry.heading ? <Text kind="label">{entry.heading}</Text> : null}
          {level === 1 && entry.dense ? entry.dense : entry.node}
        </Stack>
      )}
    </FitList>
  );
}

function jobEntry(
  job: ChoreItem,
  {
    color,
    taps,
    heading,
    withWhen,
    size = 'lg',
  }: {
    color?: string | undefined;
    taps: Taps;
    heading?: string;
    withWhen: boolean;
    size?: 'md' | 'lg';
  },
): Entry {
  const hasWhen = withWhen && job.cadence !== 'daily' && job.cadence !== 'once';
  const row = (rowSize: 'md' | 'lg') => (
    <JobRow
      job={job}
      size={rowSize}
      isPlain={!withWhen}
      lockedNote={taps.lockedNote}
      {...(color && { color })}
      {...(hasWhen && { detail: periodWords(job) })}
      onTick={() => {
        taps.tick(job);
      }}
    />
  );
  return {
    key: `${job.id}${job.isDone ? 'x' : ''}`,
    ...(heading !== undefined && { heading }),
    node: row(size),
    ...(size === 'lg' && { dense: row('md') }),
  };
}

/**
The smallest view: how many are left this week, the next one to tap, then the one after and what is done.
*/
function Smallest({ person, color, taps }: ViewProperties) {
  const { today } = splitJobs(person);
  const open = today.filter((job) => !job.isDone);
  const done = today.find((job) => job.isDone);
  const [next, after] = open;
  const entries: Entry[] = [
    ...(next ? [{ ...jobEntry(next, { color, taps, withWhen: false, size: 'md' }) }] : []),
    ...(after ? [{ key: 'after', node: <Text size="sm">{`Then: ${after.title}`}</Text> }] : []),
    ...(done
      ? [{ key: 'done', node: <Text size="sm" tone="quiet">{`Done today: ${done.title}`}</Text> }]
      : []),
  ];
  return (
    <>
      <Group gap="sm" align="baseline" wrap="nowrap">
        <Title order={1} isHeading={false}>
          {person.leftThisWeek === 0 ? 'All done' : person.leftThisWeek}
        </Title>
        {person.leftThisWeek === 0 ? null : <Text kind="strong">left this week</Text>}
      </Group>
      {person.leftToday > 0 ? <Text size="sm">{`${person.leftToday} left today`}</Text> : null}
      <Fitted entries={entries} />
    </>
  );
}

/**
Today's jobs, done ones struck through, and what else is coming this week or month.
*/
function Wide({ person, color, taps }: ViewProperties) {
  const { today, later } = splitJobs(person);
  const next = later.find((job) => !job.isDone);
  return (
    <>
      <Fitted entries={today.map((job) => jobEntry(job, { color, taps, withWhen: false }))} />
      {next ? (
        <Text size="sm" tone="quiet">
          {`Also: ${next.title}, ${next.stars} ★, ${next.cadence === 'monthly' ? 'this month' : 'this week'}`}
        </Text>
      ) : null}
    </>
  );
}

/**
Today, then the week and month so far, then what is up for grabs.
*/
function Whole({ person, color, taps, grabs }: ViewProperties) {
  const { today, later } = splitJobs(person);
  const entries: Entry[] = [
    ...today.map((job, index) =>
      jobEntry(job, { color, taps, withWhen: true, ...(index === 0 && { heading: 'Today' }) }),
    ),
    ...later.map((job, index) =>
      jobEntry(job, {
        color,
        taps,
        withWhen: true,
        ...(index === 0 && { heading: 'This week and this month' }),
      }),
    ),
    ...grabs
      .filter((job) => !job.isDone)
      .map((job, index): Entry => ({
        key: `grab${job.id}`,
        ...(index === 0 && { heading: 'More stars: up for grabs' }),
        node: (
          <GrabRow
            job={job}
            isPending={taps.isPending}
            onTake={() => {
              taps.take(job);
            }}
          />
        ),
      })),
  ];
  return (
    <>
      <Fitted entries={entries} />
      <Stack gap="xs" mt="auto">
        {person.leftStars > 0 ? (
          <Text size="sm" tone="quiet">
            {`Up to ${person.leftStars} more stars from my jobs this week.`}
          </Text>
        ) : null}
      </Stack>
    </>
  );
}

interface ViewProperties {
  person: ChorePerson;
  color?: string | undefined;
  taps: Taps;
  grabs: readonly ChoreItem[];
}

function ViewOf({ size, ...properties }: ViewProperties & { size: TileSize }) {
  if (size === '1x1') return <Smallest {...properties} />;
  if (size === '2x1') return <Wide {...properties} />;
  return <Whole {...properties} />;
}

function leftWords(left: number) {
  return left === 0 ? 'All done' : `${left} left this week`;
}

function lockedWords(name: string | undefined): string {
  return name === undefined ? 'Not your job' : `${name}'s job`;
}

function Body({
  board,
  personId,
  color,
  name,
  size,
}: {
  board: ChoresBoard;
  personId: number;
  color?: string | undefined;
  name?: string | undefined;
  size: TileSize;
}) {
  const ticker = useTickChore(undefined, personId);
  const unticker = useUntickChore();
  const person = board.people.find((candidate) => candidate.personId === personId);
  if (!person) return null;
  const isBusy = ticker.isPending || unticker.isPending;
  const taps: Taps = {
    isPending: isBusy,
    lockedNote: person.canTick ? undefined : lockedWords(name),
    tick: (job) => {
      if (isBusy) return;
      if (job.isDone) unticker.untick({ jobId: job.id });
      else ticker.tick({ jobId: job.id });
    },
    take: (job) => {
      if (isBusy) return;
      ticker.tick({ jobId: job.id });
    },
  };
  const failure = ticker.error ?? unticker.error;
  return (
    <>
      {size === '1x1' ? null : (
        <Group gap="sm" wrap="nowrap" justify="flex-end">
          {size === '2x2' && person.dueSoFar > 0 ? (
            <Progress
              size="md"
              flex={1}
              value={(person.doneSoFar / person.dueSoFar) * 100}
              aria-label={`${person.doneSoFar} of ${person.dueSoFar} jobs done`}
            />
          ) : null}
          <Text size="sm" kind="strong" ta="right">
            {size === '2x2' && person.dueSoFar > 0
              ? `${person.doneSoFar} of ${person.dueSoFar} done`
              : leftWords(person.leftThisWeek)}
          </Text>
        </Group>
      )}
      {failure ? (
        <Callout kind="error" title="Not done">
          {failure.message}
        </Callout>
      ) : null}
      <ViewOf size={size} person={person} color={color} taps={taps} grabs={board.grabs} />
      {ticker.dialog}
      {unticker.dialog}
    </>
  );
}

/**
One person's jobs on their own board: one tap each, a view for each size.
*/
export function MyJobsTile() {
  const { query, personId, who, size } = useMine();
  return (
    <Tile label={who ? `${who.name}'s jobs` : 'My jobs'} name="My jobs">
      <QueryState query={query} errorTitle="Could not load jobs">
        {(board) =>
          personId === undefined ? (
            <Text tone="quiet">No jobs yet</Text>
          ) : (
            <Body
              board={board}
              personId={personId}
              color={who?.color}
              name={who?.name}
              size={size}
            />
          )
        }
      </QueryState>
    </Tile>
  );
}

const made: ChorePerson = {
  personId: 0,
  doneSoFar: 2,
  dueSoFar: 4,
  leftThisWeek: 3,
  leftStars: 5,
  leftToday: 0,
  canTick: true,
  jobs: [
    {
      id: 1,
      title: 'Set the table',
      note: '',
      cadence: 'daily',
      stars: 1,
      dayPart: 'evening',
      sortOrder: 1,
      due: 'today',
      isDone: true,
      canUntick: false,
      weekDone: [true, true, false, false, false, false, false],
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
      canUntick: false,
      weekDone: [true, false, false, false, false, false, false],
    },
    {
      id: 3,
      title: 'Shoes on the rack',
      note: '',
      cadence: 'daily',
      stars: 1,
      dayPart: 'anytime',
      sortOrder: 3,
      due: 'today',
      isDone: false,
      canUntick: false,
      weekDone: [true, false, false, false, false, false, false],
    },
    {
      id: 4,
      title: 'Tidy the bookshelf',
      note: '',
      cadence: 'monthly',
      stars: 3,
      dayPart: 'anytime',
      sortOrder: 4,
      due: 'month',
      isDone: false,
      canUntick: false,
    },
  ],
};

const madeGrabs: ChoreItem[] = [
  {
    id: 5,
    title: 'Take out the recycling',
    note: '',
    cadence: 'once',
    stars: 2,
    dayPart: 'anytime',
    sortOrder: 5,
    due: 'today',
    isDone: false,
    canUntick: false,
  },
];

/**
The tile with made-up jobs, for the gallery: nothing is asked of the server and a tap does nothing.
*/
export function MyJobsPreview() {
  const size = useTileSize();
  const taps: Taps = { isPending: false, tick: () => undefined, take: () => undefined };
  return (
    <Tile label="My jobs" name="My jobs">
      <ViewOf size={size} person={made} taps={taps} grabs={madeGrabs} />
    </Tile>
  );
}
