import { Box, Group } from '@mantine/core';
import { addDays, daysBetween, weekdayOf, WEEKDAYS } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './SpendCalendar.module.css';

interface SpendCalendarProperties {
  /**
  Any day in the month to draw: "2026-12-14".
  */
  month: Day;
  /**
  How many days of the month have passed, today included. Later days are
  drawn as dashed outlines.
  */
  passedDays: number;
  /**
  One level per day, from 0 (lightest) to 4 (darkest); index 0 is the 1st.
  Values outside the scale are held to it.
  */
  levels: readonly number[];
  /**
  The day of the month to ring, if it is in this month.
  */
  today?: number;
  /**
  What the picture says, for a screen reader: set by the caller.
  */
  label: string;
  /**
  Words at the ends of the legend. Default "Less" and "More".
  */
  legend?: { less: string; more: string };
}

const SCALE_TOP = 4;
const LETTERS = WEEKDAYS.long.map((day) => day.slice(0, 1));

/**
A month as a grid of squares, Monday first: past days shaded light to dark by
level, future days dashed, today ringed. A Less/More legend sits beside it, and
under it on a phone.
*/
export function SpendCalendar({
  month,
  passedDays,
  levels,
  today,
  label,
  legend = { less: 'Less', more: 'More' },
}: SpendCalendarProperties) {
  const first = `${month.slice(0, 7)}-01`;
  const dayCount = daysBetween(first, `${addDays(first, 31).slice(0, 7)}-01`);
  const offset = weekdayOf(first) - 1;
  const cells = Array.from(
    { length: Math.ceil((offset + dayCount) / 7) * 7 },
    (_, index) => index - offset + 1,
  );
  return (
    <Box className={pick(classes, 'root')}>
      <Box className={pick(classes, 'calendar')}>
        <Box className={pick(classes, 'week')}>
          {LETTERS.map((day, index) => (
            <Text key={index} size="sm" tone="quiet" ta="center">
              {day}
            </Text>
          ))}
        </Box>
        <Box className={pick(classes, 'grid')} role="img" aria-label={label}>
          {cells.map((day, index) => {
            if (day < 1 || day > dayCount) return <Box key={index} />;
            const isPast = day <= passedDays;
            const level = Math.max(0, Math.min(SCALE_TOP, Math.round(levels[day - 1] ?? 0)));
            return (
              <Box
                key={index}
                className={pick(classes, 'day')}
                data-day={day}
                data-state={isPast ? 'past' : 'future'}
                {...(isPast ? { 'data-level': level } : {})}
                {...(day === today ? { 'data-today': true } : {})}
              />
            );
          })}
        </Box>
      </Box>
      <Group className={pick(classes, 'legend')} gap="xs" wrap="nowrap">
        <Text size="sm" tone="quiet">
          {legend.less}
        </Text>
        {Array.from({ length: SCALE_TOP + 1 }, (_, level) => (
          <Box key={level} className={pick(classes, 'swatch')} data-level={level} />
        ))}
        <Text size="sm" tone="quiet">
          {legend.more}
        </Text>
      </Group>
    </Box>
  );
}
