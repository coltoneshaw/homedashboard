import { Box, Group, VisuallyHidden } from '@mantine/core';
import { IconChevronLeft, IconChevronRight } from '@tabler/icons-react';
import { monthYear } from '@/lib/dates';
import { IconButton } from '../base/IconButton';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import classes from './MiniMonth.module.css';
import { weeksOfMonth } from './monthWeeks';

interface MiniMonthProperties {
  /**
  Any day in the month shown, as YYYY-MM-DD.
  */
  month: string;
  /**
  Today in the household, ringed.
  */
  today: string;
  /**
  The days shaded as the week being looked at, first and last.
  */
  week: { from: string; to: string };
  /**
  Days with a date that matters: a dot under each.
  */
  marked: readonly string[];
  /**
  Steps the month shown back (-1) or on (1).
  */
  onStep: (by: -1 | 1) => void;
}

const letters = [
  { day: 'Monday', letter: 'M' },
  { day: 'Tuesday', letter: 'T' },
  { day: 'Wednesday', letter: 'W' },
  { day: 'Thursday', letter: 'T' },
  { day: 'Friday', letter: 'F' },
  { day: 'Saturday', letter: 'S' },
  { day: 'Sunday', letter: 'S' },
] as const;

/**
A small month: its name with back and next arrows, the week being looked at
shaded, today ringed, and a dot under each day with a date that matters.
*/
export function MiniMonth({ month, today, week, marked, onStep }: MiniMonthProperties) {
  return (
    <Box className={pick(classes, 'root')}>
      <Group justify="space-between" wrap="nowrap">
        <Title order={4}>{monthYear(month)}</Title>
        <Group gap={0} wrap="nowrap">
          <IconButton
            kind="ghost"
            label="Last month"
            icon={IconChevronLeft}
            onClick={() => {
              onStep(-1);
            }}
          />
          <IconButton
            kind="ghost"
            label="Next month"
            icon={IconChevronRight}
            onClick={() => {
              onStep(1);
            }}
          />
        </Group>
      </Group>
      <div className={pick(classes, 'grid')}>
        {letters.map(({ day, letter }) => (
          <Text key={day} size="xs" kind="strong" tone="quiet" ta="center">
            <span aria-hidden>{letter}</span>
            <VisuallyHidden>{day}</VisuallyHidden>
          </Text>
        ))}
        {weeksOfMonth(month, today)
          .flat()
          .map((day) => (
            <div
              key={day.date}
              className={pick(classes, 'day')}
              data-week={(week.from <= day.date && day.date <= week.to) || undefined}
              data-today={day.isToday || undefined}
              data-marked={marked.includes(day.date) || undefined}
            >
              <Text
                size="sm"
                kind={day.isOutside === true ? 'body' : 'strong'}
                tone={day.isOutside === true ? 'quiet' : 'plain'}
                className={pick(classes, 'number')}
                {...(day.isToday && { 'aria-current': 'date' as const })}
              >
                {day.day}
              </Text>
            </div>
          ))}
      </div>
    </Box>
  );
}
