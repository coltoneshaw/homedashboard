/**
Sample content for the draft Money screen. It is replaced by the budget
(YNAB, later Actual) once that is connected. Nothing here is an amount of
money, and nothing ever will be: a category is how much of its limit is
used, 0 to 100 and past it.
*/

/**
Where the month stands: the pace marker on every bar.
*/
export const sampleMonth = {
  name: 'December',
  day: 14,
  days: 31,
  /**
  How much of the month has gone, 0 to 100.
  */
  gone: 45,
} as const;

/**
One budget category, as a share of its limit.
*/
export interface BudgetCategory {
  id: string;
  name: string;
  /**
  Percent of the month's limit used. 100 or more is over.
  */
  used: number;
}

export const sampleCategories: readonly BudgetCategory[] = [
  { id: 'c-groceries', name: 'Groceries', used: 52 },
  { id: 'c-eating-out', name: 'Eating out', used: 100 },
  { id: 'c-gas', name: 'Gas and the car', used: 38 },
  { id: 'c-kids', name: 'Kids activities', used: 72 },
  { id: 'c-gifts', name: 'Gifts', used: 100 },
  { id: 'c-house', name: 'House and yard', used: 20 },
  { id: 'c-fun', name: 'Family fun', used: 44 },
  { id: 'c-clothes', name: 'Clothes', used: 61 },
];

/**
A pot the family is filling or a debt it is paying down, as a share of the way there.
*/
export interface Fund {
  id: string;
  name: string;
  /**
  How far along, 0 to 100.
  */
  saved: number;
  /**
  Where on-pace is today, 0 to 100.
  */
  pace: number;
  /**
  How far along at the end of each month, oldest first, ending this month.
  */
  byMonth: readonly number[];
}

export const sampleFunds: readonly Fund[] = [
  {
    id: 'f-camp',
    name: 'Summer camp savings',
    saved: 42,
    pace: 48,
    byMonth: [4, 9, 15, 20, 24, 29, 33, 36, 39, 42],
  },
  {
    id: 'f-debt',
    name: 'Debt paid down',
    saved: 18,
    pace: 15,
    byMonth: [0, 2, 4, 6, 8, 10, 11, 13, 15, 16, 17, 18],
  },
  {
    id: 'f-reserve',
    name: 'The reserve',
    saved: 55,
    pace: 60,
    byMonth: [30, 32, 35, 38, 40, 44, 46, 48, 50, 52, 54, 55],
  },
];

/**
Something somebody asked to buy, in words.
*/
export interface Approval {
  id: string;
  what: string;
  /**
  Who asked, a person id.
  */
  askerId: number;
  /**
  When they asked, or why.
  */
  detail: string;
}

export const sampleApprovals: readonly Approval[] = [
  { id: 'a-cleats', what: 'New soccer cleats for Philip', askerId: 3, detail: 'Asked on Saturday' },
  { id: 'a-lego', what: 'A Lego set with star money', askerId: 4, detail: 'Asked yesterday' },
  { id: 'a-tires', what: 'Winter tires for the van', askerId: 1, detail: 'Before the first snow' },
  { id: 'a-class', what: 'Spring swim lessons', askerId: 2, detail: 'Sign up closes Friday' },
];

/**
An approval that has an answer.
*/
export interface Decision extends Approval {
  answer: 'yes' | 'not-now';
}

export const sampleDecided: readonly Decision[] = [
  {
    id: 'a-tree',
    what: 'A real Christmas tree',
    askerId: 2,
    detail: 'Last week',
    answer: 'yes',
  },
  {
    id: 'a-tablet',
    what: 'A second tablet',
    askerId: 3,
    detail: 'Last week',
    answer: 'not-now',
  },
];

/**
The year, month by month, for the eating-out limit: done is a month under it.
*/
export const sampleEatingOutYear = [
  { label: 'J', state: 'done' },
  { label: 'F', state: 'done' },
  { label: 'M', state: 'missed' },
  { label: 'A', state: 'done' },
  { label: 'M', state: 'done' },
  { label: 'J', state: 'missed' },
  { label: 'J', state: 'missed' },
  { label: 'A', state: 'done' },
  { label: 'S', state: 'done' },
  { label: 'O', state: 'done' },
  { label: 'N', state: 'done' },
  { label: 'D', state: 'now' },
] as const;

export const sampleCheckIn = {
  when: 'Sunday, January 3',
  detail: 'After the boys are in bed. Look back at December, set January.',
} as const;
