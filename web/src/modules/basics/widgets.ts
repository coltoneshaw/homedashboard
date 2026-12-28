import type { OutputAsk } from '@/lib/wire';
import { defineWidget, fieldSettings } from '@/shared/board';
import { everySize } from '@/shared/ds';
import { ClockPreview, ClockTile } from './ClockTile';
import type { ClockSettings } from './ClockTile';
import { NewsPreview, NewsTile } from './NewsTile';
import { newsSources } from './newsSources';
import type { NewsSettings } from './NewsTile';
import { StocksPreview, StocksTile } from './StocksTile';
import type { StocksSettings } from './StocksTile';
import { DaySquaresPreview, DaySquaresTile } from './DaySquaresTile';
import type { DaySquaresSettings } from './DaySquaresTile';
import { CountdownTile, NoteTile, NumberTile, ProgressTile } from './BasicTiles';
import type {
  CountdownSettings,
  NoteSettings,
  NumberSettings,
  ProgressSettings,
} from './BasicTiles';

/**
True while a tile is typed in by hand: what a linked tile does not ask.
*/
const isTypedIn = (settings: { follow: string | OutputAsk }) => settings.follow === '';

// A note, a countdown, a number, day squares and progress are tiles a parent
// fills in: each can go on any board as many times as they like, and what it
// says is kept with the tile. The clock, the news and stocks go on once.

export const noteWidget = defineWidget({
  id: 'basics.note',
  name: 'A note',
  sizes: everySize('2x1'),
  isRepeatable: true,
  ...fieldSettings<NoteSettings>({
    defaults: { title: 'Note', words: '', emphasis: 'normal' },
    fields: [
      { kind: 'text', key: 'title', label: 'Title', isRequired: true },
      { kind: 'textarea', key: 'words', label: 'Words', description: 'One line for each thought.' },
      {
        kind: 'select',
        key: 'emphasis',
        label: 'How much it stands out',
        options: [
          { value: 'normal', label: 'Like the others' },
          { value: 'lead', label: 'The one loud tile' },
          { value: 'quiet', label: 'In the background' },
        ],
      },
    ],
  }),
  preview: {
    title: 'Remember',
    words: 'Swimming bags by the door.\nGran comes on Sunday.',
    emphasis: 'normal',
  },
  Component: NoteTile,
});

export const countdownWidget = defineWidget({
  id: 'basics.countdown',
  name: 'A countdown',
  sizes: everySize('2x1'),
  isRepeatable: true,
  ...fieldSettings<CountdownSettings>({
    defaults: { title: 'the big day', day: '' },
    fields: [
      {
        kind: 'text',
        key: 'title',
        label: 'What it counts down to',
        description: 'Read after "until": until the camping trip.',
        isRequired: true,
      },
      {
        kind: 'text',
        key: 'day',
        label: 'The day',
        description: 'Year, month and day, as 2027-06-14.',
        isRequired: true,
        pattern: /^\d{4}-\d{2}-\d{2}$/,
        patternError: 'Write the day as 2027-06-14',
      },
    ],
  }),
  preview: { title: 'the camping trip', day: '2027-06-14' },
  Component: CountdownTile,
});

const numberSettings = fieldSettings<NumberSettings>({
  defaults: { title: '', follow: '', value: 0, caption: '' },
  fields: [
    {
      kind: 'text',
      key: 'title',
      label: 'Title',
      description: 'Left empty, a linked tile is named after what it is linked to.',
    },
    {
      kind: 'follow',
      key: 'follow',
      label: 'Linked to',
      description: 'A number another page keeps. Linked, the tile follows it by itself.',
    },
    {
      kind: 'number',
      key: 'value',
      label: 'The number',
      min: -99_999,
      max: 999_999,
      isShown: isTypedIn,
    },
    { kind: 'text', key: 'caption', label: 'What it is a number of', isShown: isTypedIn },
  ],
});

/**
A linked tile saved with the title "Number" has no title of its own: that was
the old prefilled default, so it takes its number's name.
*/
function parseNumber(raw: unknown): NumberSettings {
  const settings = numberSettings.parse(raw);
  return settings.follow !== '' && settings.title === 'Number'
    ? { ...settings, title: '' }
    : settings;
}

export const numberWidget = defineWidget({
  id: 'basics.number',
  name: 'A number',
  sizes: everySize('1x1'),
  isRepeatable: true,
  ...numberSettings,
  parse: parseNumber,
  preview: { title: 'Books', follow: '', value: 12, caption: 'read this year' },
  Component: NumberTile,
});

