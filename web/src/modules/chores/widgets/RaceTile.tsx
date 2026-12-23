import { Box, Group, Progress, Stack } from '@mantine/core';
import { useLayoutEffect, useRef, useState } from 'react';
import { weekdayName } from '@/lib/dates';
import type { ChoresBoard } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { Dialog, MoreLine, PersonAvatar, personColours, Text, Tile, Title } from '@/shared/ds';
import { MoreForParentsLine, OffBoard, useFamily } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from '../api/useChoresBoard';
import { ordinal } from '../parts/ordinal';
import type { RaceRow } from './raceRows';
import { raceRows } from './raceRows';
import { useTileSize } from './useMine';

function changeOnLast(row: RaceRow): string | undefined {
  if (row.last === undefined) return undefined;
  const change = row.stars - row.last;
  if (change === 0) return 'Same as last week';
  return `${change > 0 ? '+' : '-'}${Math.abs(change)} on last week`;
}

function width(row: RaceRow, rows: readonly RaceRow[]): number {
  const top = Math.max(...rows.map((one) => one.stars));
  return top === 0 ? 0 : (row.stars / top) * 100;
}

function Place({ row, isCompact }: { row: RaceRow; isCompact: boolean }) {
  const label = row.place ? ordinal(row.place) : undefined;
  return isCompact ? (
    <Text kind="strong" w="1.5em" ta="center" aria-label={label}>
      {row.place ?? ''}
    </Text>
  ) : (
    <Title order={3} w="1.5em" ta="center" aria-label={label}>
      {row.place ?? ''}
    </Title>
  );
}

/**
Who leads and by how much, in words: "Fi leads by 1", "Alex and Jo tie", or nothing yet.
*/
function leadWords(rows: readonly RaceRow[]): string {
  const leaders = rows.filter((row) => row.place === 1);
  if (leaders.length === 0) return 'No stars yet';
  if (leaders.length > 1) {
    return `${leaders.map((row) => row.name).join(' and ')} tie`;
  }
  const [leader] = leaders;
  if (!leader) return 'No stars yet';
  // The next place is the server's: the lowest place after first among those sent.
  const next = rows
    .filter((row) => row.place !== undefined && row.place > 1)
    .toSorted((a, b) => (a.place ?? 0) - (b.place ?? 0))[0];
  return next ? `${leader.name} leads by ${leader.stars - next.stars}` : `${leader.name} leads`;
}

function Smallest({ rows }: { rows: readonly RaceRow[] }) {
  const lead = rows.find((row) => row.place === 1);
  const rest = rows.filter((row) => row !== lead);
  const change = lead ? changeOnLast(lead) : undefined;
  return (
    <Stack gap="sm" flex={1}>
      <Group wrap="nowrap" gap="sm">
        {lead ? <PersonAvatar name={lead.name} color={lead.color} size="md" /> : null}
        <Stack gap={0} miw={0}>
          <Title order={3}>{leadWords(rows)}</Title>
          {change ? <Text size="sm">{change}</Text> : null}
        </Stack>
      </Group>
      {lead ? (
        <Group gap="sm" align="baseline" wrap="nowrap">
          <Title order={1}>{lead.stars}</Title>
          <Title order={3}>★</Title>
        </Group>
      ) : null}
      <Stack gap="xs" mt="auto">
        {rest.map((row) => (
          <Group key={row.id} wrap="nowrap" gap="sm">
            <Text w="1.2em">{row.place ?? ''}</Text>
            <PersonAvatar name={row.name} color={row.color} size="sm" />
            <Text flex={1} miw={0} truncate>
              {row.name}
            </Text>
            <Text kind="strong">{`${row.stars} ★`}</Text>
          </Group>
        ))}
      </Stack>
    </Stack>
  );
}

/**
How the race fits its box: first its roomy rows, then compact ones (smaller
faces, less space between), and only when even those do not fit, the first
places and "+N more" for the rest. Measured again when the box changes size.
*/
function useRaceFit(count: number) {
  const box = useRef<HTMLDivElement>(null);
  const [fit, setFit] = useState({ count, isCompact: false, shown: count });
  const step = fit.count === count ? fit : { count, isCompact: false, shown: count };
  useLayoutEffect(() => {
    const element = box.current;
    if (!element) return undefined;
    let width = element.clientWidth;
    let height = element.clientHeight;
    const observer = new ResizeObserver(() => {
      if (element.clientWidth === width && element.clientHeight === height) return;
      width = element.clientWidth;
      height = element.clientHeight;
      setFit({ count, isCompact: false, shown: count });
    });
    observer.observe(element);
    return () => {
      observer.disconnect();
    };
  }, [count]);
  useLayoutEffect(() => {
    const element = box.current;
    if (!element || element.clientHeight === 0) return;
    const now = fit.count === count ? fit : { count, isCompact: false, shown: count };
    const parts = [...element.children].filter(
      (child): child is HTMLElement => child instanceof HTMLElement,
    );
    const gap = Number(getComputedStyle(element).rowGap.replace(/px$/, '')) || 0;
    const need = parts.reduce((sum, part) => sum + part.offsetHeight, 0) + gap * (parts.length - 1);
    const isOver = need > element.clientHeight + 1;
    // Compact first; then one place fewer at a time, never none.
    const canStep = !now.isCompact || now.shown > 1;
    if (isOver && canStep) {
      setFit({ count, isCompact: true, shown: now.isCompact ? now.shown - 1 : count });
    }
  }, [fit, count]);
  return { box, ...step };
}

