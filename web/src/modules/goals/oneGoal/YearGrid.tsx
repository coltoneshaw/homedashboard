import { SimpleGrid, Stack } from '@mantine/core';
import { DaySquares, Text, Title } from '@/shared/ds';
import { markWords } from './yearMarks';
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

const legend: readonly { mark: YearMarkKind; isStreak?: boolean; title: string }[] = [
  { mark: 'done', title: 'Done' },
  { mark: 'done', isStreak: true, title: 'In a row' },
  { mark: 'missed', title: 'Missed' },
  { mark: 'streak_ended', title: 'Streak ended' },
  { mark: 'skipped', title: 'Skipped' },
  { mark: 'away', title: 'Time away' },
];

/**
A goal's year, one cell for each window it had, with what each look means under it. The
label says how the year went, and each cell says what it was.
*/
export function YearGrid({ marks, counts }: { marks: readonly YearMark[]; counts: YearCounts }) {
  return (
    <DaySquares
      span="year"
      marks={marks}
      label={`${String(counts.done)} done, ${String(counts.missed)} missed, ${String(counts.skippedOrAway)} skipped or away`}
      words={markWords}
      legend={legend}
    />
  );
}

/**
The five numbers over the grid.
*/
export function YearNumbers({ counts }: { counts: YearCounts }) {
  const items = [
    { value: counts.streak, label: 'in a row now' },
    { value: counts.best, label: 'best streak' },
    { value: counts.done, label: 'done' },
    { value: counts.missed, label: 'missed' },
    { value: counts.skippedOrAway, label: 'skipped or away' },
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
