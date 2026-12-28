import { Box, Group, Stack } from '@mantine/core';
import { weekdayName } from '@/lib/dates';
import type { ChoresBoard } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { FitList, PaceBar, PersonAvatar, personColours, Text, Tile, Title } from '@/shared/ds';
import { MoreForParentsLine, useFamily, useSession } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from '../api/useChoresBoard';
import { ordinal } from '../parts/ordinal';
import type { RaceRow } from './raceRows';
import { raceRows } from './raceRows';
import { changeWords } from './change';
import { useTileSize } from './useMine';

function changeOnLast(row: RaceRow): string | undefined {
  return row.change === undefined ? undefined : changeWords(row.change);
}

function behindWords(row: RaceRow): string | undefined {
  return row.behind ? `${row.behind.stars} behind ${row.behind.name}` : undefined;
}

/**
What a row draws that its key does not say, so the fit is worked out again when it changes.
*/
function signatureOf(rows: readonly RaceRow[]): string {
  return rows
    .map(
      (row) =>
        `${row.id}:${row.stars}:${row.place ?? ''}:${row.change ?? ''}:${row.behind?.stars ?? ''}`,
    )
    .join(',');
}

function width(row: RaceRow, rows: readonly RaceRow[]): number {
  const top = Math.max(...rows.map((one) => one.stars));
  return top === 0 ? 0 : (row.stars / top) * 100;
}

/**
Whether the server sent any place at all: a kid's reader gets stars and no place, and the race is then a list of stars, never a ranking.
*/
function hasPlaces(rows: readonly RaceRow[]): boolean {
  return rows.some((row) => row.place !== undefined);
}

/**
Whether the lead is worth a line: someone has a place, or nobody has a star yet (which the line says).
*/
function isLeadShown(rows: readonly RaceRow[]): boolean {
  return hasPlaces(rows) || rows.every((row) => row.stars === 0);
}

