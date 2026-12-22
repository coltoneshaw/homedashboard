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
import { WeatherPreview, WeatherTile } from './WeatherTile';
import type { WeatherSettings } from './WeatherTile';

// Their events are the seeded calendars' until a real Google account is connected.
const GOOGLE = ['google_calendar'] as const;

const noEvents = { 'GET /calendar/events': () => ({ events: [] }) };

export const dayWidget = defineWidget({
  id: DAY,
  sampleOf: GOOGLE,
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
  sampleOf: GOOGLE,
  name: 'This week',
  sizes: ['4x1', '3x1', '6x1', '2x1'],
  parse: noSettings,
  Preview: WeekPreview,
  emptyState: noEvents,
  Component: WeekTile,
});

export const monthWidget = defineWidget({
  id: MONTH,
  sampleOf: GOOGLE,
  name: 'This month',
  sizes: ['4x2', '3x2', '6x2', '4x3'],
  parse: noSettings,
  Preview: MonthPreview,
  emptyState: noEvents,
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
  Component: WeatherTile,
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
