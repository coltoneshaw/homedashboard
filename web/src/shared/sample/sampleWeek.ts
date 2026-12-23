import { addDays, daysBetween, weekOf } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { samplePeople } from '@/shared/ds';

/**
Sample content more than one module draws while the screens are drafts:
the family's week, its weather and a few marks. Real content comes from the API.
*/

const [alex, jo, fi, wren] = samplePeople;
const at = (hour: number, minute = 0) => hour * 60 + minute;

export const sampleTimeline = [
  {
    ...alex,
    summary: 'Home today',
    events: [
      { id: 'pickup', title: 'Pickup', start: at(15), end: at(15, 30) },
      { id: 'game', title: 'Game', start: at(19), end: at(21, 30) },
    ],
  },
  {
    ...jo,
    summary: 'Run day',
    events: [
      { id: 'dropoff', title: 'Drop-off', start: at(7, 45), end: at(8, 15) },
      { id: 'run', title: 'Run, 3 miles', start: at(12), end: at(12, 45) },
      { id: 'cook', title: 'Start dinner', start: at(17, 30), end: at(18) },
    ],
  },
  {
    ...fi,
    summary: 'School, then BJJ',
    events: [
      {
        id: 'school',
        title: 'School',
        time: '8:00 to 3:00',
        start: at(8),
        end: at(15),
        isBackdrop: true,
      },
      { id: 'bjj', title: 'BJJ', start: at(17), end: at(17, 30) },
    ],
  },
  {
    ...wren,
    summary: 'School, then BJJ',
    events: [
      {
        id: 'school',
        title: 'School',
        time: '8:00 to 3:00',
        start: at(8),
        end: at(15),
        isBackdrop: true,
      },
      { id: 'bjj', title: 'BJJ', start: at(17), end: at(17, 30) },
    ],
  },
] as const;

/**
The sample content is written for one week, Monday the 14th. This moves a
day of it into the week that holds `today`, so a draft page shows this week.
*/
const WRITTEN_MONDAY = '2026-12-14';
export function inWeekOf(date: Day, today: Day): Day {
  const monday = weekOf(today)[0] ?? today;
  return addDays(date, daysBetween(WRITTEN_MONDAY, monday));
}

const kids = [fi.color, wren.color] as const;

export const sampleWeek = [
  {
    date: '2026-12-14',
    weekday: 'Mon',
    day: 14,
    isToday: true,
    lines: [{ id: 'bjj', text: 'BJJ 5:00', colors: kids }],
    dinner: { title: 'Chicken fajitas', tag: '30 minutes' },
  },
  {
    date: '2026-12-15',
    weekday: 'Tue',
    day: 15,
    lines: [
      { id: 'crock', text: 'Start crock pot 9:00', colors: [alex.color] },
      { id: 'appt', text: 'Appointment 4:30', colors: [fi.color] },
    ],
    dinner: { title: 'Crock pot pulled pork', tag: 'Start by 9 am', isAhead: true },
  },
  {
    date: '2026-12-16',
    weekday: 'Wed',
    day: 16,
    lines: [{ id: 'bjj', text: 'BJJ 5:00', colors: kids }],
    dinner: { title: 'Pasta bake', tag: '45 minutes' },
  },
  {
    date: '2026-12-17',
    weekday: 'Thu',
    day: 17,
    lines: [],
    dinner: { title: 'Leftovers', tag: 'Nothing to cook' },
  },
  {
    date: '2026-12-18',
    weekday: 'Fri',
    day: 18,
    lines: [
      { id: 'early', text: 'Early dismissal', colors: kids },
      { id: 'pizza', text: 'Order pizza 5:30', colors: [] },
      { id: 'fun', text: 'Family fun night', colors: [] },
    ],
    dinner: { title: 'Pizza and a movie', tag: 'Order by 5:30' },
  },
  {
    date: '2026-12-19',
    weekday: 'Sat',
    day: 19,
    lines: [{ id: 'buns', text: 'Buy buns', colors: [alex.color] }],
    dinner: { title: 'Burgers with friends', tag: 'Buy buns', isAhead: true },
  },
  {
    date: '2026-12-20',
    weekday: 'Sun',
    day: 20,
    lines: [
      { id: 'cookies', text: 'Cookies 12:00', colors: [] },
      { id: 'reset', text: 'Weekly reset', colors: [] },
    ],
  },
] as const;

