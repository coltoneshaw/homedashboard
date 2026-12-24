import { Box, SimpleGrid, Stack } from '@mantine/core';
import { pick, Text, Title } from '@/shared/ds';
import classes from './YearGrid.module.css';
import { markWords, placeMarks } from './yearMarks';
import type { YearMark, YearMarkKind } from './yearMarks';

/**
The numbers under a goal's year.
*/
export interface YearCounts {
  streak: number;
  best: number;
  done: number;
  missed: number;
  skippedOrAway: number;
}

const legend: readonly { mark: YearMarkKind; isStreak?: boolean; title: string; says: string }[] = [
  { mark: 'done', title: 'Done', says: 'You did it. A faded cell is an earlier streak.' },
  { mark: 'missed', title: 'Missed', says: 'An empty cell with a coral edge.' },
  {
    mark: 'done',
    isStreak: true,
    title: 'Streak',
    says: 'Every bright cell is one more in a row, up to today.',
  },
  { mark: 'streak_ended', title: 'Streak ended', says: 'The day a streak stopped.' },
  { mark: 'skipped', title: 'Skipped', says: 'Left out on purpose. Not a miss.' },
  { mark: 'away', title: 'Time away', says: 'Holiday or trip. Not a miss.' },
];

function Cell({ mark, isStreak }: { mark: YearMarkKind; isStreak: boolean }) {
  return <Box className={pick(classes, 'cell')} data-mark={mark} data-streak={isStreak} />;
}

/**
A goal's year, one cell a day: weeks run across and Monday to Sunday run down. Each
cell says what it was, in words for a screen reader; months are named above.
*/
export function YearGrid({ marks }: { marks: readonly YearMark[] }) {
  const { cells, months, rows, weeks } = placeMarks(marks);
  return (
    <Box
      className={pick(classes, 'grid')}
      role="img"
      aria-label={`${String(marks.length)} days, ${String(weeks)} weeks`}
      __vars={{ '--weeks': String(weeks), '--rows': String(rows) }}
    >
      {months.map((month) => (
        <span
          key={`${month.name}${String(month.column)}`}
          className={pick(classes, 'month')}
          style={{ gridColumn: month.column }}
        >
          {month.name.slice(0, 3)}
        </span>
      ))}
      {cells.map(({ mark, column, row }) => (
        <Box
          key={mark.from}
          className={pick(classes, 'cell')}
          style={{ gridColumn: column, gridRow: row + 1 }}
          data-mark={mark.mark}
          data-streak={mark.inStreak}
          data-today={mark.isToday}
          title={`${mark.from}: ${markWords[mark.mark]}`}
        />
      ))}
    </Box>
  );
}

/**
What each look in the grid means.
*/
export function YearLegend() {
  return (
    <Stack gap="sm">
      <Title order={3}>How to read it</Title>
      <Box className={pick(classes, 'legend')}>
        {legend.map((item) => (
          <Box key={item.title} className={pick(classes, 'key')}>
            <Cell mark={item.mark} isStreak={item.isStreak ?? false} />
            <Stack gap={0}>
              <Text kind="strong">{item.title}</Text>
              <Text tone="quiet" size="sm">
                {item.says}
              </Text>
            </Stack>
          </Box>
        ))}
      </Box>
    </Stack>
  );
}

/**
The five numbers over the grid.
*/
export function YearNumbers({ counts }: { counts: YearCounts }) {
  const items = [
    { value: counts.streak, label: 'in a row now' },
    { value: counts.best, label: 'best streak' },
    { value: counts.done, label: 'days done' },
    { value: counts.missed, label: 'days missed' },
    { value: counts.skippedOrAway, label: 'days skipped or away' },
  ];
  return (
    <SimpleGrid cols={{ base: 2, sm: 5 }} spacing="md">
      {items.map((item) => (
        <Stack key={item.label} gap={0}>
          <Title order={2}>{String(item.value)}</Title>
          <Text tone="quiet">{item.label}</Text>
        </Stack>
      ))}
    </SimpleGrid>
  );
}
