import { samplePeople } from '@/shared/ds';

/**
Sample content more than one module draws while the screens are drafts:
the family's week, its weather and a few marks. Real content comes from the API.
*/

const [colton, haley, philip, winston] = samplePeople;
const at = (hour: number, minute = 0) => hour * 60 + minute;

export const sampleTimeline = [
  {
    ...colton,
    summary: 'Home today',
    events: [
      { id: 'pickup', title: 'Pickup', start: at(15), end: at(15, 30) },
      { id: 'bulls', title: 'Bulls', start: at(19), end: at(21, 30) },
    ],
  },
  {
    ...haley,
    summary: 'Run day',
    events: [
      { id: 'dropoff', title: 'Drop-off', start: at(7, 45), end: at(8, 15) },
      { id: 'run', title: 'Run, 3 miles', start: at(12), end: at(12, 45) },
      { id: 'cook', title: 'Cook fajitas', start: at(17, 30), end: at(18) },
    ],
  },
  {
    ...philip,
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
    ...winston,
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

const kids = [philip.color, winston.color] as const;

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
      { id: 'crock', text: 'Start crock pot 9:00', colors: [colton.color] },
      { id: 'appt', text: 'Appointment 4:30', colors: [philip.color] },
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
    lines: [{ id: 'buns', text: 'Buy buns', colors: [colton.color] }],
    dinner: { title: 'Burgers with the Garcias', tag: 'Buy buns', isAhead: true },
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

export const sampleMonthEvents = [
  { id: 'm-bjj', title: 'BJJ', date: '2026-12-14', color: philip.color },
  { id: 'm-away', title: 'Colton away', date: '2026-12-16', color: colton.color },
  { id: 'm-bjj2', title: 'BJJ', date: '2026-12-16', color: winston.color },
  { id: 'm-choir', title: 'Choir', date: '2026-12-16', color: haley.color },
  { id: 'm-fun', title: 'Family fun night', date: '2026-12-18' },
  { id: 'm-fishes', title: 'Seven Fishes', date: '2026-12-23' },
  { id: 'm-christmas', title: 'Christmas', date: '2026-12-25' },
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
  philip.color,
  philip.color,
  winston.color,
  haley.color,
  colton.color,
  winston.color,
  philip.color,
  haley.color,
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
  { id: 'away', title: 'Colton away', color: colton.color, from: '2026-12-16', to: '2026-12-17' },
  {
    id: 'garcias',
    title: 'Garcias staying',
    color: haley.color,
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