function Place({ row }: { row: RaceRow }) {
  return (
    <Title
      order={3}
      isHeading={false}
      w="1.5em"
      ta="center"
      role="img"
      aria-label={row.place ? ordinal(row.place) : undefined}
    >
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
  // How far the leader is ahead is the server's: second place's behindNext says how many stars up the leader is.
  const gap = rows.find((row) => row.behind?.name === leader.name)?.behind?.stars;
  return gap === undefined ? `${leader.name} leads` : `${leader.name} leads by ${gap}`;
}

function Smallest({ rows }: { rows: readonly RaceRow[] }) {
  const isRanked = isLeadShown(rows);
  const lead = hasPlaces(rows) ? rows.find((row) => row.place === 1) : undefined;
  const rest = rows.filter((row) => row !== lead);
  const change = lead ? changeOnLast(lead) : undefined;
  return (
    <Stack gap="sm" flex={1}>
      {isRanked ? (
        <Group wrap="nowrap" gap="sm">
          {lead ? <PersonAvatar name={lead.name} color={lead.color} size="md" /> : null}
          <Stack gap={0} miw={0}>
            <Title order={3} isHeading={false}>
              {leadWords(rows)}
            </Title>
            {change ? <Text size="sm">{change}</Text> : null}
          </Stack>
        </Group>
      ) : null}
      {lead ? (
        <Group gap="sm" align="baseline" wrap="nowrap">
          <Title order={1} isHeading={false}>
            {lead.stars}
          </Title>
          <Title order={3} isHeading={false}>
            ★
          </Title>
        </Group>
      ) : null}
      <FitList
        label="The rest of the race"
        noun="people"
        items={rest}
        keyOf={(row) => String(row.id)}
        signature={signatureOf(rest)}
        isTight
      >
        {(row) => (
          <Group wrap="nowrap" gap="sm">
            {hasPlaces(rows) ? <Text w="1.2em">{row.place ?? ''}</Text> : null}
            <PersonAvatar name={row.name} color={row.color} size="sm" />
            <Text flex={1} miw={0} truncate>
              {row.name}
            </Text>
            <Text kind="strong">{`${row.stars} ★`}</Text>
          </Group>
        )}
      </FitList>
    </Stack>
  );
}

/**
The race at 2x1: every person on one line each, small enough that all of them fit. A family tile never hides a person.
*/
function Compact({ rows }: { rows: readonly RaceRow[] }) {
  const isRanked = hasPlaces(rows);
  return (
    <Stack gap="xs" aria-label="Places">
      {rows.map((row) => (
        <Group key={row.id} wrap="nowrap" gap="sm">
          {isRanked ? (
            <Text kind="strong" w="1.5em" ta="center">
              {row.place ?? ''}
            </Text>
          ) : null}
          <PersonAvatar name={row.name} color={row.color} size="sm" />
          <Text w="4.5em" miw={0} truncate>
            {row.name}
          </Text>
          <Box flex={1} miw={0}>
            <PaceBar
              weight="band"
              value={width(row, rows)}
              color={row.color}
              label={`${row.name}: ${row.stars} stars`}
            />
          </Box>
          <Text kind="strong" w="3.5em" ta="right">{`${row.stars} ★`}</Text>
        </Group>
      ))}
    </Stack>
  );
}

function Wide({ rows, isWider }: { rows: readonly RaceRow[]; isWider: boolean }) {
  const isRanked = hasPlaces(rows);
  return (
    <FitList
      label="Places"
      noun="people"
      items={rows}
      keyOf={(row) => String(row.id)}
      signature={`${signatureOf(rows)}#${String(isWider)}`}
      levels={2}
      isTight
    >
      {(row, level) => {
        const change = changeOnLast(row);
        return (
          <Group wrap="nowrap" gap="md">
            {isRanked ? <Place row={row} /> : null}
            <PersonAvatar name={row.name} color={row.color} size={level === 1 ? 'sm' : 'md'} />
            <Text kind="strong" w="4.5em" miw={0} truncate>
              {row.name}
            </Text>
            <Box flex={1} miw={0}>
              <PaceBar
                weight="band"
                value={width(row, rows)}
                color={row.color}
                label={`${row.name}: ${row.stars} stars`}
              />
            </Box>
            {/* The words after the bar keep fixed widths, so every bar ends on one column. */}
            {isWider ? (
              <>
                <Text size="sm" w="9em" truncate>
                  {change ?? ''}
                </Text>
                <Text size="sm" w="9em" truncate>
                  {behindWords(row) ?? ''}
                </Text>
                <Text size="sm" w="10em" truncate>
                  {row.left > 0 ? `${row.left} left, up to ${row.leftStars} ★` : ''}
                </Text>
              </>
            ) : null}
            <Text kind="strong" w="3.5em" ta="right">{`${row.stars} ★`}</Text>
          </Group>
        );
      }}
    </FitList>
  );
}

function Closing({ board, isRanked }: { board: ChoresBoard; isRanked: boolean }) {
  const { people } = useFamily();
  const winner = board.family.lastWeekWinner;
  const who = people.find((one) => one.id === winner?.personId);
  return (
    <Text size="sm">
      {winner && who ? `Last week ${who.name} won with ${winner.stars} ★. ` : ''}
      {isRanked ? 'Spending stars does not lower a place.' : ''}
    </Text>
  );
}

function View({ board, size }: { board: ChoresBoard; size: TileSize }) {
  const { people } = useFamily();
  const rows = raceRows(board, people, useSession().data?.personId);
  return (
    <Tile
      label="Star race"
      hint={size === '1x1' ? 'This week' : `Resets ${weekdayName(board.weekStart)}`}
    >
      {rows.length === 0 ? <Text tone="quiet">No stars yet</Text> : null}
      {size === '1x1' && rows.length > 0 ? <Smallest rows={rows} /> : null}
      {size === '2x1' && rows.length > 0 ? <Compact rows={rows} /> : null}
      {size === '4x1' && rows.length > 0 ? <Wide rows={rows} isWider /> : null}
      {size === '4x1' && rows.length > 0 ? (
        <Closing board={board} isRanked={hasPlaces(rows)} />
      ) : null}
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
    { id: 2, name: 'Jo', color: b.value, stars: 9, place: 1, change: 2, left: 1, leftStars: 2 },
    { id: 1, name: 'Alex', color: a.value, stars: 7, place: 2, change: -1, left: 2, leftStars: 3 },
    { id: 3, name: 'Fi', color: c.value, stars: 5, place: 3, change: 0, left: 3, leftStars: 4 },
  ];
  return (
    <Tile label="Star race" hint={size === '1x1' ? 'This week' : 'Resets Monday'}>
      {size === '1x1' ? <Smallest rows={rows} /> : <Wide rows={rows} isWider={size === '4x1'} />}
    </Tile>
  );
}
