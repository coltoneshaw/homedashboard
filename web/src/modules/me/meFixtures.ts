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
Each person's day. Dinner is what the sample week has for today, or nothing
on a day it has none.
*/
export function samplePersonDaysFor(dinner: string | undefined): readonly {
  id: number;
  events: readonly DayEvent[];
}[] {
  const dinnerAt = (id: string): readonly DayEvent[] =>
    dinner === undefined
      ? []
      : [
          {
            id,
            title: `Dinner, ${dinner.charAt(0).toLowerCase()}${dinner.slice(1)}`,
            start: at(18),
          },
        ];
  return [
    {
      id: 1,
      events: [
        { id: 'c-gym', title: 'Gym', start: at(6, 30), end: at(7, 15) },
        { id: 'c-pickup', title: 'School pickup', start: at(15), end: at(15, 30) },
        ...dinnerAt('c-dinner'),
        { id: 'c-bulls', title: 'Bulls game', start: at(19), end: at(21, 30) },
      ],
    },
    {
      id: 2,
      events: [
        { id: 'h-dropoff', title: 'School drop-off', start: at(7, 45), end: at(8, 15) },
        { id: 'h-run', title: 'Run, 3 miles', start: at(12), end: at(12, 45) },
        { id: 'h-cook', title: 'Start dinner', start: at(17, 30), end: at(18) },
        ...dinnerAt('h-dinner'),
      ],
    },
    {
      id: 3,
      events: [
        { id: 'p-school', title: 'School', start: at(8), end: at(15) },
        { id: 'p-bjj', title: 'BJJ', start: at(17), end: at(17, 30) },
        ...dinnerAt('p-dinner'),
        { id: 'p-bed', title: 'Bedtime', start: at(19, 30) },
      ],
    },
    {
      id: 4,
      events: [
        { id: 'w-school', title: 'School', start: at(8), end: at(15) },
        { id: 'w-bjj', title: 'BJJ', start: at(17), end: at(17, 30) },
        ...dinnerAt('w-dinner'),
        { id: 'w-bed', title: 'Bedtime', start: at(19) },
      ],
    },
  ];
}
