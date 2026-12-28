import { Box, Group, Progress, Stack } from '@mantine/core';
import { useNavigate } from 'react-router';
import type { TileSize } from '@/shared/ds';
import {
  Badge,
  FitList,
  Notice,
  PaceBar,
  Panel,
  PersonAvatar,
  pick,
  Text,
  Tile,
  Title,
} from '@/shared/ds';
import { daySpan, weekdayName, weekdayShort } from '@/lib/dates';
import type { ChoreItem, ChoresBoard, ChorePerson } from '@/lib/wire';
import { useCanOpen, useFamily, useNow } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from '../api/useChoresBoard';
import classes from './WeekTile.module.css';

interface Row {
  id: number;
  name: string;
  color: string;
  chores: ChorePerson;
}

type Tally = Pick<ChorePerson, 'doneSoFar' | 'dueSoFar'>;

function doneOf(chores: Tally): string {
  return `${chores.doneSoFar} of ${chores.dueSoFar}`;
}

function percent(chores: Tally): number {
  return chores.dueSoFar === 0 ? 0 : (chores.doneSoFar / chores.dueSoFar) * 100;
}

function StarsBadge({ stars }: { stars?: number | undefined }) {
  return stars === undefined ? null : <Badge tone="family">{`${stars} ★`}</Badge>;
}

/**
The person with the most jobs left, when anyone has any: "Most left: Wren, 3".
*/
function mostLeft(rows: readonly Row[]): Row | undefined {
  const [first] = rows.toSorted((a, b) => b.chores.leftThisWeek - a.chores.leftThisWeek);
  return first && first.chores.leftThisWeek > 0 ? first : undefined;
}

function openJobs(rows: readonly Row[]): { row: Row; job: ChoreItem }[] {
  return rows.flatMap((row) =>
    row.chores.jobs
      .filter((job) => !job.isDone && (job.cadence === 'weekly' || job.cadence === 'monthly'))
      .map((job) => ({ row, job })),
  );
}

function jobSpan(job: ChoreItem, isPast: boolean): string {
  const span = job.cadence === 'monthly' ? 'month' : 'week';
  return isPast ? span.replace(/^./, (first) => first.toUpperCase()) : `This ${span}`;
}

function Grid({ board, rows }: { board: ChoresBoard; rows: readonly Row[] }) {
  return (
    <Box
      role="table"
      aria-label="Jobs done each day"
      style={{
        display: 'grid',
        gridTemplateColumns: 'auto repeat(7, minmax(0, 1fr)) auto',
        gap: 'var(--mantine-spacing-xs)',
        alignItems: 'center',
      }}
    >
      <Box role="row" style={{ display: 'contents' }}>
        <span />
        {board.days.map((day) => (
          <Text
            key={day.date}
            role="columnheader"
            size="sm"
            kind={day.date === board.date ? 'strong' : 'body'}
            ta="center"
            td={day.date === board.date ? 'underline' : undefined}
          >
            <span className={pick(classes, 'full')}>{weekdayShort(day.date)}</span>
            <span className={pick(classes, 'short')} aria-hidden>
              {weekdayName(day.date).slice(0, 1)}
            </span>
          </Text>
        ))}
        <Text role="columnheader" size="sm" ta="center">
          Stars
        </Text>
      </Box>
      {rows.map((row) => (
        <Box key={row.id} role="row" style={{ display: 'contents' }}>
          <PersonAvatar name={row.name} color={row.color} size="sm" />
          {board.days.map((day) => {
            const count = day.done.find((done) => done.personId === row.id)?.count ?? 0;
            return (
              <Panel
                key={day.date}
                role="cell"
                aria-label={`${row.name}, ${weekdayName(day.date)}: ${count}`}
                kind={count > 0 ? 'fill' : 'dashed'}
                {...(count > 0 ? { bg: row.color } : {})}
                ta="center"
                p="xs"
                mih="2.2em"
              >
                {count > 0 ? <Text kind="strong">{count}</Text> : null}
              </Panel>
            );
          })}
          <Box role="cell">
            <StarsBadge stars={row.chores.starsThisWeek} />
          </Box>
        </Box>
      ))}
    </Box>
  );
}

function Rows({ rows }: { rows: readonly Row[] }) {
  const navigate = useNavigate();
  const canOpen = useCanOpen('/chores');
  return (
    <FitList
      label="Each person's jobs"
      noun="people"
      items={rows}
      keyOf={(row) => String(row.id)}
      signature={rows
        .map((row) => `${doneOf(row.chores)}:${row.chores.starsThisWeek ?? ''}`)
        .join(',')}
      {...(canOpen && {
        onMore: () => {
          void navigate('/chores');
        },
      })}
      isTight
      isSpread
    >
      {(row) => (
        <Group wrap="nowrap" gap="md">
          <PersonAvatar name={row.name} color={row.color} size="md" />
          <Text kind="strong" w="5em" miw={0} style={{ overflowWrap: 'anywhere' }}>
            {row.name}
          </Text>
          <Box flex={1} miw={0}>
            <PaceBar
              weight="band"
              value={percent(row.chores)}
              color={row.color}
              label={`${row.name}: ${doneOf(row.chores)} jobs done`}
            />
          </Box>
          {/* The count and the stars keep fixed widths, so every bar ends on one column. */}
          <Text kind="strong" w="4.5em" ta="right">
            {doneOf(row.chores)}
          </Text>
          <Box w="4.5em">
            <StarsBadge stars={row.chores.starsThisWeek} />
          </Box>
        </Group>
      )}
    </FitList>
  );
}

