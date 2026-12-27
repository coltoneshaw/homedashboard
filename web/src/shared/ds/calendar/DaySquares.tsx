import { Box, Group, Stack } from '@mantine/core';
import { addDays, daysBetween, shortDay, weekdayOf, WEEKDAYS } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { heatColour } from '../progress/chartColours';
import classes from './DaySquares.module.css';
import { placeSquares } from './yearSquares';
import type { YearSquare, YearSquareKind } from './yearSquares';

interface MonthProperties {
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
  The day of the month the week starts on. Below 1 is in the month before and
  past the month's end in the one after. Only for the week.
  */
  from?: number;
  /**
  Draw the week's days in the months either side as dates too. Without it they
  are drawn as nothing. Only for the week.
  */
  isAcrossMonths?: boolean;
  /**
  How many days of the month have passed, today included. Later days are thin
  marks.
  */
  passedDays: number;
  /**
  One level per day, from 0 (lightest) to 4 (darkest); index 0 is the 1st, or
  in the week the first of its seven days. Values outside the scale are held
  to it.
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

interface YearProperties {
  /**
  A year of windows: weeks run across and the days of a week down, newest at
  the end, which the box scrolls to when it is too narrow.
  */
  span: 'year';
  /**
  One square per window, oldest first. Daily squares fill a week a column; any
  other window is one a column in one row.
  */
  marks: readonly YearSquare[];
  /**
  What the picture says, for a screen reader: set by the caller.
  */
  label: string;
  /**
  The words for each look, said after a square's day when it is pointed at.
  */
  words: Readonly<Record<YearSquareKind, string>>;
  /**
  The looks to name under the squares, in order. No key without it.
  */
  legend?: readonly { mark: YearSquareKind; isStreak?: boolean; title: string }[];
}

type DaySquaresProperties = MonthProperties | YearProperties;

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
  date,
  isReal,
  isPast,
  level,
  isToday,
}: {
  date: number;
  isReal: boolean;
  isPast: boolean;
  level: number;
  isToday: boolean;
}) {
  const shade = Math.max(0, Math.min(SCALE_TOP, Math.round(level)));
  let background = 'transparent';
  if (isPast) background = heatColour(shade);
  else if (isReal) background = heatColour(0);
  return (
    <Box
      className={pick(classes, 'square')}
      mod={{
        day: isReal ? date : undefined,
        level: isPast ? shade : undefined,
        later: isReal && !isPast,
        after: !isReal,
        today: isToday,
      }}
      style={{ background }}
    />
  );
}

function YearCell({ mark, isStreak }: { mark: YearSquareKind; isStreak: boolean }) {
  return <Box className={pick(classes, 'yearCell')} data-mark={mark} data-streak={isStreak} />;
}

/**
Scrolls a grid that is wider than its box to the newest weeks, which are at its end.
*/
function showNewest(box: HTMLElement | null) {
  if (box) box.scrollLeft = box.scrollWidth;
}

/**
The year: the squares, then the key beside them as a sibling, so the caller's
gap sits between the two.
*/
function YearSquares({ marks, label, words, legend }: YearProperties) {
  const { cells, months, rows, weeks } = placeSquares(marks);
  return (
    <>
      <Box className={pick(classes, 'yearScroll')} ref={showNewest}>
        <Box
          className={pick(classes, 'yearGrid')}
          role="img"
          aria-label={label}
          __vars={{ '--weeks': String(weeks), '--rows': String(rows) }}
        >
          {months.map((month) => (
            <span
              key={`${month.name}${String(month.column)}`}
              className={pick(classes, 'yearMonth')}
              style={{ gridColumn: month.column }}
            >
              {month.name.slice(0, 3)}
            </span>
          ))}
          {cells.map(({ mark, column, row }) => (
            <Box
              key={mark.from}
              className={pick(classes, 'yearCell')}
              style={{ gridColumn: column, gridRow: row + 1 }}
              data-mark={mark.mark}
              data-streak={mark.inStreak}
              data-today={mark.isToday}
              title={`${shortDay(mark.from)}: ${words[mark.mark]}`}
            />
          ))}
        </Box>
      </Box>
      {legend ? (
        <Box className={pick(classes, 'yearLegend')}>
          {legend.map((item) => (
            <Box key={item.title} className={pick(classes, 'yearKey')}>
              <YearCell mark={item.mark} isStreak={item.isStreak ?? false} />
              <Text tone="quiet" size="sm">
                {item.title}
              </Text>
            </Box>
          ))}
        </Box>
      ) : null}
    </>
  );
}

/**
Days as squares, Monday first: past days shaded light to dark by level, days to
come thin marks, today ringed. The month span shares out the height it is given
between its weeks; the week span is seven squares. A Less/More legend sits
beside it when asked for, and under it on a phone. The year span is a year of
windows, each in the look of how it went, with a key of those looks under it
when asked for.
*/
export function DaySquares(properties: DaySquaresProperties) {
  return properties.span === 'year' ? (
    <YearSquares {...properties} />
  ) : (
    <MonthSquares {...properties} />
  );
}

function MonthSquares({
  month,
  span = 'month',
  from = 1,
  isAcrossMonths = false,
  passedDays,
  levels,
  today,
  label,
  legend,
}: MonthProperties) {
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
        {cells.map((day, index) => {
          const isWeek = span === 'week';
          const isReal = (isWeek && isAcrossMonths) || (day >= 1 && day <= dayCount);
          return (
            <Square
              key={index}
              date={Number(addDays(first, day - 1).slice(8, 10))}
              isReal={isReal}
              isPast={isReal && day <= passedDays}
              level={levels[isWeek ? index : day - 1] ?? 0}
              isToday={day === today}
            />
          );
        })}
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
