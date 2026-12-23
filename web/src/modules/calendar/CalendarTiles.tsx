import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { useLocation } from 'react-router';
import { addDays, monthYear, shortDay, weekdayShortDay } from '@/lib/dates';
import { useFamily, useNow, useOpenSheet, WidgetTile } from '@/shared/board';
import type { SheetProperties, WidgetProperties } from '@/shared/board';
import {
  Badge,
  Button,
  DaySchedule,
  MonthGrid,
  RollingGrid,
  Sheet,
  StepNav,
  Text,
  WeekAhead,
} from '@/shared/ds';
import {
  sampleAheadDays,
  sampleMonthEvents,
  sampleNow,
  sampleSpans,
  sampleTimeline,
} from '@/shared/sample/sampleWeek';
import { CalendarBoard } from './CalendarBoard';
import { FULL, WEEK_FULL } from './calendarBoardIds';
import { useCalendarSettings } from './calendarSettings';
import {
  aheadOf,
  monthAround,
  monthFrom,
  monthOf,
  rollingOf,
  scheduleOf,
  spansOf,
} from './calendarViews';
import { AddButtons } from './AddButtons';
import { useAdding } from './useAdding';
import { usePicked } from './usePicked';
import { useCalendarEvents } from './useCalendar';

/**
Everyone's day side by side on a board. It opens the calendar full screen
unless it is already there.
*/
export function DayView({
  isOpenable,
  hasSteps = false,
  only = [],
}: {
  isOpenable: boolean;
  /**
  Back, next and Today: on the Calendar page and its sheet, not on the copies elsewhere.
  */
  hasSteps?: boolean;
  /**
  Show only these people's days, by id. Empty, everyone's.
  */
  only?: readonly number[];
}) {
  const { open } = useOpenSheet();
  const now = useNow();
  const family = useFamily();
  const [days, setDays] = useState(0);
  const day = addDays(now.today, days);
  const events = useCalendarEvents(day, day);
  const { onPick, details } = usePicked(events.data?.events ?? []);
  const { add, actions, adding } = useAdding();
  const picked = family.people.filter((person) => only.includes(person.id));
  // Someone picked who has since left the family leaves everyone showing, not nobody.
  const shown = picked.length > 0 ? picked : family.people;
  const label =
    picked.length === 0
      ? "Everyone's day"
      : `${picked.map((person) => person.name).join(' and ')}: ${days === 0 ? 'today' : shortDay(day)}`;
  return (
    <>
      <WidgetTile
        label={label}
        query={events}
        {...(actions && { actions })}
        {...(isOpenable && {
          onOpen: () => {
            open(FULL);
          },
        })}
      >
        {(list) => (
          <Stack gap="xs" flex={1} mih={0}>
            {hasSteps && (
              <Group justify="space-between" wrap="nowrap">
                <Text kind="strong">{weekdayShortDay(day)}</Text>
                <StepNav
                  unit="day"
                  onStep={(by) => {
                    setDays(days + by);
                  }}
                  {...(days !== 0 && {
                    onToday: () => {
                      setDays(0);
                    },
                  })}
                />
              </Group>
            )}
            <DaySchedule
              date={day}
              people={scheduleOf(list.events, shown, day, now.timezone)}
              fromHour={7}
              toHour={21}
              {...(days === 0 && { now: now.minutes })}
              onPick={onPick}
              {...(add && {
                onAdd: (minutes: number) => {
                  add(day, minutes);
                },
              })}
            />
          </Stack>
        )}
      </WidgetTile>
      {details}
      {adding}
    </>
  );
}

/**
The week ahead on a board. It opens the calendar full screen unless it is
already there.
*/
export function WeekView({
  isOpenable,
  hasSteps = false,
  maxLines,
}: {
  isOpenable: boolean;
  /**
  Back, next and Today: on the Calendar page and its sheet, not on the copies elsewhere.
  */
  hasSteps?: boolean;
  maxLines?: number;
}) {
  const { open } = useOpenSheet();
  const now = useNow();
  const family = useFamily();
  const [weeks, setWeeks] = useState(0);
  const from = addDays(now.today, weeks * 7);
  const events = useCalendarEvents(from, addDays(from, 6));
  const list = events.data?.events ?? [];
  const { onPick, details } = usePicked(list);
  const { actions, adding } = useAdding();
  return (
    <>
      <WeekAhead
        days={aheadOf(list, family.people, from, now.timezone, now.today)}
        spans={spansOf(list, family.people, now.timezone)}
        onPick={onPick}
        {...((hasSteps || actions) && {
          actions: (
            <Group gap="xs" wrap="nowrap">
              {hasSteps && (
                <StepNav
                  unit="week"
                  onStep={(by) => {
                    setWeeks(weeks + by);
                  }}
                  {...(weeks !== 0 && {
                    onToday: () => {
                      setWeeks(0);
                    },
                  })}
                />
              )}
              {actions && <AddButtons actions={actions} />}
            </Group>
          ),
        })}
        {...(maxLines !== undefined && { maxLines })}
        {...(isOpenable && {
          onOpen: () => {
            open(WEEK_FULL);
          },
        })}
      />
      {details}
      {adding}
    </>
  );
}

/**
Whose day the tile shows.
*/
export interface DaySettings {
  /**
  The people to show, by id. Empty, everyone.
  */
  people: readonly number[];
}

