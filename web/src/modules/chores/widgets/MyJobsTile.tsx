import { Group, Progress, Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import type { ChoreItem, ChorePerson, ChoresBoard } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { Button, FailCallout, FitList, Notice, Text, Tile, Title } from '@/shared/ds';
import { useFrame, useOpenSheet } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useTickChore } from '../api/useTickChore';
import { useUntickChore } from '../api/useUntickChore';
import { GrabRow } from '../parts/GrabRow';
import { JobRow } from '../parts/JobRow';
import { previewJobOf } from '../parts/previewJob';
import { PERSON_JOBS } from './ids';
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
Rows that take the room the tile has left: as many as fit, then "+N more" to every one of them.
*/
function Fitted({ entries }: { entries: readonly Entry[] }) {
  const { open } = useOpenSheet();
  const personId = useFrame()?.personId;
  return (
    <FitList
      label="Jobs"
      noun="jobs"
      items={entries}
      keyOf={(entry) => entry.key}
      levels={2}
      onMore={() => {
        if (personId !== undefined) open(PERSON_JOBS, String(personId));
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
  const hasWhen = withWhen && job.stretchLabel !== '';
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
    ...(next ? [jobEntry(next, { color, taps, withWhen: false, size: 'md' })] : []),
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
          {[`Also: ${next.title}`, `${next.stars} ★`, next.stretchName.toLowerCase()]
            .filter((part) => part !== '')
            .join(', ')}
        </Text>
      ) : null}
    </>
  );
}

/**
Today, then the week and month so far, then what is up for grabs: every row,
each group under its word.
*/
function wholeEntries({ person, color, taps, grabs }: ViewProperties, isPopOut = false): Entry[] {
  const size = isPopOut ? 'md' : 'lg';
  const { today, later } = splitJobs(person);
  return [
    ...today.map((job, index) =>
      jobEntry(job, {
        color,
        taps,
        withWhen: true,
        size,
        ...(index === 0 && { heading: 'Today' }),
      }),
    ),
    ...later.map((job, index) =>
      jobEntry(job, {
        color,
        taps,
        withWhen: true,
        size,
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
            isBoxed={isPopOut}
            isPending={taps.isPending}
            onTake={() => {
              taps.take(job);
            }}
          />
        ),
      })),
  ];
}

function StarsLeft({ person }: { person: ChorePerson }) {
  return person.leftStars > 0 ? (
    <Text size="sm" tone="quiet" mt="auto">
      {`Up to ${person.leftStars} more stars from my jobs this week.`}
    </Text>
  ) : null;
}

/**
Today, then the week and month so far, then what is up for grabs.
*/
function Whole(properties: ViewProperties) {
  return (
    <>
      <Fitted entries={wholeEntries(properties)} />
      <StarsLeft person={properties.person} />
    </>
  );
}

/**
Every row of the whole view, for the pop-out "+N more" opens: no row is left out.
*/
function All(properties: ViewProperties) {
  const [isDoneOpen, setDoneOpen] = useState(false);
  const { today } = splitJobs(properties.person);
  // What was done when the pop-out opened folds away; a job ticked while it is
  // open stays where it is, struck through, until the next time it opens.
  const [folded] = useState(() => new Set(today.filter((job) => job.isDone).map((job) => job.id)));
  const doneToday = today.filter((job) => job.isDone && folded.has(job.id));
  const doneIds = new Set(doneToday.map((job) => job.id));
  const person = {
    ...properties.person,
    jobs: properties.person.jobs.filter((job) => !doneIds.has(job.id)),
  };
  const sections: Entry[][] = [];
  const entries = wholeEntries({ ...properties, person }, true);
  for (const entry of entries) {
    if (entry.heading !== undefined || sections.length === 0) sections.push([]);
    sections.at(-1)?.push(entry);
  }
  return (
    <Stack gap="lg">
      {sections.map((section) => (
        <Stack key={section[0]?.key} gap="xs" component="section" aria-label={section[0]?.heading}>
          {section[0]?.heading ? <Text kind="label">{section[0].heading}</Text> : null}
          {section.map((entry) => (
            <div key={entry.key}>{entry.node}</div>
          ))}
        </Stack>
      ))}
      {doneToday.length > 0 ? (
        <Stack gap="xs" component="section" aria-label="Done today">
          <Button
            kind="quiet"
            onClick={() => {
              setDoneOpen(!isDoneOpen);
            }}
          >
            {`Done today (${doneToday.length})`}
          </Button>
          {isDoneOpen
            ? doneToday.map((job) => (
                <div key={job.id}>
                  {
                    jobEntry(job, {
                      color: properties.color,
                      taps: properties.taps,
                      withWhen: true,
                      size: 'md',
                    }).node
                  }
                </div>
              ))
            : null}
        </Stack>
      ) : null}
    </Stack>
  );
}

interface ViewProperties {
  person: ChorePerson;
  color?: string | undefined;
  taps: Taps;
  grabs: readonly ChoreItem[];
}

type ViewSize = TileSize | 'all';

function ViewOf({ size, ...properties }: ViewProperties & { size: ViewSize }) {
  if (size === 'all') return <All {...properties} />;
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

export function Body({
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
  size: ViewSize;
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
      {size === '1x1' || size === 'all' ? null : (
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
      <FailCallout error={failure} />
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
            <Notice kind="empty" title="No jobs yet" />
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
    previewJobOf({
      id: 1,
      title: 'Set the table',
      dayPart: 'evening',
      isDone: true,
      weekDone: [true, true, false, false, false, false, false],
    }),
    previewJobOf({
      id: 2,
      title: 'Tidy my room',
      weekDone: [true, false, false, false, false, false, false],
    }),
    previewJobOf({
      id: 3,
      title: 'Shoes on the rack',
      weekDone: [true, false, false, false, false, false, false],
    }),
    previewJobOf({
      id: 4,
      title: 'Tidy the bookshelf',
      cadence: 'monthly',
      repeatLabel: 'Every month',
      stretchLabel: 'This month, any day',
      stretchName: 'This month',
      isEveryDay: false,
      stars: 3,
      due: 'month',
    }),
  ],
};

const madeGrabs: ChoreItem[] = [
  previewJobOf({
    id: 5,
    title: 'Take out the recycling',
    cadence: 'once',
    repeatLabel: '',
    isEveryDay: false,
    stars: 2,
  }),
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