function Faces({ rows }: { rows: readonly Row[] }) {
  return (
    <Group gap="md" wrap="wrap" justify="space-between">
      {rows.map((row) => (
        <Stack key={row.id} gap={0} align="center">
          <PersonAvatar name={row.name} color={row.color} size="sm" />
          <Text size="sm">{doneOf(row.chores)}</Text>
        </Stack>
      ))}
    </Group>
  );
}

function WeekView({ board, size }: { board: ChoresBoard; size: TileSize }) {
  const { people } = useFamily();
  const { today } = useNow();
  const navigate = useNavigate();
  const canOpen = useCanOpen('/chores');
  // A week that has closed is told in the past: nothing is "so far" or "this week" in it.
  const isPast = board.weekEnd < today;
  const rows: Row[] = board.people
    .map((chores) => ({
      chores,
      person: people.find((one) => one.id === chores.personId),
    }))
    .filter((found) => found.person !== undefined)
    .map(({ chores, person }) => ({
      id: chores.personId,
      name: person?.name ?? '',
      color: person?.color ?? '',
      chores,
    }));
  const { family } = board;
  const left = mostLeft(rows);
  const open = openJobs(rows);
  const span = daySpan(board.weekStart, board.weekEnd);
  const done = doneOf(family);
  const stars = `${family.starsThisWeek} ★ ${isPast ? 'banked' : 'to the bank'}`;
  return (
    <Tile label="Jobs this week" {...(size === '1x1' ? {} : { hint: span })}>
      {size === '1x1' ? (
        <Stack gap="sm">
          <Title order={1} isHeading={false}>
            {done}
          </Title>
          <Text kind="strong">{isPast ? 'done' : 'done so far'}</Text>
          <Progress size="sm" value={percent(family)} aria-label={`${done} jobs done`} />
          <Faces rows={rows} />
          <Text kind="strong">{stars}</Text>
          {left ? (
            <Text size="sm">{`Most left: ${left.name}, ${left.chores.leftThisWeek}`}</Text>
          ) : null}
        </Stack>
      ) : null}
      {size === '2x1' ? <Rows rows={rows} /> : null}
      {size === '2x2' ? (
        <Stack gap="md" flex={1} mih={0}>
          <Stack gap="md">
            <Group justify="space-between" align="baseline" wrap="wrap">
              <Group align="baseline" gap="sm" wrap="nowrap">
                <Title order={1} isHeading={false}>
                  {done}
                </Title>
                <Text kind="strong">{isPast ? 'done' : 'done so far'}</Text>
              </Group>
              <Badge tone="family" size="lg">
                {stars}
              </Badge>
            </Group>
            <Grid board={board} rows={rows} />
            {/* The closing lines sit above the open jobs, which show as many as fit under them. */}
            <Stack gap="xs">
              {left ? (
                <Text>{`Most left: ${left.name}, ${left.chores.leftThisWeek} of ${left.chores.dueSoFar}`}</Text>
              ) : null}
              {isPast ? null : (
                <Text>{`Last week the family added ${family.starsLastWeek} ★`}</Text>
              )}
            </Stack>
            {open.length > 0 ? (
              <Text size="sm" kind="strong">
                {isPast ? 'Left open' : 'Still open this week'}
              </Text>
            ) : null}
          </Stack>
          <FitList
            label={isPast ? 'Left open' : 'Still open this week'}
            noun="open jobs"
            items={open}
            {...(canOpen && {
              onMore: () => {
                void navigate('/chores');
              },
            })}
            keyOf={({ row, job }) => `${row.id}-${job.id}`}
          >
            {({ row, job }) => (
              <Group wrap="nowrap" gap="sm">
                <PersonAvatar name={row.name} color={row.color} size="sm" />
                <Text flex={1} miw={0}>
                  {job.title}
                </Text>
                <Text size="sm">{jobSpan(job, isPast)}</Text>
                <Badge tone="family">{`${job.stars} ★`}</Badge>
              </Group>
            )}
          </FitList>
        </Stack>
      ) : null}
    </Tile>
  );
}

/**
How the week's jobs went: how many are done, the stars that earned, and each person's share. Bigger tiles add the week's days and what is still open.
*/
export function WeekTile({
  size,
  settings,
}: Pick<WidgetProperties<{ date?: string }>, 'size'> & {
  settings?: { date?: string } | undefined;
}) {
  const query = useChoresBoard(settings?.date);
  return (
    <QueryState query={query}>
      {(board) =>
        board.family.dueSoFar === 0 && board.people.length === 0 ? (
          <Tile label="Jobs this week">
            <Notice kind="empty" title="No jobs this week" />
          </Tile>
        ) : (
          <WeekView board={board} size={size} />
        )
      }
    </QueryState>
  );
}