/**
Everyone's day as a tile on a board, or only the people a parent picked.
*/
export function DayTile({ settings }: WidgetProperties<DaySettings>) {
  const isHere = useLocation().pathname === '/calendar';
  return <DayView isOpenable hasSteps={isHere} only={settings.people} />;
}

/**
The week ahead as a tile on a board.
*/
export function WeekTile() {
  const isHere = useLocation().pathname === '/calendar';
  return <WeekView isOpenable hasSteps={isHere} />;
}

/**
The month at a glance on a board: the calendar month, or the rolling month a
parent chose in Admin.
*/
export function MonthTile() {
  const { monthView } = useCalendarSettings();
  return monthView === 'rolling' ? <RollingMonth /> : <CalendarMonth />;
}

/**
The calendar month, today's to start. Back and next step a month at a time
and Today comes home.
*/
function CalendarMonth() {
  const now = useNow();
  const family = useFamily();
  const [months, setMonths] = useState(0);
  const month = months === 0 ? now.today : monthFrom(now.today, months);
  const { from, to } = monthAround(month);
  const events = useCalendarEvents(from, to);
  const { onPick, details } = usePicked(events.data?.events ?? []);
  const { add, actions, adding } = useAdding();
  return (
    <>
      <WidgetTile label="This month" query={events} {...(actions && { actions })}>
        {(list) => (
          <Stack gap="xs" flex={1} mih={0}>
            <Group justify="space-between" wrap="nowrap">
              <Text kind="strong">{monthYear(month)}</Text>
              <StepNav
                unit="month"
                onStep={(by) => {
                  setMonths(months + by);
                }}
                {...(months !== 0 && {
                  onToday: () => {
                    setMonths(0);
                  },
                })}
              />
            </Group>
            <MonthGrid
              month={month}
              today={now.today}
              lines={monthOf(list.events, family.people, now.timezone)}
              onPick={onPick}
              {...(add && {
                onAdd: (day: string) => {
                  add(day);
                },
              })}
            />
          </Stack>
        )}
      </WidgetTile>
      {details}
      {adding}
    </>
  );
}

/**
Five weeks from the start of this week. "Earlier weeks" steps back a week at
a time, "This week" comes home, and a pill says where it starts while back.
*/
function RollingMonth() {
  const now = useNow();
  const family = useFamily();
  const [back, setBack] = useState(0);
  const { from, to, weeks } = rollingOf(now.today, back);
  const events = useCalendarEvents(from, to);
  const { onPick, details } = usePicked(events.data?.events ?? []);
  const { add, actions, adding } = useAdding();
  return (
    <>
      <WidgetTile
        label="Rolling month"
        query={events}
        {...(actions && { actions })}
        status={<Text size="sm" kind="strong">{`${shortDay(from)} to ${shortDay(to)}`}</Text>}
      >
        {(list) => (
          <Stack gap="sm">
            <Group gap="sm" justify="space-between" wrap="wrap">
              {back > 0 ? (
                <Badge tone="family">{`Showing from ${shortDay(from)}`}</Badge>
              ) : (
                <span />
              )}
              <Group gap="xs" wrap="nowrap">
                <Button
                  kind="soft"
                  size="sm"
                  onClick={() => {
                    setBack(back + 1);
                  }}
                >
                  ← Earlier weeks
                </Button>
                <Button
                  kind={back === 0 ? 'primary' : 'soft'}
                  size="sm"
                  aria-current={back === 0 ? 'date' : undefined}
                  onClick={() => {
                    setBack(0);
                  }}
                >
                  This week
                </Button>
                <Button
                  kind="soft"
                  size="sm"
                  aria-label="Later weeks"
                  disabled={back === 0}
                  onClick={() => {
                    setBack(Math.max(0, back - 1));
                  }}
                >
                  →
                </Button>
              </Group>
            </Group>
            <RollingGrid
              weeks={weeks}
              lines={monthOf(list.events, family.people, now.timezone)}
              onPick={onPick}
              {...(add && {
                onAdd: (day: string) => {
                  add(day);
                },
              })}
            />
          </Stack>
        )}
      </WidgetTile>
      {details}
      {adding}
    </>
  );
}

// The day the made-up week starts on, and a mid-morning time in it.
const SAMPLE_DAY = '2026-12-14';
const SAMPLE_MINUTES = 605;

/**
Everyone's day with a made-up family's day in it, for the gallery.
*/
export function DayPreview() {
  return (
    <WidgetTile label="Everyone's day">
      <DaySchedule
        date={SAMPLE_DAY}
        people={sampleTimeline}
        fromHour={7}
        toHour={21}
        now={SAMPLE_MINUTES}
      />
    </WidgetTile>
  );
}

/**
The week ahead with a made-up week in it, for the gallery.
*/
export function WeekPreview() {
  return <WeekAhead now={sampleNow} days={sampleAheadDays} spans={sampleSpans} />;
}

/**
The month with a made-up month in it, for the gallery.
*/
export function MonthPreview() {
  return (
    <WidgetTile label="This month">
      <MonthGrid month={SAMPLE_DAY} today={SAMPLE_DAY} lines={sampleMonthEvents} />
    </WidgetTile>
  );
}

/**
The calendar, full screen, from any tile on any board.
*/
export function CalendarSheet({ subject, onClose }: SheetProperties) {
  const now = useNow();
  return (
    <Sheet isOpen={subject !== undefined} onClose={onClose} title="Calendar" aside={now.date}>
      <CalendarBoard />
    </Sheet>
  );
}
