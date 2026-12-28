import { Box, UnstyledButton } from '@mantine/core';
import { shortDay, WEEKDAYS } from '@/lib/dates';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { useFitting } from '../layout/useFitting';
import { EventLine } from './EventLine';
import type { DayLine } from './EventLine';
import classes from './MonthDays.module.css';

/**
One day of a month's grid.
*/
export interface MonthDay {
  /**
  YYYY-MM-DD.
  */
  date: string;
  /**
  The number to write: 14.
  */
  day: number;
  isToday: boolean;
  /**
  A day of the month before or after, there to fill the week: written quieter.
  */
  isOutside?: boolean;
  /**
  A short month name under the number, where a new month starts in a run of weeks: "Jan".
  */
  monthLabel?: string;
}

/**
Something on a day of the month: a line, or a date that matters.
*/
export interface MonthLine extends DayLine {
  /**
  The day it is on, as YYYY-MM-DD.
  */
  on: string;
}

interface MonthDaysProperties {
  weeks: readonly (readonly MonthDay[])[];
  lines: readonly MonthLine[];
  /**
  Called with a line's id when it is pressed.
  */
  onPick?: (id: string) => void;
  /**
  Called with a day when it is tapped anywhere: opening it, with its whole
  list. Its lines are then part of the day and not pressed on their own.
  */
  onOpen?: (day: string) => void;
}

/**
Dates that matter first, at the top of the day; then the rest as they came.
*/
function ordered(lines: readonly MonthLine[]): MonthLine[] {
  return lines.toSorted((a, b) => Number(b.kind !== undefined) - Number(a.kind !== undefined));
}

/**
One day: its number, as many lines as fit, and "+N more" on the number's line
for the rest. With `onOpen` the whole day is one button that opens it.
*/
function Day({
  day,
  lines,
  onPick,
  onOpen,
}: {
  day: MonthDay;
  lines: readonly MonthLine[];
  onPick?: (id: string) => void;
  onOpen?: (day: string) => void;
}) {
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    `${day.date}|${lines.map((line) => line.id).join('|')}`,
    false,
  );
  const count = shown ?? lines.length;
  const more = lines.length - count;
  const head = (
    <>
      <Text
        size="sm"
        kind="strong"
        tone={day.isOutside ? 'quiet' : 'plain'}
        className={pick(classes, 'number')}
        {...(day.isToday && { 'aria-current': 'date' as const })}
      >
        {day.day}
      </Text>
      {day.monthLabel === undefined ? null : (
        <Text size="xs" tone="quiet">
          {day.monthLabel}
        </Text>
      )}
      {more > 0 ? (
        <Text size="xs" kind="strong" className={pick(classes, 'more')}>
          {`+${more} more`}
        </Text>
      ) : null}
    </>
  );
  return (
    <Box
      className={pick(classes, 'day')}
      data-today={day.isToday || undefined}
      data-outside={day.isOutside === true || undefined}
      data-opens={onOpen ? true : undefined}
    >
      {onOpen ? (
        // The whole day, under its number and lines: one press opens it.
        <UnstyledButton
          className={pick(classes, 'open')}
          aria-label={`${shortDay(day.date)}: ${lines.length === 0 ? 'nothing' : String(lines.length)} on the calendar`}
          onClick={() => {
            onOpen(day.date);
          }}
        />
      ) : null}
      <div className={pick(classes, 'head')}>{head}</div>
      <div ref={ref} className={pick(classes, 'lines')}>
        {lines.slice(0, count).map((line) => (
          <EventLine key={line.id} line={line} size="xs" {...(onPick && !onOpen && { onPick })} />
        ))}
      </div>
    </Box>
  );
}

/**
Whole weeks from Monday, every day the same size, today's number ringed.
Each day shows the dates that matter in their pale band, then plain lines
with a dot for each person, as many as fit; "+N more" on the number's line
says how many did not, and a press on the day opens them all.
*/
export function MonthDays({ weeks, lines, onPick, onOpen }: MonthDaysProperties) {
  const byDay = new Map<string, MonthLine[]>();
  for (const line of ordered(lines)) byDay.set(line.on, [...(byDay.get(line.on) ?? []), line]);
  return (
    <div className={pick(classes, 'root')} data-month-days>
      <div className={pick(classes, 'weekdays')}>
        {WEEKDAYS.short.map((name) => (
          <Text key={name} size="sm" kind="strong" tone="quiet" ta="center">
            {name}
          </Text>
        ))}
      </div>
      <Box className={pick(classes, 'grid')} __vars={{ '--weeks': String(weeks.length) }}>
        {weeks.flat().map((day) => (
          <Day
            key={day.date}
            day={day}
            lines={byDay.get(day.date) ?? []}
            {...(onPick && { onPick })}
            {...(onOpen && { onOpen })}
          />
        ))}
      </Box>
    </div>
  );
}
