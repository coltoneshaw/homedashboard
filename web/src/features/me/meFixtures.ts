/**
Sample content for the draft person dashboard. It is replaced by the Today
and Calendar endpoints.
*/

const at = (hour: number, minute = 0) => hour * 60 + minute;

/**
One thing in a person's day. Times are minutes after midnight.
*/
export interface DayEvent {
  id: string;
  title: string;
  start: number;
  /**
  Left out for something with no length worth showing, such as bedtime.
  */
  end?: number;
}

/**
What time the sample day is at: 10:05 in the morning, the same as Today.
*/
export const sampleNowMinutes = at(10, 5);

/**
The sample day, in words.
*/
export const sampleDate = 'Monday, December 14';

/**
Each person's day and whether they get the kid version of the dashboard.
*/
export const samplePersonDays: readonly {
  id: number;
  isKid: boolean;
  events: readonly DayEvent[];
}[] = [
  {
    id: 1,
    isKid: false,
    events: [
      { id: 'c-gym', title: 'Gym', start: at(6, 30), end: at(7, 15) },
      { id: 'c-pickup', title: 'School pickup', start: at(15), end: at(15, 30) },
      { id: 'c-dinner', title: 'Dinner, chicken fajitas', start: at(18) },
      { id: 'c-bulls', title: 'Bulls game', start: at(19), end: at(21, 30) },
    ],
  },
  {
    id: 2,
    isKid: false,
    events: [
      { id: 'h-dropoff', title: 'School drop-off', start: at(7, 45), end: at(8, 15) },
      { id: 'h-run', title: 'Run, 3 miles', start: at(12), end: at(12, 45) },
      { id: 'h-cook', title: 'Cook fajitas', start: at(17, 30), end: at(18) },
      { id: 'h-dinner', title: 'Dinner, chicken fajitas', start: at(18) },
    ],
  },
  {
    id: 3,
    isKid: true,
    events: [
      { id: 'p-school', title: 'School', start: at(8), end: at(15) },
      { id: 'p-bjj', title: 'BJJ', start: at(17), end: at(17, 30) },
      { id: 'p-dinner', title: 'Dinner, chicken fajitas', start: at(18) },
      { id: 'p-bed', title: 'Bedtime', start: at(19, 30) },
    ],
  },
  {
    id: 4,
    isKid: true,
    events: [
      { id: 'w-school', title: 'School', start: at(8), end: at(15) },
      { id: 'w-bjj', title: 'BJJ', start: at(17), end: at(17, 30) },
      { id: 'w-dinner', title: 'Dinner, chicken fajitas', start: at(18) },
      { id: 'w-bed', title: 'Bedtime', start: at(19) },
    ],
  },
];
