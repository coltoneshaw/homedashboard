import { Box, SimpleGrid, Stack } from '@mantine/core';
import { shortDay } from '@/lib/dates';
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

const legend: readonly { mark: YearMarkKind; isStreak?: boolean; title: string }[] = [
  { mark: 'done', title: 'Done' },
  { mark: 'done', isStreak: true, title: 'In a row' },
  { mark: 'missed', title: 'Missed' },
  { mark: 'streak_ended', title: 'Streak ended' },
  { mark: 'skipped', title: 'Skipped' },
  { mark: 'away', title: 'Time away' },
];

function Cell({ mark, isStreak }: { mark: YearMarkKind; isStreak: boolean }) {
  return <Box className={pick(classes, 'cell')} data-mark={mark} data-streak={isStreak} />;
}

/**
Scrolls a grid that is wider than its box to the newest weeks, which are at its end.
*/
function showNewest(box: HTMLElement | null) {
  if (box) box.scrollLeft = box.scrollWidth;
}

/**
A goal's year, one cell for each window it had: weeks run across and the days of a week run
down, from the first the server sent. The label says how the year went, and each cell says
what it was; months are named above.
*/
export function YearGrid({ marks, counts }: { marks: readonly YearMark[]; counts: YearCounts }) {
  const { cells, months, rows, weeks } = placeMarks(marks);
  return (
    <Box className={pick(classes, 'scroll')} ref={showNewest}>
      <Box
        className={pick(classes, 'grid')}
        role="img"
        aria-label={`${String(counts.done)} done, ${String(counts.missed)} missed, ${String(counts.skippedOrAway)} skipped or away`}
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
            title={`${shortDay(mark.from)}: ${markWords[mark.mark]}`}
          />
        ))}
      </Box>
    </Box>
  );
}

/**
What each look in the grid means.
*/
export function YearLegend() {
  return (
    <Box className={pick(classes, 'legend')}>
      {legend.map((item) => (
        <Box key={item.title} className={pick(classes, 'key')}>
          <Cell mark={item.mark} isStreak={item.isStreak ?? false} />
          <Text tone="quiet" size="sm">
            {item.title}
          </Text>
        </Box>
      ))}
    </Box>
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
