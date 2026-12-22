/**
Sample content for the kids' Money mockup. Invented, never the family's.
Nothing here is an amount: a kid sees percentages, bars and words only.
*/

export interface KidMoney {
  kidId: number;
  goal: {
    name: string;
    /**
    How far toward the target, 0 to 100.
    */
    percent: number;
    /**
    Where on pace would be today, 0 to 100.
    */
    pace: number;
    words: string;
    /**
    When it is done at this pace, as a month.
    */
    doneBy: string;
    /**
    How far along at the end of each month.
    */
    climb: readonly { label: string; value: number }[];
    /**
    Months in a row something went in, and the last six months as added or not.
    */
    streak: number;
    lastSix: readonly boolean[];
  };
  spending: {
    /**
    How much of this month's spending money is left, 0 to 100.
    */
    left: number;
    words: string;
    buysThisWeek: number;
    /**
    How many buys on each day this week, Monday first; no amounts.
    */
    buysByDay: readonly number[];
    /**
    How much was left over at the end of each month, 0 to 100.
    */
    keptByMonth: readonly { label: string; value: number }[];
  };
}

export const kidsMoney: readonly KidMoney[] = [
  {
    kidId: 3,
    goal: {
      name: 'My new bike',
      percent: 80,
      pace: 70,
      words: 'Ahead of plan',
      doneBy: 'Feb',
      climb: [
        { label: 'Jul', value: 20 },
        { label: 'Aug', value: 34 },
        { label: 'Sep', value: 46 },
        { label: 'Oct', value: 58 },
        { label: 'Nov', value: 70 },
        { label: 'Dec', value: 80 },
      ],
      streak: 5,
      lastSix: [false, true, true, true, true, true],
    },
    spending: {
      left: 55,
      words: 'Room to spare',
      buysThisWeek: 2,
      buysByDay: [1, 0, 1, 0, 0, 0, 0],
      keptByMonth: [
        { label: 'Jul', value: 10 },
        { label: 'Aug', value: 0 },
        { label: 'Sep', value: 25 },
        { label: 'Oct', value: 30 },
        { label: 'Nov', value: 40 },
      ],
    },
  },
  {
    kidId: 4,
    goal: {
      name: 'My camp',
      percent: 18,
      pace: 25,
      words: 'A little behind',
      doneBy: 'Jul',
      climb: [
        { label: 'Jul', value: 0 },
        { label: 'Aug', value: 0 },
        { label: 'Sep', value: 4 },
        { label: 'Oct', value: 9 },
        { label: 'Nov', value: 14 },
        { label: 'Dec', value: 18 },
      ],
      streak: 3,
      lastSix: [false, false, false, true, true, true],
    },
    spending: {
      left: 12,
      words: 'Nearly gone',
      buysThisWeek: 4,
      buysByDay: [1, 1, 0, 2, 0, 0, 0],
      keptByMonth: [
        { label: 'Jul', value: 0 },
        { label: 'Aug', value: 5 },
        { label: 'Sep', value: 0 },
        { label: 'Oct', value: 15 },
        { label: 'Nov', value: 8 },
      ],
    },
  },
];

/**
Goals the whole family shares. Every kid sees these.
*/
export const familyGoals = [
  { id: 'holiday', name: 'Summer holiday', percent: 62, words: 'On track' },
  { id: 'trampoline', name: 'Trampoline', percent: 35, words: 'Getting there' },
  { id: 'movie', name: 'Movie nights', percent: 90, words: 'Almost there' },
] as const;

/**
How much of December has gone, and how many days are left.
*/
export const monthGone = 65;
export const daysLeft = 11;

/**
The days of the week, Monday first, for the buys tile.
*/
export const weekDays = ['M', 'T', 'W', 'T', 'F', 'S', 'S'] as const;