export const daySquaresWidget = defineWidget({
  id: 'basics.daySquares',
  name: 'Day squares',
  sizes: everySize('1x1'),
  isRepeatable: true,
  ...fieldSettings<DaySquaresSettings>({
    defaults: { title: '', follow: '' },
    fields: [
      {
        kind: 'text',
        key: 'title',
        label: 'Title',
        description: 'Left empty, the tile is named after what it is linked to.',
      },
      {
        kind: 'follow',
        key: 'follow',
        label: 'Linked to',
        description: 'A number another page keeps, a day at a time.',
        isByDay: true,
      },
    ],
  }),
  preview: { title: 'Workouts', follow: '' },
  Preview: DaySquaresPreview,
  Component: DaySquaresTile,
});

export const progressWidget = defineWidget({
  id: 'basics.progress',
  name: 'Progress',
  sizes: everySize('1x1'),
  isRepeatable: true,
  ...fieldSettings<ProgressSettings>({
    defaults: { title: 'Progress', follow: '', done: 0, of: 10, drawing: 'ring' },
    fields: [
      {
        kind: 'text',
        key: 'title',
        label: 'Title',
        description: 'Left empty, a linked tile is named after what it is linked to.',
      },
      {
        kind: 'follow',
        key: 'follow',
        label: 'Linked to',
        description: 'A number another page keeps. Linked, the tile follows it by itself.',
        units: ['percent'],
      },
      {
        kind: 'number',
        key: 'done',
        label: 'Done so far',
        min: 0,
        max: 999_999,
        isShown: isTypedIn,
      },
      { kind: 'number', key: 'of', label: 'Out of', min: 1, max: 999_999, isShown: isTypedIn },
      {
        kind: 'select',
        key: 'drawing',
        label: 'Drawn as',
        options: [
          { value: 'ring', label: 'A ring' },
          { value: 'number', label: 'A number' },
        ],
      },
    ],
  }),
  preview: { title: 'Swimming lessons', follow: '', done: 6, of: 10, drawing: 'ring' },
  Component: ProgressTile,
});

export const clockWidget = defineWidget({
  id: 'basics.clock',
  name: 'Clock',
  sizes: ['2x1', '1x1', '1x2', '2x2', '3x2', '4x1'],
  ...fieldSettings<ClockSettings>({
    defaults: { hours: '12', showSeconds: false, showDate: true },
    fields: [
      {
        kind: 'select',
        key: 'hours',
        label: 'Hours',
        options: [
          { value: '12', label: '12 hour (7:42 am)' },
          { value: '24', label: '24 hour (07:42)' },
        ],
      },
      { kind: 'switch', key: 'showDate', label: 'Show the day and date' },
      {
        kind: 'switch',
        key: 'showSeconds',
        label: 'Show seconds',
        description: 'Only when the tile is two across or wider.',
      },
    ],
  }),
  emptyState: { 'GET /sun': () => ({ configured: false, sunrise: '', sunset: '' }) },
  Preview: ClockPreview,
  Component: ClockTile,
});

export const newsWidget = defineWidget({
  id: 'basics.news',
  name: 'News headlines',
  sizes: ['2x1', '1x1', '1x2', '2x2', '3x2', '4x1'],
  ...fieldSettings<NewsSettings>({
    defaults: { source: '', count: 5, showAge: true },
    fields: [
      {
        kind: 'select',
        key: 'source',
        label: 'Which source',
        options: newsSources.map(({ value, label }) => ({ value, label })),
      },
      { kind: 'number', key: 'count', label: 'Most headlines to show', min: 1, max: 6 },
      { kind: 'switch', key: 'showAge', label: 'Show how old each one is' },
    ],
  }),
  emptyState: {
    'GET /news/headlines': () => ({ connected: false, source: '', headlines: [], stale: false }),
  },
  Preview: NewsPreview,
  Component: NewsTile,
});

// Stocks top out at 3 across by 2 down (the design handover), so no 4x1.
export const stocksWidget = defineWidget({
  id: 'basics.stocks',
  name: 'Stock prices',
  sizes: ['2x1', '1x1', '1x2', '2x2', '3x2'],
  ...fieldSettings<StocksSettings>({
    defaults: { symbols: 'AAPL\nMSFT\nVTI\nNVDA', showPrice: true },
    fields: [
      {
        kind: 'textarea',
        key: 'symbols',
        label: 'Which symbols',
        description: 'One on each line, up to six.',
        isRequired: true,
      },
      {
        kind: 'switch',
        key: 'showPrice',
        label: 'Show the price',
        description: 'Only when the tile is two across or wider.',
      },
    ],
  }),
  emptyState: { 'GET /stocks/quotes': () => ({ connected: false, quotes: [], stale: false }) },
  Preview: StocksPreview,
  Component: StocksTile,
});
