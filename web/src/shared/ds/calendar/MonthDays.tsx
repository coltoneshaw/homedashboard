import { useLayoutEffect, useState } from 'react';
import { Box, Popover, Stack, UnstyledButton } from '@mantine/core';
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
  Called with a day when its empty space is tapped: adding an event on it.
  Left out, a day's space does nothing.
  */
  onAdd?: (day: string) => void;
}

/**
Dates that matter first, at the top of the day; then the rest as they came.
*/
function ordered(lines: readonly MonthLine[]): MonthLine[] {
  return lines.toSorted((a, b) => Number(b.kind !== undefined) - Number(a.kind !== undefined));
}

/**
One day: its number, as many lines as fit, and "+N more" on the number's line
for the rest. The number's line opens the whole day's list.
*/
function Day({
  day,
  lines,
  onPick,
  onAdd,
}: {
  day: MonthDay;
  lines: readonly MonthLine[];
  onPick?: (id: string) => void;
  onAdd?: (day: string) => void;
}) {
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    `${day.date}|${lines.map((line) => line.id).join('|')}`,
    false,
  );
  // A second line whose words would be cut by an ellipsis is left to "+N more".
  const [cap, setCap] = useState<number | null>(null);
  const [isFirstCut, setIsFirstCut] = useState(false);
  useLayoutEffect(() => {
    if (shown === null) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- the cut is only known after the lines are drawn
      setCap(null);
      return;
    }
    const drawn = [...(ref.current?.children ?? [])];
    const cut = drawn.findIndex(
      (line, index) =>
        index > 0 &&
        [...line.querySelectorAll('*')].some(
          (element) => element.scrollWidth > element.clientWidth,
        ),
    );
    setCap(cut === -1 ? null : cut);
    setIsFirstCut(
      [...(drawn[0]?.querySelectorAll('*') ?? [])].some(
        (element) => element.scrollWidth > element.clientWidth,
      ),
    );
  }, [shown, ref]);
  const count = Math.min(shown ?? lines.length, cap ?? lines.length);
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
      data-adds={onAdd ? true : undefined}
    >
      {onAdd ? (
        // The day's empty space, under its number and lines. Out of the tab order: the + on the tile's head is the way there by keyboard.
        <UnstyledButton
          className={pick(classes, 'add')}
          tabIndex={-1}
          aria-label={`Add event on ${shortDay(day.date)}`}
          onClick={() => {
            onAdd(day.date);
          }}
        />
      ) : null}
      {lines.length > 0 ? (
        <Popover position="bottom" withArrow shadow="md" withinPortal>
          <Popover.Target>
            <UnstyledButton
              className={pick(classes, 'head')}
              aria-label={`${shortDay(day.date)}: ${String(lines.length)} on the calendar`}
            >
              {head}
            </UnstyledButton>
          </Popover.Target>
          {/* The whole day's list, kept on the screen: it scrolls rather than spill. */}
          <Popover.Dropdown className={pick(classes, 'list')}>
            <Stack gap="xs">
              {lines.map((line) => (
                <EventLine key={line.id} line={line} size="sm" isTall {...(onPick && { onPick })} />
              ))}
            </Stack>
          </Popover.Dropdown>
        </Popover>
      ) : (
        <div className={pick(classes, 'head')}>{head}</div>
      )}
      <div ref={ref} className={pick(classes, 'lines')}>
        {lines.slice(0, count).map((line, index) => (
          <EventLine
            key={line.id}
            line={line}
            size="xs"
            isOneLine={!(isFirstCut && index === 0)}
            {...(onPick && { onPick })}
          />
        ))}
      </div>
    </Box>
  );
}

/**
Whole weeks from Monday, every day the same size, today's number ringed.
Each day shows the dates that matter in their pale band, then plain lines
with a dot for each person, as many as fit; "+N more" on the number's line
says how many did not, and the number's line opens them all.
*/
export function MonthDays({ weeks, lines, onPick, onAdd }: MonthDaysProperties) {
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
            {...(onAdd && { onAdd })}
          />
        ))}
      </Box>
    </div>
  );
}
