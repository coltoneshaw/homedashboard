import { Group, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { addDays, type Day, dayOr, monthYear, shortDay, weekdayShortDay } from '@/lib/dates';
import { useFamily, useNow, useOpenSheet, WidgetTile } from '@/shared/board';
import type { SheetProperties, WidgetProperties } from '@/shared/board';
import type { DayLine } from '@/shared/ds';
import {
  Badge,
  Button,
  DaySchedule,
  EventLine,
  MoreLine,
  MonthGrid,
  RollingGrid,
  Sheet,
  StepNav,
  Text,
  WeekAhead,
} from '@/shared/ds';
import { CalendarBoard } from './CalendarBoard';
import { FULL, WEEK_FULL } from './calendarBoardIds';
import { useCalendarSettings } from './calendarSettings';
import {
  aheadOf,
  allDayOf,
  monthWeeksAround,
  monthFrom,
  monthOf,
  rollingOf,
  scheduleOf,
  spansOf,
} from './calendarViews';
import { useAdding } from './useAdding';
import { useDayOpen } from './useDayOpen';
import { useHasSteps } from './useSteps';
import { usePicked } from './usePicked';
import { useStepped } from './useStepped';
import { useCalendarEvents } from './useCalendar';

/**
Everyone's day side by side on a board. It opens the calendar full screen
unless it is already there.
*/
export function DayView({
  isOpenable,
  hasSteps = false,
  only = [],
  on,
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
  /**
  The day it opens on. Left out, today.
  */
  on?: Day;
}) {
  const { open } = useOpenSheet();
  const now = useNow();
  const family = useFamily();
  const [days, setDays] = useStepped();
  const day = addDays(on ?? now.today, days);
  const isToday = day === now.today;
  const events = useCalendarEvents(day, day);
  const { onPick, details } = usePicked(events.data?.events ?? []);
  // Add event starts on the day the tile shows.
  const { add, actions: wide, adding } = useAdding(day);
  // On a phone the button is "Add", so the title keeps its one line.
  const isPhone = useMediaQuery('(max-width: 36em)');
  const actions = isPhone ? wide?.map((action) => ({ ...action, label: 'Add' })) : wide;
  const picked = family.people.filter((person) => only.includes(person.id));
  // Someone picked who has since left the family leaves everyone showing, not nobody.
  const shown = picked.length > 0 ? picked : family.people;
  // Everyone picked is everyone's day, as nobody picked is.
  const isEveryone = picked.length === 0 || picked.length === family.people.length;
  const whose = isEveryone ? "Everyone's day" : picked.map((person) => person.name).join(' and ');
  // Everyone's day on today says no day; a set day, or someone's day, names it.
  const label = isToday && isEveryone ? whose : `${whose}: ${isToday ? 'today' : shortDay(day)}`;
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
            <WholeDays
              lines={allDayOf(list.events, shown, day, now.timezone)}
              onPick={onPick}
              {...(isOpenable && {
                onMore: () => {
                  open(FULL);
                },
              })}
            />
            <DaySchedule
              date={day}
              people={scheduleOf(list.events, shown, day, now.timezone)}
              fromHour={7}
              toHour={21}
              {...(isToday && { now: now.minutes })}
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
A day's whole-day dates above its columns: two at most, then how many more,
so the hours are never pushed far down.
*/
function WholeDays({
  lines,
  onPick,
  onMore,
}: {
  lines: readonly DayLine[];
  onPick: (id: string) => void;
  onMore?: () => void;
}) {
  if (lines.length === 0) return null;
  const shown = lines.length > MOST_WHOLE_DAYS ? lines.slice(0, MOST_WHOLE_DAYS) : lines;
  return (
    <Stack gap="xs">
      {shown.map((line) => (
        <EventLine key={line.id} line={line} size="sm" onPick={onPick} />
      ))}
      {lines.length > shown.length && (
        <MoreLine count={lines.length - shown.length} {...(onMore && { onOpen: onMore })} />
      )}
    </Stack>
  );
}

const MOST_WHOLE_DAYS = 2;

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
  const [weeks, setWeeks] = useStepped();
  const from = addDays(now.today, weeks * 7);
  const events = useCalendarEvents(from, addDays(from, 6));
  const list = events.data?.events ?? [];
  const { onPick, details } = usePicked(list);
  const { adding } = useAdding();
  return (
    <>
      <WeekAhead
        days={aheadOf(list, family.people, from, now.timezone, now.today)}
        spans={spansOf(list, family.people, now.timezone)}
        onPick={onPick}
        {...(hasSteps && {
          nav: (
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
  /**
  The day to show, as 2027-06-14. Empty, today.
  */
  day: string;
}

/**
Everyone's day as a tile on a board, or only the people a parent picked.
*/
export function DayTile({ settings }: WidgetProperties<DaySettings>) {
  const hasSteps = useHasSteps();
  const { today } = useNow();
  return (
    <DayView
      isOpenable
      hasSteps={hasSteps}
      only={settings.people}
      on={dayOr(settings.day, today)}
    />
  );
}

/**
The week ahead as a tile on a board.
*/
export function WeekTile() {
  const hasSteps = useHasSteps();
  return <WeekView isOpenable hasSteps={hasSteps} />;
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
  const [months, setMonths] = useStepped();
  const month = months === 0 ? now.today : monthFrom(now.today, months);
  const { from, to } = monthWeeksAround(month);
  const events = useCalendarEvents(from, to);
  const { onPick, details } = usePicked(events.data?.events ?? []);
  const { add, actions, adding } = useAdding();
  const { onOpen, popOut } = useDayOpen(events.data?.events ?? [], onPick, add);
  // The month and its arrows share the tile's head with Add event; a phone has no room, so they drop to a line of their own.
  const isPhone = useMediaQuery('(max-width: 36em)');
  const nav = (
    <Group gap="sm" wrap="nowrap" justify="space-between">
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
  );
  return (
    <>
      <WidgetTile
        label="This month"
        query={events}
        {...(!isPhone && { status: nav })}
        {...(actions && { actions })}
      >
        {(list) => (
          <Stack gap="xs" flex={1} mih={0}>
            {isPhone ? nav : null}
            <MonthGrid
              month={month}
              today={now.today}
              lines={monthOf(list.events, family.people, now.timezone)}
              onOpen={onOpen}
            />
          </Stack>
        )}
      </WidgetTile>
      {popOut}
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
  const [back, setBack] = useStepped();
  const { from, to, weeks } = rollingOf(now.today, back);
  const events = useCalendarEvents(from, to);
  const { onPick, details } = usePicked(events.data?.events ?? []);
  const { add, adding } = useAdding();
  const { onOpen, popOut } = useDayOpen(events.data?.events ?? [], onPick, add);
  return (
    <>
      <WidgetTile
        label="Rolling month"
        query={events}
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
              onOpen={onOpen}
            />
          </Stack>
        )}
      </WidgetTile>
      {popOut}
      {details}
      {adding}
    </>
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
