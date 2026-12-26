import { Box, Group, Progress, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { Link, useNavigate } from 'react-router';
import type { ChorePerson } from '@/lib/wire';
import { shortDay } from '@/lib/dates';
import type { WidgetProperties } from '@/shared/board';
import { useFamily } from '@/shared/board';
import {
  FailCallout,
  Notice,
  PersonAvatar,
  Text,
  TextLink,
  Tile,
  Title,
  personColours,
  FitList,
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
import { changeWords } from './change';
import { useLeanSummary } from './useLeanSummary';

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
        <Title order={2} size="h3">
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
function Glance({ person, onMore }: { person: ChorePerson; onMore?: () => void }) {
  const open = person.jobs.filter((job) => !job.isDone);
  const percent = person.dueSoFar === 0 ? 0 : (person.doneSoFar / person.dueSoFar) * 100;
  return (
    <>
      <Stack gap="xs" justify="center">
        <Group gap="xs" align="baseline" wrap="wrap">
          <Title order={1} isHeading={false}>{`${person.doneSoFar} of ${person.dueSoFar}`}</Title>
          <Text kind="strong">done</Text>
        </Group>
        <Progress value={percent} aria-label="Jobs done so far" />
      </Stack>
      <Text size="sm" tone="quiet">
        {open.length === 0 ? 'All done' : 'Still to do'}
      </Text>
      <FitList
        label="Still to do"
        noun="jobs to do"
        items={open}
        keyOf={(job) => String(job.id)}
        isTight
        {...(onMore ? { onMore } : {})}
      >
        {(job) => <Text kind="strong">{job.title}</Text>}
      </FitList>
    </>
  );
}

/**
The last four weeks and this one, for the 2x2 view.
*/
function Summary({ person, isLean }: { person: ChorePerson; isLean: boolean }) {
  const weeks = person.weeks ?? [];
  const stars = person.starsThisWeek;
  return (
    <Stack gap="xs">
      {!isLean && weeks.length > 0 ? (
        <>
          <Text kind="label">Last four weeks</Text>
          <Group gap="md" align="flex-start" wrap="wrap">
            {weeks.map((week) => (
              <Box key={week.weekStart}>
                <Text size="sm" tone="quiet">{`Week of ${shortDay(week.weekStart)}`}</Text>
                <Text kind="strong">
                  {week.place !== undefined && week.place > 0
                    ? `${week.stars} ★, ${ordinal(week.place)}`
                    : `${week.stars} ★`}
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
            {person.starsChange === undefined
              ? `${stars} ★`
              : `${stars} ★, ${changeWords(person.starsChange)}`}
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
  name,
  person,
  rows,
  onTick,
  onMore,
}: Pick<PersonJobsProperties, 'name' | 'person' | 'onTick'> & {
  rows: number;
  onMore?: () => void;
}) {
  // A phone scrolls the page, so rows sit together instead of spreading over the tile.
  const isPhone = useMediaQuery('(max-width: 62em)', false, { getInitialValueInEffect: false });
  if (person.jobs.length === 0) return <Notice kind="empty" title="No jobs this week" />;
  // As many jobs as the tile has room for, then how many were left out.
  return (
    <FitList
      label="Jobs"
      noun="jobs"
      items={person.jobs}
      keyOf={(job) => String(job.id)}
      signature={`${person.canTick}:${person.jobs.map((job) => (job.isDone ? 'd' : '')).join(',')}`}
      levels={2}
      isSpread={rows > 1 && !isPhone}
      {...(onMore ? { onMore } : {})}
    >
      {(job, level) => (
        <JobRow
          job={job}
          size={level === 0 && rows > 1 ? 'lg' : 'md'}
          lockedNote={person.canTick ? undefined : `${name}'s job`}
          onTick={(isDone) => {
            onTick(job.id, isDone);
          }}
        />
      )}
    </FitList>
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
  const navigate = useNavigate();
  const { reference, isLean } = useLeanSummary(person.jobs.length);
  // "+N more" opens the person's own page, where every job is, when the reader may.
  const more = href
    ? {
        onMore: () => {
          void navigate(href);
        },
      }
    : {};
  return (
    <Tile color={color} name={`${name}'s jobs`}>
      <Head name={name} color={color} person={person} href={href} isAddable={isAddable} />
      <FailCallout error={error} />
      {isGlance ? (
        <Glance person={person} {...more} />
      ) : (
        <Box
          ref={reference}
          flex="1 1 0"
          mih={0}
          style={{ display: 'flex', flexDirection: 'column' }}
        >
          <JobList name={name} person={person} rows={rows} onTick={onTick} {...more} />
        </Box>
      )}
      {rows > 1 && cols > 1 ? <Summary person={person} isLean={isLean} /> : null}
    </Tile>
  );
}

/**
The jobs with their ticks wired to the server, and the face step a tick asks for when nobody is here.
*/
function Ticking(properties: Omit<PersonJobsProperties, 'onTick' | 'error'>) {
  const ticking = useTickChore();
  const unticking = useUntickChore();
  const error = ticking.error ?? unticking.error;
  // The name always links to the person's page: whether this reader may open it is the server's to say.
  const href = `/me/${String(properties.person.personId)}`;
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
            <Notice kind="empty" title="No jobs to show" />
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
  leftToday: 0,
  canTick: true,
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
      canUntick: false,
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
