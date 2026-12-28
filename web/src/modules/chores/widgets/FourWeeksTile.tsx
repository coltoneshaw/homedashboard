import { Box, Group } from '@mantine/core';
import { Fragment } from 'react';
import { shortDay } from '@/lib/dates';
import type { ChoresBoard } from '@/lib/wire';
import { PersonAvatar, Text, Tile } from '@/shared/ds';
import { useFamily, useIsPhone } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from '../api/useChoresBoard';
import { ordinal } from '../parts/ordinal';

/**
Each person's stars and place in the weeks before this one, one row a person; nothing when there are none.
*/
export function FourWeeksGrid({ board }: { board: ChoresBoard }) {
  const { people } = useFamily();
  const isPhone = useIsPhone();
  const rows = [];
  for (const chores of board.people) {
    const person = people.find((one) => one.id === chores.personId);
    const weeks = chores.weeks ?? [];
    if (person && weeks.length > 0) rows.push({ person, weeks });
  }
  const starts = rows[0]?.weeks.map((week) => week.weekStart) ?? [];
  if (rows.length === 0) return null;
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
  const hasWeeks = board.people.some((one) => (one.weeks ?? []).length > 0);
  return (
    <Tile label="Last four weeks">
      {hasWeeks ? <FourWeeksGrid board={board} /> : <Text tone="quiet">No weeks yet</Text>}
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
