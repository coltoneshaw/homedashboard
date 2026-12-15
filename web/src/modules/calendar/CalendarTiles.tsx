import { addDays } from '@/lib/dates';
import { useFamily, useNow, useOpenSheet, WidgetTile } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { DaySchedule, MonthGrid, Sheet, WeekAhead } from '@/shared/ds';
import { CalendarBoard } from './CalendarBoard';
import { FULL } from './calendarBoardIds';
import { aheadOf, monthAround, monthOf, scheduleOf, spansOf } from './calendarViews';
import { useCalendarEvents } from './useCalendar';

/**
Everyone's day side by side on a board. It opens the calendar full screen
unless it is already there.
*/
export function DayView({ isOpenable }: { isOpenable: boolean }) {
  const { open } = useOpenSheet();
  const now = useNow();
  const family = useFamily();
  const events = useCalendarEvents(now.today, now.today);
  return (
    <WidgetTile
      label="Everyone's day"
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
          people={scheduleOf(list.events, family.people, now.today, now.timezone)}
          fromHour={7}
          toHour={21}
          now={now.minutes}
        />
      )}
    </WidgetTile>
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
  return (
    <WeekAhead
      days={aheadOf(list, family.people, now.today, now.timezone)}
      spans={spansOf(list, family.people, now.timezone)}
      {...(maxLines !== undefined && { maxLines })}
      {...(isOpenable && {
        onOpen: () => {
          open(FULL);
        },
      })}
    />
  );
}

/**
Everyone's day as a tile on a board.
*/
export function DayTile() {
  return <DayView isOpenable />;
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
  return (
    <WidgetTile label="This month" owner="family" query={events}>
      {(list) => (
        <MonthGrid month={now.today} events={monthOf(list.events, family.people, now.timezone)} />
      )}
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
