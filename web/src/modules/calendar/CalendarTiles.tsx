import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { addDays, shortDay } from '@/lib/dates';
import type { CalendarEvent } from '@/lib/wire';
import { OffBoard, useFamily, useNow, useOpenSheet, WidgetTile } from '@/shared/board';
import type { SheetProperties, WidgetProperties } from '@/shared/board';
import {
  Badge,
  Button,
  DaySchedule,
  MonthGrid,
  RollingGrid,
  Sheet,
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
import { FULL } from './calendarBoardIds';
import { useCalendarSettings } from './calendarSettings';
import {
  aheadOf,
  entryOf,
  monthAround,
  monthOf,
  rollingOf,
  scheduleOf,
  spansOf,
} from './calendarViews';
import { EventDetails } from './EventDetails';
import { useCalendarEvents } from './useCalendar';

/**
Which event is being looked at, and the dialog that shows it. Pressing an
event in any view shows what its calendar says about it.
*/
function usePicked(events: readonly CalendarEvent[]) {
  const [picked, setPicked] = useState<number>();
  return {
    onPick: (id: string) => {
      setPicked(entryOf(events, id));
    },
    details: (
      <OffBoard>
        <EventDetails
          id={picked}
          onClose={() => {
            setPicked(undefined);
          }}
        />
      </OffBoard>
    ),
  };
}

/**
Everyone's day side by side on a board. It opens the calendar full screen
unless it is already there.
*/
export function DayView({
  isOpenable,
  only = [],
}: {
  isOpenable: boolean;
  /**
  Show only these people's days, by id. Empty, everyone's.
  */
  only?: readonly number[];
}) {
  const { open } = useOpenSheet();
  const now = useNow();
  const family = useFamily();
  const events = useCalendarEvents(now.today, now.today);
  const { onPick, details } = usePicked(events.data?.events ?? []);
  const picked = family.people.filter((person) => only.includes(person.id));
  // Someone picked who has since left the family leaves everyone showing, not nobody.
  const shown = picked.length > 0 ? picked : family.people;
  const label =
    picked.length === 0
      ? "Everyone's day"
      : `${picked.map((person) => person.name).join(' and ')}: today`;
  return (
    <>
      <WidgetTile
        label={label}
        owner="family"
        query={events}
        {...(isOpenable && {
          onOpen: () => {
            open(FULL);
          },
        })}
      >
        {(list) => (
          <DaySchedule
            date={now.today}
            people={scheduleOf(list.events, shown, now.today, now.timezone)}
            fromHour={7}
            toHour={21}
            now={now.minutes}
            onPick={onPick}
            {...(isOpenable && {
              onOpen: () => {
                open(FULL);
              },
            })}
          />
        )}
      </WidgetTile>
      {details}
    </>
  );
}

/**
The week ahead on a board. It opens the calendar full screen unless it is
already there.
*/
export function WeekView({ isOpenable, maxLines }: { isOpenable: boolean; maxLines?: number }) {
  const { open } = useOpenSheet();
  const now = useNow();
  const family = useFamily();
  const events = useCalendarEvents(now.today, addDays(now.today, 6));
  const list = events.data?.events ?? [];
  const { onPick, details } = usePicked(list);
  return (
    <>
      <WeekAhead
        days={aheadOf(list, family.people, now.today, now.timezone)}
        spans={spansOf(list, family.people, now.timezone)}
        onPick={onPick}
        {...(maxLines !== undefined && { maxLines })}
        {...(isOpenable && {
          onOpen: () => {
            open(FULL);
          },
        })}
      />
      {details}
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
  return <DayView isOpenable only={settings.people} />;
}

/**
The week ahead as a tile on a board.
*/
export function WeekTile() {
  return <WeekView isOpenable />;
}

/**
The month at a glance on a board: the calendar month, or the rolling month a
parent chose in Admin.
*/
export function MonthTile() {
  const { monthView } = useCalendarSettings();
  return monthView === 'rolling' ? <RollingMonth /> : <CalendarMonth />;
}

function CalendarMonth() {
  const now = useNow();
  const family = useFamily();
  const { from, to } = monthAround(now.today);
  const events = useCalendarEvents(from, to);
  const { onPick, details } = usePicked(events.data?.events ?? []);
  return (
    <>
      <WidgetTile label="This month" owner="family" query={events} isGrowing>
        {(list) => (
          <MonthGrid
            month={now.today}
            events={monthOf(list.events, family.people, now.timezone)}
            onPick={onPick}
          />
        )}
      </WidgetTile>
      {details}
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
  return (
    <>
      <WidgetTile
        label="Rolling month"
        owner="family"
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
              events={monthOf(list.events, family.people, now.timezone)}
              onPick={onPick}
            />
          </Stack>
        )}
      </WidgetTile>
      {details}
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
    <WidgetTile label="Everyone's day" owner="family">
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
    <WidgetTile label="This month" owner="family">
      <MonthGrid month={SAMPLE_DAY} events={sampleMonthEvents} />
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