/**
The sample week as the week that holds `today`, with today's day marked.
*/
export function sampleWeekFor(today: Day) {
  return sampleWeek.map((day) => {
    const date = inWeekOf(day.date, today);
    return { ...day, date, day: Number(date.slice(8)), isToday: date === today };
  });
}

export const sampleMonthEvents = [
  { id: 'm-bjj', text: 'BJJ', on: '2026-12-14', colors: [fi.color] },
  { id: 'm-away', text: 'Alex away', on: '2026-12-16', colors: [alex.color], kind: 'travel' },
  { id: 'm-bjj2', text: 'BJJ', on: '2026-12-16', colors: [wren.color] },
  { id: 'm-choir', text: 'Choir', on: '2026-12-16', colors: [jo.color] },
  { id: 'm-fun', text: 'Family fun night', on: '2026-12-18', colors: [] },
  { id: 'm-fishes', text: 'Seven Fishes', on: '2026-12-23', colors: [] },
  { id: 'm-christmas', text: 'Christmas', on: '2026-12-25', colors: [], kind: 'special' },
] as const;

export const sampleWeekMarks = [
  { label: 'M', state: 'done' },
  { label: 'T', state: 'missed' },
  { label: 'W', state: 'done' },
  { label: 'T', state: 'now' },
  { label: 'F', state: 'open' },
  { label: 'S', state: 'open' },
  { label: 'S', state: 'open' },
] as const;

export const sampleYearMarks = [
  { label: 'J', state: 'done' },
  { label: 'F', state: 'done' },
  { label: 'M', state: 'missed' },
  { label: 'A', state: 'missed' },
  { label: 'M', state: 'missed' },
  { label: 'J', state: 'missed' },
  { label: 'J', state: 'missed' },
  { label: 'A', state: 'missed' },
  { label: 'S', state: 'missed' },
  { label: 'O', state: 'done' },
  { label: 'N', state: 'missed' },
  { label: 'D', state: 'now' },
] as const;

export const sampleLadder = [
  { label: '3 mi', height: 3, state: 'done' },
  { label: '4 mi', height: 4, state: 'now' },
  { label: '5 mi', height: 5, state: 'open' },
  { label: '6 mi', height: 6, state: 'open' },
  { label: '8 mi', height: 8, state: 'open' },
  { label: '10 mi', height: 10, state: 'open' },
  { label: '13 mi', height: 13.1, state: 'open' },
] as const;

export const sampleStars = [
  fi.color,
  fi.color,
  wren.color,
  jo.color,
  alex.color,
  wren.color,
  fi.color,
  jo.color,
] as const;

export const sampleTodos = [
  { id: 'bed', title: 'Make my bed', isDone: true },
  { id: 'dogs', title: 'Feed the dogs', isDone: false },
  { id: 'table', title: 'Set the table', isDone: false },
] as const;

/**
Things that last whole days: drawn as a bar across the week.
*/
export const sampleSpans = [
  { id: 'away', title: 'Alex away', color: alex.color, from: '2026-12-16', to: '2026-12-17' },
  {
    id: 'friends-staying',
    title: 'Friends staying',
    color: jo.color,
    from: '2026-12-19',
    to: '2026-12-20',
  },
] as const;

export const sampleNow = {
  temperature: 34,
  sky: 'cloud',
  summary: 'Cloudy',
  note: 'Snow after 4',
} as const;

const forecast = [
  { sky: 'snow', high: 36, low: 22 },
  { sky: 'snow', high: 30, low: 18 },
  { sky: 'cloud', high: 33, low: 24 },
  { sky: 'sun', high: 38, low: 25 },
  { sky: 'sun', high: 41, low: 29 },
  { sky: 'rain', high: 44, low: 35 },
  { sky: 'cloud', high: 39, low: 28 },
] as const;

/**
The week with each day's forecast, for the weather-and-week panel.
*/
export const sampleAheadDays = sampleWeek.map((day, index) => ({
  date: day.date,
  weekday: day.weekday,
  day: day.day,
  isToday: index === 0,
  lines: day.lines,
  ...(forecast[index] && { weather: forecast[index] }),
}));
