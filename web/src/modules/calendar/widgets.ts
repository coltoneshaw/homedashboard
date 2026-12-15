import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import { DAY, FULL, MONTH, WEEK } from './calendarBoardIds';
import { CalendarSheet, DayTile, MonthTile, WeekTile } from './CalendarTiles';

export const dayWidget = defineWidget({
  id: DAY,
  name: "Everyone's day",
  sizes: ['2x3', '2x2', '1x3', '3x3'],
  parse: noSettings,
  Component: DayTile,
});

export const weekWidget = defineWidget({
  id: WEEK,
  name: 'This week',
  sizes: ['4x1', '3x1', '6x1', '2x1'],
  parse: noSettings,
  Component: WeekTile,
});

export const monthWidget = defineWidget({
  id: MONTH,
  name: 'This month',
  sizes: ['4x2', '3x2', '6x2', '4x3'],
  parse: noSettings,
  Component: MonthTile,
});

export const calendarSheet = defineSheet({ id: FULL, Component: CalendarSheet });
