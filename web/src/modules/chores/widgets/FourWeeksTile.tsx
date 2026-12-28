import { Box, Group } from '@mantine/core';
import { Fragment } from 'react';
import { shortDay } from '@/lib/dates';
import type { ChoresBoard } from '@/lib/wire';
import { PersonAvatar, personColours, Text, Tile } from '@/shared/ds';
import { useFamily, useIsPhone } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from '../api/useChoresBoard';
import { ordinal } from '../parts/ordinal';

type Week = NonNullable<ChoresBoard['people'][number]['weeks']>[number];

interface Row {
  person: { id: number; name: string; color: string };
  weeks: Week[];
}

/**
Each person's stars and place in the weeks before this one, one row a person; nothing when there are none.
*/
function FourWeeksGrid({ rows }: { rows: Row[] }) {
  const isPhone = useIsPhone();
  const starts = rows[0]?.weeks.map((week) => week.weekStart) ?? [];
  return (
    <Box
      style={{
        display: 'grid',
        gridTemplateColumns: `${isPhone ? 'auto' : 'minmax(0, 1.4fr)'} repeat(${String(starts.length)}, minmax(0, 1fr))`,
        alignItems: 'center',
        rowGap: 'var(--mantine-spacing-xs)',
        columnGap: 'var(--mantine-spacing-sm)',
      }}
    >
      <span />
      {starts.map((start) => (
        <Text key={start} size="sm" tone="quiet" ta="right">
          {shortDay(start)}
        </Text>
      ))}
      {rows.map(({ person, weeks }) => (
        <Fragment key={person.id}>
          <Group gap="sm" wrap="nowrap">
            <PersonAvatar name={person.name} color={person.color} size="sm" />
            {!isPhone && <Text>{person.name}</Text>}
          </Group>
          {weeks.map((week) => (
            <Text key={week.weekStart} kind="strong" ta="right">
              {week.place !== undefined && week.place > 0
                ? `${week.stars} ★ ${ordinal(week.place)}`
                : `${week.stars} ★`}
            </Text>
          ))}
        </Fragment>
      ))}
    </Box>
  );
}

function View({ board }: { board: ChoresBoard }) {
  const { people } = useFamily();
  const rows: Row[] = [];
  for (const chores of board.people) {
    const person = people.find((one) => one.id === chores.personId);
    const weeks = chores.weeks ?? [];
    if (person && weeks.length > 0) rows.push({ person, weeks });
  }
  return (
    <Tile label="Last four weeks">
      {rows.length > 0 ? <FourWeeksGrid rows={rows} /> : <Text tone="quiet">No weeks yet</Text>}
    </Tile>
  );
}

const previewStarts = ['2026-11-02', '2026-11-09', '2026-11-16', '2026-11-23'];

function previewWeeks(stars: number[]): Week[] {
  return previewStarts.map((weekStart, at) => ({ weekStart, stars: stars[at] ?? 0 }));
}

/**
The gallery's look: made-up people and weeks, never the family's own.
*/
export function FourWeeksPreview() {
  const [a, b, c] = personColours;
  const rows: Row[] = [
    { person: { id: 1, name: 'Alex', color: a.value }, weeks: previewWeeks([8, 9, 7, 8]) },
    { person: { id: 2, name: 'Jo', color: b.value }, weeks: previewWeeks([6, 8, 9, 7]) },
    { person: { id: 3, name: 'Fi', color: c.value }, weeks: previewWeeks([9, 5, 8, 9]) },
  ];
  return (
    <Tile label="Last four weeks">
      <FourWeeksGrid rows={rows} />
    </Tile>
  );
}

/**
Each person's stars and place in the four weeks before this one, one row a person.
*/
export function FourWeeksTile() {
  const query = useChoresBoard();
  return <QueryState query={query}>{(board) => <View board={board} />}</QueryState>;
}
