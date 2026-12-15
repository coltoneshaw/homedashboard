import { useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { DaySchedule, MonthGrid, Sheet, Tile, WeekAhead } from '@/shared/ds';
import {
  sampleAheadDays,
  sampleMonthEvents,
  sampleNow,
  sampleSpans,
  sampleTimeline,
} from '@/shared/sample/sampleWeek';
import { CalendarBoard } from './CalendarBoard';
import { FULL } from './calendarBoardIds';

/**
Everyone's day side by side on a board. It opens the calendar full screen.
*/
export function DayTile() {
  const { open } = useOpenSheet();
  return (
    <Tile
      label="Everyone's day"
      isRaised
      onOpen={() => {
        open(FULL);
      }}
    >
      <DaySchedule
        date="2026-12-14"
        people={sampleTimeline}
        fromHour={7}
        toHour={21}
        now={10 * 60 + 5}
      />
    </Tile>
  );
}

/**
The week ahead with its weather on a board. It opens the calendar full screen.
*/
export function WeekTile() {
  const { open } = useOpenSheet();
  return (
    <WeekAhead
      now={sampleNow}
      days={sampleAheadDays}
      spans={sampleSpans}
      onOpen={() => {
        open(FULL);
      }}
    />
  );
}

/**
The month at a glance on a board.
*/
export function MonthTile() {
  return (
    <Tile label="This month">
      <MonthGrid month="2026-12-14" events={sampleMonthEvents} />
    </Tile>
  );
}

/**
The calendar, full screen, from any tile on any board.
*/
export function CalendarSheet({ subject, onClose }: SheetProperties) {
  return (
    <Sheet isOpen={subject !== undefined} onClose={onClose} title="Calendar" aside="December 2026">
      <CalendarBoard />
    </Sheet>
  );
}
