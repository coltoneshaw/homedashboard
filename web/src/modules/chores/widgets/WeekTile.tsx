import { Box, Group, Progress, Stack } from '@mantine/core';
import { use } from 'react';
import { useElementSize } from '@mantine/hooks';
import type { TileSize } from '@/shared/ds';
import { Badge, Panel, PersonAvatar, pick, Text, Tile, TileFrameContext, Title } from '@/shared/ds';
import { daySpan, weekdayName } from '@/lib/dates';
import type { ChoreItem, ChoresBoard, ChorePerson } from '@/lib/wire';
import { useFamily } from '@/shared/board';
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

function countOf(chores: ChorePerson): string {
  return `${chores.doneSoFar} of ${chores.dueSoFar}`;
}

function percent(chores: ChorePerson): number {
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
            <span className={pick(classes, 'full')}>{weekdayName(day.date).slice(0, 3)}</span>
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
  return (
    <Stack gap="sm">
      {rows.map((row) => (
        <Group key={row.id} wrap="nowrap" gap="md">
          <PersonAvatar name={row.name} color={row.color} size="md" />
          <Text kind="strong" w="5em" miw={0} style={{ overflowWrap: 'anywhere' }}>
            {row.name}
          </Text>
          <Progress
            flex={1}
            size="md"
            value={percent(row.chores)}
            color={row.color}
            aria-label={`${row.name}: ${countOf(row.chores)} jobs done`}
          />
          <Text kind="strong">{countOf(row.chores)}</Text>
          <StarsBadge stars={row.chores.starsThisWeek} />
        </Group>
      ))}
    </Stack>
  );
}

function Faces({ rows }: { rows: readonly Row[] }) {
  return (
    <Group gap="md" wrap="wrap" justify="space-between">
      {rows.map((row) => (
        <Stack key={row.id} gap={0} align="center">
          <PersonAvatar name={row.name} color={row.color} size="sm" />
          <Text size="sm">{countOf(row.chores)}</Text>
        </Stack>
      ))}
    </Group>
  );
}

/**
The heights, in rem, a 2x2 tile needs for each part after the grid: the open jobs, a fourth of them, then the two closing lines. Embedded in another screen it has all the room it needs.
*/
const needs = { open: 23.2, closing: 27, fourth: 29.3 } as const;

function roomFor(height: number | undefined) {
  if (height === undefined) return { open: true, closing: true, fourth: true };
  const rem =
    height / Number(getComputedStyle(document.documentElement).fontSize.replace('px', ''));
  return {
    open: rem === 0 || rem >= needs.open,
    closing: rem === 0 || rem >= needs.closing,
    fourth: rem === 0 || rem >= needs.fourth,
  };
}

function WeekView({ board, size }: { board: ChoresBoard; size: TileSize }) {
  const { people } = useFamily();
  const isEmbedded = use(TileFrameContext)?.isEmbedded === true;
  const { ref, height } = useElementSize();
  const room = roomFor(isEmbedded ? undefined : height);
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
  const done = `${family.doneSoFar} of ${family.dueSoFar}`;
  return (
    <Tile label="Jobs this week" isGrowing {...(size === '1x1' ? {} : { hint: span })}>
      {size === '1x1' ? (
        <Stack gap="sm">
          <Title order={1}>{done}</Title>
          <Text kind="strong">done so far</Text>
          <Progress
            size="sm"
            value={family.dueSoFar === 0 ? 0 : (family.doneSoFar / family.dueSoFar) * 100}
            aria-label={`${done} jobs done`}
          />
          <Faces rows={rows} />
          <Text kind="strong">{`${family.starsThisWeek} ★ to the bank`}</Text>
          {left ? (
            <Text size="sm">{`Most left: ${left.name}, ${left.chores.leftThisWeek}`}</Text>
          ) : null}
        </Stack>
      ) : null}
      {size === '2x1' ? <Rows rows={rows} /> : null}
      {size === '2x2' ? (
        <Box ref={ref} flex={1} mih={0} style={{ overflow: 'hidden' }}>
          <Stack gap="md">
            <Group justify="space-between" align="baseline" wrap="wrap">
              <Group align="baseline" gap="sm" wrap="nowrap">
                <Title order={1}>{done}</Title>
                <Text kind="strong">done so far</Text>
              </Group>
              <Badge tone="family" size="lg">{`${family.starsThisWeek} ★ to the bank`}</Badge>
            </Group>
            <Grid board={board} rows={rows} />
            {open.length > 0 && room.open ? (
              <Stack gap="xs">
                <Text size="sm" kind="strong">
                  Still open this week
                </Text>
                {open.slice(0, room.fourth ? 4 : 3).map(({ row, job }) => (
                  <Group key={`${row.id}-${job.id}`} wrap="nowrap" gap="sm">
                    <PersonAvatar name={row.name} color={row.color} size="sm" />
                    <Text flex={1} miw={0}>
                      {job.title}
                    </Text>
                    <Text size="sm">{job.cadence === 'monthly' ? 'This month' : 'This week'}</Text>
                    <Badge tone="family">{`${job.stars} ★`}</Badge>
                  </Group>
                ))}
              </Stack>
            ) : null}
            {room.closing ? (
              <Stack gap="xs">
                {left ? (
                  <Text>{`Most left: ${left.name}, ${left.chores.leftThisWeek} of ${left.chores.dueSoFar}`}</Text>
                ) : null}
                <Text>{`Last week the family added ${family.starsLastWeek} ★`}</Text>
              </Stack>
            ) : null}
          </Stack>
        </Box>
      ) : null}
    </Tile>
  );
}

/**
How the week's jobs went: how many are done, the stars that earned, and each person's share. Bigger tiles add the week's days and what is still open.
*/
export function WeekTile({ size }: Pick<WidgetProperties<unknown>, 'size'>) {
  const query = useChoresBoard();
  return (
    <QueryState query={query}>
      {(board) =>
        board.family.dueSoFar === 0 && board.people.length === 0 ? (
          <Tile label="Jobs this week">
            <Text>No jobs this week</Text>
          </Tile>
        ) : (
          <WeekView board={board} size={size} />
        )
      }
    </QueryState>
  );
}