function RaceRows({
  rows,
  all,
  isWider,
  isCompact,
}: {
  rows: readonly RaceRow[];
  all: readonly RaceRow[];
  isWider: boolean;
  isCompact: boolean;
}) {
  return rows.map((row) => {
    const change = changeOnLast(row);
    return (
      <Group key={row.id} wrap="nowrap" gap={isCompact ? 'sm' : 'md'}>
        <Place row={row} isCompact={isCompact} />
        <PersonAvatar name={row.name} color={row.color} size={isCompact ? 'sm' : 'md'} />
        <Text kind="strong" w="4.5em" miw={0} truncate {...(isCompact && { size: 'sm' })}>
          {row.name}
        </Text>
        <Progress
          flex={1}
          size="sm"
          value={width(row, all)}
          color={row.color}
          aria-label={`${row.name}: ${row.stars} stars`}
        />
        {isWider && change ? <Text size="sm">{change}</Text> : null}
        {isWider && row.left > 0 ? (
          <Text size="sm">{`${row.left} left, up to ${row.leftStars} ★`}</Text>
        ) : null}
        <Text kind="strong" miw="3em" ta="right">{`${row.stars} ★`}</Text>
      </Group>
    );
  });
}

function Wide({ rows, isWider }: { rows: readonly RaceRow[]; isWider: boolean }) {
  const { box, isCompact, shown } = useRaceFit(rows.length);
  const [isOpen, setIsOpen] = useState(false);
  // The server's order is the race's: the first places stay, the rest fold.
  const first = rows.slice(0, shown);
  return (
    <>
      <Stack
        ref={box}
        gap={isCompact ? 'xs' : 'sm'}
        flex={1}
        mih={0}
        justify="space-around"
        style={{ overflow: 'hidden' }}
      >
        <RaceRows rows={first} all={rows} isWider={isWider} isCompact={isCompact} />
        {shown < rows.length ? (
          <MoreLine
            count={rows.length - shown}
            onOpen={() => {
              setIsOpen(true);
            }}
          />
        ) : null}
      </Stack>
      <OffBoard>
        <Dialog
          opened={isOpen}
          onClose={() => {
            setIsOpen(false);
          }}
          title="Star race"
          size="lg"
          centered
        >
          <Stack gap="sm">
            <RaceRows rows={rows} all={rows} isWider={isWider} isCompact={false} />
          </Stack>
        </Dialog>
      </OffBoard>
    </>
  );
}

function Closing({ board }: { board: ChoresBoard }) {
  const { people } = useFamily();
  const winner = board.family.lastWeekWinner;
  const who = people.find((one) => one.id === winner?.personId);
  return (
    <Text size="sm">
      {winner && who ? `Last week ${who.name} won with ${winner.stars} ★. ` : ''}
      Spending stars does not lower a place.
    </Text>
  );
}

function View({ board, size }: { board: ChoresBoard; size: TileSize }) {
  const { people } = useFamily();
  const rows = raceRows(board, people);
  return (
    <Tile
      label="Star race"
      hint={size === '1x1' ? 'This week' : `Resets ${weekdayName(board.weekStart)}`}
    >
      {rows.length === 0 ? <Text tone="quiet">No stars yet</Text> : null}
      {size === '1x1' && rows.length > 0 ? <Smallest rows={rows} /> : null}
      {size !== '1x1' && rows.length > 0 ? <Wide rows={rows} isWider={size === '4x1'} /> : null}
      {size === '4x1' && rows.length > 0 ? <Closing board={board} /> : null}
      <Box>
        <MoreForParentsLine isMore={board.isMoreForParents} />
      </Box>
    </Tile>
  );
}

/**
Who is ahead in the week's star race, as the server sends it: only the people it sent stars for are drawn, and a line says when there is more for the parents.
*/
export function RaceTile() {
  const query = useChoresBoard();
  const size = useTileSize();
  return (
    <QueryState query={query} errorTitle="Could not load the race">
      {(board) => <View board={board} size={size} />}
    </QueryState>
  );
}

/**
The tile with made-up people, for the gallery: nothing is asked of the server.
*/
export function RacePreview() {
  const size = useTileSize();
  const [a, b, c] = personColours;
  const rows: RaceRow[] = [
    { id: 2, name: 'Jo', color: b.value, stars: 9, place: 1, last: 7, left: 1, leftStars: 2 },
    { id: 1, name: 'Alex', color: a.value, stars: 7, place: 2, last: 8, left: 2, leftStars: 3 },
    { id: 3, name: 'Fi', color: c.value, stars: 5, place: 3, last: 5, left: 3, leftStars: 4 },
  ];
  return (
    <Tile label="Star race" hint={size === '1x1' ? 'This week' : 'Resets Monday'}>
      {size === '1x1' ? <Smallest rows={rows} /> : <Wide rows={rows} isWider={size === '4x1'} />}
    </Tile>
  );
}
