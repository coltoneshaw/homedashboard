import { defineSheet, defineWidget, fieldSettings, noSettings } from '@/shared/board';
import { DAY, FULL, MONTH, TIMER, WEEK } from './calendarBoardIds';
import {
  CalendarSheet,
  DayPreview,
  DayTile,
  MonthPreview,
  MonthTile,
  WeekPreview,
  WeekTile,
} from './CalendarTiles';
import { TimerPreview, TimerTile } from './TimerTile';
import type { DaySettings } from './CalendarTiles';

const noEvents = { 'GET /calendar/events': () => ({ events: [] }) };

export const dayWidget = defineWidget({
  id: DAY,
  name: "Everyone's day",
  sizes: ['2x3', '2x2', '1x3', '3x3'],
  ...fieldSettings<DaySettings>({
    defaults: { people: [] },
    fields: [
      {
        kind: 'people',
        key: 'people',
        label: 'Whose day',
        description: 'Nobody picked shows everyone.',
      },
    ],
  }),
  Preview: DayPreview,
  emptyState: noEvents,
  Component: DayTile,
});

export const weekWidget = defineWidget({
  id: WEEK,
  name: 'This week',
  sizes: ['4x1', '3x1', '6x1', '2x1'],
  parse: noSettings,
  Preview: WeekPreview,
  emptyState: noEvents,
  Component: WeekTile,
});

export const monthWidget = defineWidget({
  id: MONTH,
  name: 'This month',
  sizes: ['4x2', '3x2', '6x2', '4x3'],
  parse: noSettings,
  Preview: MonthPreview,
  emptyState: noEvents,
  Component: MonthTile,
});

export const calendarSheet = defineSheet({ id: FULL, Component: CalendarSheet });

export const timerWidget = defineWidget({
  id: TIMER,
  name: 'Timer',
  sizes: ['3x2'],
  parse: noSettings,
  Preview: TimerPreview,
  Component: TimerTile,
});
