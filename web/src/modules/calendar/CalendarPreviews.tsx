import { WidgetTile } from '@/shared/board';
import { DaySchedule, MonthGrid, WeekAhead } from '@/shared/ds';
import {
  sampleAheadDays,
  sampleMonthEvents,
  sampleNow,
  sampleSpans,
  sampleTimeline,
} from '@/shared/sample/sampleWeek';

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
