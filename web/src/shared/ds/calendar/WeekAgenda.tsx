import { Box, Divider, Group, Stack, UnstyledButton } from '@mantine/core';
import { Fragment, useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { Tile } from '../layout/Tile';
import { PersonDots } from '../people/PersonDots';
import { EventLine } from './EventLine';
import type { DayLine } from './EventLine';
import { MiniMonth } from './MiniMonth';
import classes from './WeekAgenda.module.css';

/**
One thing on a day of the opened week: a date that matters, or an event
with its start time written above its title.
*/
interface AgendaLine extends DayLine {
  /**
  "9:30". Left out for an all-day event.
  */
  time?: string;
}

interface AgendaDay {
  date: string;
  /**
  "Tue"
  */
  weekday: string;
  /**
  "Dec 22"
  */
  label: string;
  isToday: boolean;
  lines: readonly AgendaLine[];
}

interface AgendaDate extends DayLine {
  /**
  "Thu, Dec 24"
  */
  label: string;
}

interface WeekAgendaProperties {
  month: Parameters<typeof MiniMonth>[0];
  /**
  The dates that matter, in order, for the list beside the month.
  */
  dates: readonly AgendaDate[];
  days: readonly AgendaDay[];
  /**
  The way to other weeks (StepNav), over the days.
  */
  nav?: ReactNode;
  onPick?: (id: string) => void;
  /**
  Called with a day when the empty space under its events is tapped.
  */
  onAdd?: (day: string) => void;
}

/**
An event in a day's column: the dots and the time on one line, the title in
bold under it.
*/
function Timed({ line, onPick }: { line: AgendaLine; onPick?: (id: string) => void }) {
  const body = (
    <Stack gap={0} miw={0}>
      <Group gap="xs" wrap="nowrap">
        <PersonDots colors={line.colors} />
        {line.time === undefined ? null : (
          <Text size="sm" kind="strong" tone="quiet">
            {line.time}
          </Text>
        )}
      </Group>
      <Text kind="strong" className={pick(classes, 'words')}>
        {line.text}
      </Text>
      {line.names === undefined ? null : (
        <Text size="xs" tone="quiet">
          {line.names}
        </Text>
      )}
    </Stack>
  );
  return onPick ? (
    <UnstyledButton
      className={pick(classes, 'press')}
      onClick={() => {
        onPick(line.id);
      }}
    >
      {body}
    </UnstyledButton>
  ) : (
    body
  );
}

/**
Dates that matter first, at the top of the day.
*/
function datesFirst(lines: readonly AgendaLine[]): AgendaLine[] {
  return lines.toSorted((a, b) => Number(b.kind !== undefined) - Number(a.kind !== undefined));
}

/**
The week opened full screen: a small month and the dates that matter
across the top, then the seven days as columns, each with its dates in
their pale band and its events in time order.
*/
export function WeekAgenda({ month, dates, days, nav, onPick, onAdd }: WeekAgendaProperties) {
  const scroll = useRef<HTMLDivElement>(null);
  const [isMoreBelow, setIsMoreBelow] = useState(false);
  const readBelow = () => {
    const box = scroll.current;
    if (box) setIsMoreBelow(box.scrollTop + box.clientHeight < box.scrollHeight - 1);
  };
  useEffect(() => {
    const box = scroll.current;
    if (!box) return undefined;
    readBelow();
    const observer = new ResizeObserver(readBelow);
    observer.observe(box);
    return () => {
      observer.disconnect();
    };
  }, [days]);
  return (
    <Stack gap="md" flex={1} mih={0}>
      <Box className={pick(classes, 'top')}>
        <Tile h="auto">
          <MiniMonth {...month} />
        </Tile>
        <Tile label="Dates" h="auto">
          {dates.length === 0 ? (
            <Text tone="quiet">Nothing this month</Text>
          ) : (
            <div className={pick(classes, 'dates')}>
              {dates.map((date) => (
                <Fragment key={date.id}>
                  <Text tone="quiet">{date.label}</Text>
                  <EventLine
                    line={{ ...date, kind: date.kind ?? 'allDay' }}
                    size="md"
                    isTall
                    isBare
                    {...(onPick && { onPick })}
                  />
                </Fragment>
              ))}
            </div>
          )}
        </Tile>
      </Box>
      <Group justify="space-between" wrap="nowrap">
        {days.every((day) => day.lines.length === 0) ? (
          <Text tone="quiet">Nothing this week</Text>
        ) : (
          <span />
        )}
        {nav}
      </Group>
      <Box
        className={pick(classes, 'scroll')}
        ref={scroll}
        mod={{ more: isMoreBelow }}
        onScroll={readBelow}
      >
        <div className={pick(classes, 'days')}>
          {days.map((day) => (
            <Tile key={day.date}>
              <Stack gap="xs" flex={1} data-today={day.isToday || undefined}>
                <Group
                  gap="xs"
                  wrap="nowrap"
                  align="baseline"
                  className={pick(classes, 'head')}
                  data-today={day.isToday || undefined}
                  {...(day.isToday && { 'aria-current': 'date' as const })}
                >
                  <Title order={4}>{day.weekday}</Title>
                  <Text className={pick(classes, 'label')}>{day.label}</Text>
                </Group>
                <Divider />
                {datesFirst(day.lines).map((line) =>
                  line.kind === undefined ? (
                    <Fragment key={line.id}>
                      <Timed line={line} {...(onPick && { onPick })} />
                      <Divider />
                    </Fragment>
                  ) : (
                    <EventLine
                      key={line.id}
                      line={line}
                      size="sm"
                      isTall
                      {...(onPick && { onPick })}
                    />
                  ),
                )}
                {onAdd ? (
                  // The day's empty space. Out of the tab order: the + on the head is the way by keyboard.
                  <UnstyledButton
                    className={pick(classes, 'add')}
                    tabIndex={-1}
                    aria-label={`Add event on ${day.label}`}
                    onClick={() => {
                      onAdd(day.date);
                    }}
                  />
                ) : null}
              </Stack>
            </Tile>
          ))}
        </div>
      </Box>
    </Stack>
  );
}
