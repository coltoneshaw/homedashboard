import { IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { addDays } from '@/lib/dates';
import type { CalendarEvent } from '@/lib/wire';
import { OffBoard, useFamily, useNow, useOpenSheet, WidgetTile } from '@/shared/board';
import type { SheetProperties, WidgetProperties } from '@/shared/board';
import { DaySchedule, MonthGrid, Sheet, WeekAhead } from '@/shared/ds';
import {
  sampleAheadDays,
  sampleMonthEvents,
  sampleNow,
  sampleSpans,
  sampleTimeline,
} from '@/shared/sample/sampleWeek';
import { CalendarBoard } from './CalendarBoard';
import { FULL } from './calendarBoardIds';
import { aheadOf, entryOf, monthAround, monthOf, scheduleOf, spansOf } from './calendarViews';
import { EventDetails } from './EventDetails';
import { EventForm } from './EventForm';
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
  const [isAdding, setIsAdding] = useState(false);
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
        actions={[
          {
            label: 'Add event',
            icon: IconPlus,
            isForParents: true,
            onRun: () => {
              setIsAdding(true);
            },
          },
        ]}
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
          />
        )}
      </WidgetTile>
      {details}
      <OffBoard>
        <EventForm
          opened={isAdding}
          day={now.today}
          onClose={() => {
            setIsAdding(false);
          }}
        />
      </OffBoard>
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
The month at a glance on a board.
*/
export function MonthTile() {
  const now = useNow();
  const family = useFamily();
  const { from, to } = monthAround(now.today);
  const events = useCalendarEvents(from, to);
  const { onPick, details } = usePicked(events.data?.events ?? []);
  return (
    <>
      <WidgetTile label="This month" owner="family" query={events}>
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
