import { addDays, dayOr } from '@/lib/dates';
import {
  defineSheet,
  defineWidget,
  fieldSettings,
  moduleSettingsQuery,
  noSettings,
  tileRead,
} from '@/shared/board';
import { DAY, FULL, MONTH, TIMER, WEEK, WEEK_FULL } from './calendarBoardIds';
import { monthWeeksAround, rollingOf } from './calendarViews';
import { eventsQuery } from './useCalendar';
import { weatherQuery } from './useWeather';
import { DayPreview, MonthPreview, WeekPreview } from './CalendarPreviews';
import { CalendarSheet, DayTile, MonthTile, WeekTile } from './CalendarTiles';
import { TimerPreview, TimerTile } from './TimerTile';
import { WeekSheet } from './WeekSheet';
import type { DaySettings } from './CalendarTiles';
import { WeatherPreview, WeatherTile } from './WeatherTile';
import type { WeatherSettings } from './WeatherTile';

const noEvents = { 'GET /calendar/events': () => ({ events: [] }) };

export const dayWidget = defineWidget({
  id: DAY,
  name: "Everyone's day",
  sizes: ['2x3', '2x2', '1x3', '3x3'],
  ...fieldSettings<DaySettings>({
    defaults: { people: [], day: '' },
    fields: [
      {
        kind: 'people',
        key: 'people',
        label: 'Whose day',
      },
      { kind: 'date', key: 'day', label: 'The day', description: 'Left empty, today.' },
    ],
  }),
  notices: ['calendar.leave'],
  Preview: DayPreview,
  emptyState: noEvents,
  reads: (settings, now) => {
    const day = dayOr(settings.day, now.today);
    return [tileRead(eventsQuery(day, day))];
  },
  Component: DayTile,
});

export const weekWidget = defineWidget({
  id: WEEK,
  name: 'This week',
  sizes: ['4x1', '3x1', '6x1', '2x1'],
  parse: noSettings,
  Preview: WeekPreview,
  emptyState: noEvents,
  reads: (_settings, now) => [tileRead(eventsQuery(now.today, addDays(now.today, 6)))],
  Component: WeekTile,
});

export const monthWidget = defineWidget({
  id: MONTH,
  name: 'This month',
  sizes: ['4x2', '3x2', '6x2', '4x3'],
  parse: noSettings,
  Preview: MonthPreview,
  emptyState: noEvents,
  // Whichever month a parent chose: both are asked, as the choice is a read too.
  reads: (_settings, now) => {
    const month = monthWeeksAround(now.today);
    const rolling = rollingOf(now.today, 0);
    return [
      tileRead(moduleSettingsQuery('calendar')),
      tileRead(eventsQuery(month.from, month.to)),
      tileRead(eventsQuery(rolling.from, rolling.to)),
    ];
  },
  Component: MonthTile,
});

export const weatherWidget = defineWidget({
  id: 'calendar.weather',
  name: 'Weather',
  sizes: ['2x1', '1x1', '1x2', '2x2', '3x2', '4x1'],
  ...fieldSettings<WeatherSettings>({
    defaults: { place: '', units: 'F', showForecast: true },
    fields: [
      {
        kind: 'text',
        key: 'place',
        label: 'Label',
        description: 'A name shown on the tile. The forecast is for the place set in Admin.',
      },
      {
        kind: 'select',
        key: 'units',
        label: 'Temperature',
        options: [
          { value: 'F', label: 'Fahrenheit' },
          { value: 'C', label: 'Celsius' },
        ],
      },
      { kind: 'switch', key: 'showForecast', label: 'Show the days after today' },
    ],
  }),
  emptyState: {
    'GET /weather': () => ({
      connected: false,
      observedAt: '',
      tempF: 0,
      feelsF: 0,
      sky: 'sun',
      summary: '',
      highF: 0,
      lowF: 0,
      windMph: 0,
      humidityPct: 0,
      rainPct: 0,
      hours: [],
      days: [],
    }),
  },
  Preview: WeatherPreview,
  reads: () => [tileRead(weatherQuery())],
  Component: WeatherTile,
});

export const calendarSheet = defineSheet({ id: FULL, Component: CalendarSheet });

export const weekSheet = defineSheet({ id: WEEK_FULL, Component: WeekSheet });

export const timerWidget = defineWidget({
  id: TIMER,
  name: 'Timer',
  sizes: ['3x2'],
  parse: noSettings,
  Preview: TimerPreview,
  Component: TimerTile,
});
