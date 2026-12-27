import { Box, Group, Stack } from '@mantine/core';
import { addDays, daysBetween, weekdayOf, WEEKDAYS } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { heatColour } from '../progress/chartColours';
import classes from './DaySquares.module.css';

interface DaySquaresProperties {
  /**
  Any day in the month the squares belong to: "2026-12-14".
  */
  month: Day;
  /**
  The whole month, Monday first, its weeks sharing the height; or seven days
  from `from` as squares. Default the month.
  */
  span?: 'month' | 'week';
  /**
  The day of the month the week starts on. Below 1 is before the month, drawn
  as nothing. Only for the week.
  */
  from?: number;
  /**
  How many days of the month have passed, today included. Later days are thin
  marks.
  */
  passedDays: number;
  /**
  One level per day, from 0 (lightest) to 4 (darkest); index 0 is the 1st.
  Values outside the scale are held to it.
  */
  levels: readonly number[];
  /**
  The day of the month to ring.
  */
  today?: number;
  /**
  What the picture says, for a screen reader: set by the caller.
  */
  label: string;
  /**
  Words at the ends of a legend of the five shades. No legend without it.
  */
  legend?: { less: string; more: string };
}

const SCALE_TOP = 4;
const LETTERS = WEEKDAYS.long.map((day) => day.slice(0, 1));

function Letters() {
  return (
    <Box className={pick(classes, 'week')}>
      {LETTERS.map((letter, index) => (
        <Text key={index} size="sm" tone="quiet" ta="center">
          {letter}
        </Text>
      ))}
    </Box>
  );
}

function Square({
  day,
  dayCount,
  passedDays,
  levels,
  today,
}: {
  day: number;
  dayCount: number;
  passedDays: number;
  levels: readonly number[];
  today: number | undefined;
}) {
  const isReal = day >= 1 && day <= dayCount;
  const isPast = isReal && day <= passedDays;
  const level = Math.max(0, Math.min(SCALE_TOP, Math.round(levels[day - 1] ?? 0)));
  let background = 'transparent';
  if (isPast) background = heatColour(level);
  else if (isReal) background = heatColour(0);
  return (
    <Box
      className={pick(classes, 'square')}
      mod={{
        day: isReal ? day : undefined,
        level: isPast ? level : undefined,
        later: isReal && !isPast,
        after: !isReal,
        today: day === today,
      }}
      style={{ background }}
    />
  );
}

/**
Days as squares, Monday first: past days shaded light to dark by level, days to
come thin marks, today ringed. The month span shares out the height it is given
between its weeks; the week span is seven squares. A Less/More legend sits
beside it when asked for, and under it on a phone.
*/
export function DaySquares({
  month,
  span = 'month',
  from = 1,
  passedDays,
  levels,
  today,
  label,
  legend,
}: DaySquaresProperties) {
  const first = `${month.slice(0, 7)}-01`;
  const dayCount = daysBetween(first, `${addDays(first, 31).slice(0, 7)}-01`);
  const offset = weekdayOf(first) - 1;
  const cells =
    span === 'week'
      ? Array.from({ length: 7 }, (_, index) => from + index)
      : Array.from(
          { length: Math.ceil((offset + dayCount) / 7) * 7 },
          (_, index) => index - offset + 1,
        );
  const squares = (
    <Stack gap="xs" {...(span === 'month' ? { flex: 1, miw: 0, mih: 0 } : {})}>
      <Letters />
      <Box
        className={pick(classes, 'week')}
        mod={{ wide: span === 'month' }}
        {...(span === 'month' ? { style: { '--weeks': String(cells.length / 7) } } : {})}
        role="img"
        aria-label={label}
      >
        {cells.map((day, index) => (
          <Square
            key={index}
            day={day}
            dayCount={dayCount}
            passedDays={passedDays}
            levels={levels}
            today={today}
          />
        ))}
      </Box>
    </Stack>
  );
  if (!legend) return squares;
  return (
    <Box className={pick(classes, 'root')}>
      {squares}
      <Group className={pick(classes, 'legend')} gap="xs" wrap="nowrap">
        <Text size="sm" tone="quiet">
          {legend.less}
        </Text>
        {Array.from({ length: SCALE_TOP + 1 }, (_, level) => (
          <Box
            key={level}
            className={pick(classes, 'swatch')}
            style={{ background: heatColour(level) }}
            aria-hidden
          />
        ))}
        <Text size="sm" tone="quiet">
          {legend.more}
        </Text>
      </Group>
    </Box>
  );
}
