import { sampleLadder, sampleWeekMarks, sampleYearMarks } from '@/shared/sample/sampleWeek';
import type { TileSize } from '@/shared/ds';
import type { GoalDisplay, GoalProgress, GoalStatusName } from './parts/goalProgress';

/**
The family's 2027 plan as the Goals screens start with it. The word, the
pillars, the rhythm and the dates come from the family's Annual Book; the
goals are the candidates from it, still a draft until the planning retreat
agrees them. Progress numbers are sample values. All of it is replaced by
the Goals endpoints.
*/

export const pillars = ['Financial', 'Physical', 'Relational'] as const;

/**
The year the goals hang from: its word, what it means and how the family decides.
*/
export const sampleYear = {
  year: '2027',
  word: 'Intentional',
  name: 'The year of intentional living',
  statement:
    'In 2027, we choose to live with purpose. We will be deliberate with our money, our health, our time and our relationships. We will focus on consistent progress, not perfection.',
  question: 'Does this choice move us toward the kind of family we want to be?',
  decide: [
    'Count the money, time and energy cost.',
    'Everyone gets a voice. Nobody is handed a goal.',
    'Leave room for rest, fun and the unexpected.',
  ],
  pillars: [
    {
      name: 'Financial',
      meaning:
        'Build security, reduce debt, grow savings, protect our family, and spend in line with our values.',
    },
    {
      name: 'Physical',
      meaning: 'Move regularly, eat well, recover, and make outdoor activity part of family life.',
    },
    {
      name: 'Relational',
      meaning:
        'Be present, strengthen our marriage, raise confident and independent children, and share experiences.',
    },
  ],
  rhythm: [
    { name: 'Weekly reset', detail: 'Sunday · 15 to 20 minutes', next: 'Dec 20' },
    { name: 'Monthly check-in', detail: 'Money and family', next: 'January' },
    { name: 'Quarterly review', detail: 'Adjust, celebrate, defer', next: 'March' },
  ],
  retreat: { done: 0, sessions: 6, next: 'Annual vision · 45 minutes · not scheduled' },
  dates: [
    { when: 'March', what: 'Half marathon' },
    { when: 'May 15', what: "A friend's wedding" },
    { when: 'Jun 19 to 26', what: 'Beach week' },
    { when: 'Oct 1 to 3', what: 'Camping trip' },
  ],
} as const;

/**
A goal as the Goals screen keeps it.
*/
export interface Goal {
  id: string;
  title: string;
  pillar: string;
  /**
  Empty for a goal the whole family shares.
  */
  ownerIds: readonly number[];
  status: GoalStatusName;
  progress: GoalProgress;
  /**
  The shape its tile starts with on a board. Left out, the shape its kind suggests.
  */
  shape?: TileSize;
  /**
  How the family chose to draw it. Left out, it gets the usual drawing for its kind.
  */
  display?: GoalDisplay;
  /**
  Starts on the main goals page. After that the page's own layout decides.
  Every goal still shows on its owner's page.
  */
  isOnHome?: boolean;
  /**
  The overarching goal it sits under.
  */
  parentId?: string;
  /**
  How far along it was month by month, 0 to 100, oldest first. Never amounts.
  */
  history?: readonly { label: string; value: number }[];
  /**
  Something on the dashboard this goal follows (a metric some module offers). A goal that
  follows takes its number, its status and its history from there, so the
  ones written here are only where it starts if the link is taken away.
  */
  linkId?: string;
  /**
  Kept behind the parent PIN: counted on the wall, never drawn there.
  */
  isParentsOnly?: boolean;
  why?: string;
  due?: string;
  log: readonly { id: string; when: string; text: string }[];
}

const fridays = [
  { label: '4', state: 'done' },
  { label: '11', state: 'done' },
  { label: '18', state: 'now' },
  { label: '25', state: 'open' },
] as const;

const saturdays = [
  { label: '5', state: 'done' },
  { label: '12', state: 'missed' },
  { label: '19', state: 'now' },
  { label: '26', state: 'open' },
] as const;

const bikeSteps = [
  { label: 'Balance', height: 1, state: 'done' },
  { label: 'Gliding', height: 2, state: 'now' },
  { label: 'Pedals', height: 3, state: 'open' },
  { label: 'No help', height: 4, state: 'open' },
] as const;

const estateSteps = [
  { label: 'Lawyer', height: 1, state: 'now' },
  { label: 'Wills', height: 2, state: 'open' },
  { label: 'Guardians', height: 3, state: 'open' },
  { label: 'Signed', height: 4, state: 'open' },
] as const;

const months = ['J', 'F', 'M', 'A', 'M', 'J', 'J', 'A', 'S', 'O', 'N', 'D'];
const monthsWith = (happened: readonly number[]) =>
  months.map((label, index) => {
    if (index === 11) return { label, state: 'now' as const };
    return { label, state: happened.includes(index) ? ('done' as const) : ('missed' as const) };
  });

export const sampleGoals: readonly Goal[] = [
  {
    id: 'g-financial',
    title: 'Financial health',
    pillar: 'Financial',
    ownerIds: [],
    isOnHome: true,
    status: 'on-track',
    progress: { kind: 'group', parts: [] },
    why: 'Build security, reduce debt, grow savings, protect our family, and spend in line with our values.',
    log: [],
  },
  {
    id: 'g-physical',
    title: 'Physical health',
    pillar: 'Physical',
    ownerIds: [],
    isOnHome: true,
    status: 'on-track',
    progress: { kind: 'group', parts: [] },
    why: 'Move regularly, eat well, recover, and make outdoor activity part of family life.',
    log: [],
  },
  {
    id: 'g-relational',
    title: 'Relational health',
    pillar: 'Relational',
    ownerIds: [],
    isOnHome: true,
    status: 'on-track',
    progress: { kind: 'group', parts: [] },
    why: 'Be present, strengthen our marriage, raise confident and independent children, and share experiences.',
    log: [],
  },
  {
    id: 'g-adventures',
    parentId: 'g-relational',
    isOnHome: true,
    title: '12 family adventures',
    shape: '2x1',
    pillar: 'Relational',
    ownerIds: [],
    status: 'push',
    progress: { kind: 'number', value: 0, target: 12, unit: 'adventures' },
    due: 'One a month',
    why: 'Starts in January. Pick the first one at the reset.',
    log: [],
  },
  {
    id: 'g-fun',
    parentId: 'g-relational',
    isOnHome: true,
    title: 'Friday family fun night',
    pillar: 'Relational',
    ownerIds: [],
    status: 'on-track',
    progress: { kind: 'rhythm', marks: fridays },
    why: 'Fun night and the chore reward, every Friday.',
    log: [{ id: 'l-fun-1', when: 'Last Friday', text: 'Board games' }],
  },
  {
    id: 'g-outdoors',
    parentId: 'g-physical',
    isOnHome: true,
    title: 'Saturday outdoors',
    pillar: 'Physical',
    ownerIds: [],
    status: 'push',
    progress: { kind: 'rhythm', marks: saturdays },
    log: [{ id: 'l-out-1', when: 'December 5', text: 'Sledding hill' }],
  },
  {
    id: 'g-christmas',
    isOnHome: true,
    title: 'Christmas',
    pillar: 'Relational',
    ownerIds: [],
    status: 'on-track',
    progress: { kind: 'countdown', count: 11, unit: 'sleeps', until: 'until Christmas' },
    due: 'Friday, December 25',
    log: [],
  },
  {
    id: 'g-camp',
    parentId: 'g-financial',
    isOnHome: true,
    display: 'trend',
    title: 'Summer camp fund',
    shape: '2x1',
    pillar: 'Financial',
    ownerIds: [],
    status: 'behind',
    progress: {
      kind: 'number',
      value: 42,
      target: 100,
      unit: 'percent',
      isPercentOnly: true,
      pace: 48,
    },
    due: 'By July',
    why: 'Both boys at camp. A little behind the pace to match last year.',
    history: [
      { label: 'Mar', value: 4 },
      { label: 'Apr', value: 9 },
      { label: 'May', value: 15 },
      { label: 'Jun', value: 20 },
      { label: 'Jul', value: 24 },
      { label: 'Aug', value: 29 },
      { label: 'Sep', value: 33 },
      { label: 'Oct', value: 36 },
      { label: 'Nov', value: 39 },
      { label: 'Dec', value: 42 },
    ],
    log: [],
  },
  {
    id: 'g-date',
    parentId: 'g-relational',
    isOnHome: true,
    title: 'Date night, once a month',
    pillar: 'Relational',
    ownerIds: [1, 2],
    status: 'behind',
    progress: { kind: 'time', marks: sampleYearMarks, weeksSince: 8 },
    why: 'The money is set aside. The night is not being picked.',
    log: [{ id: 'l-date-1', when: 'October 17', text: 'Dinner out' }],
  },
  {
    id: 'g-eating',
    parentId: 'g-financial',
    isOnHome: true,
    title: 'Eating out',
    pillar: 'Financial',
    ownerIds: [1, 2],
    status: 'behind',
    progress: { kind: 'limit', used: 100, pace: 45 },
    why: 'Under the limit 1 month of 12 this year. Is the limit right?',
    log: [],
  },
  {
    id: 'g-debt',
    parentId: 'g-financial',
    isOnHome: true,
    display: 'ring',
    title: 'Pay down debt',
    pillar: 'Financial',
    ownerIds: [1, 2],
    status: 'on-track',
    progress: {
      kind: 'number',
      value: 18,
      target: 100,
      unit: 'percent',
      isPercentOnly: true,
      pace: 15,
    },
    history: [
      { label: 'Jan', value: 0 },
      { label: 'Feb', value: 2 },
      { label: 'Mar', value: 4 },
      { label: 'Apr', value: 6 },
      { label: 'May', value: 8 },
      { label: 'Jun', value: 10 },
      { label: 'Jul', value: 11 },
      { label: 'Aug', value: 13 },
      { label: 'Sep', value: 15 },
      { label: 'Oct', value: 16 },
      { label: 'Nov', value: 17 },
      { label: 'Dec', value: 18 },
    ],
    log: [],
  },
  {
    id: 'g-reserve',
    parentId: 'g-financial',
    isOnHome: true,
    display: 'ring',
    title: 'Build the reserve',
    pillar: 'Financial',
    ownerIds: [1, 2],
    status: 'push',
    progress: {
      kind: 'number',
      value: 55,
      target: 100,
      unit: 'percent',
      isPercentOnly: true,
      pace: 60,
    },
    history: [
      { label: 'Jan', value: 30 },
      { label: 'Feb', value: 32 },
      { label: 'Mar', value: 35 },
      { label: 'Apr', value: 38 },
      { label: 'May', value: 40 },
      { label: 'Jun', value: 44 },
      { label: 'Jul', value: 46 },
      { label: 'Aug', value: 48 },
      { label: 'Sep', value: 50 },
      { label: 'Oct', value: 52 },
      { label: 'Nov', value: 54 },
      { label: 'Dec', value: 55 },
    ],
    log: [],
  },
  {
    id: 'g-estate',
    parentId: 'g-financial',
    title: 'Estate plan',
    pillar: 'Financial',
    ownerIds: [1, 2],
    isParentsOnly: true,
    status: 'on-track',
    progress: { kind: 'plan', steps: estateSteps },
    due: 'By the end of March',
    log: [],
  },
  {
    id: 'g-move',
    parentId: 'g-physical',
    title: 'Move 3 times a week',
    pillar: 'Physical',
    ownerIds: [1],
    status: 'push',
    progress: { kind: 'rhythm', marks: sampleWeekMarks },
    log: [{ id: 'l-move-1', when: 'Wednesday', text: 'Lifted' }],
  },
  {
    id: 'g-half',
    parentId: 'g-physical',
    title: 'Half marathon in March',
    pillar: 'Physical',
    ownerIds: [2],
    status: 'push',
    progress: { kind: 'plan', steps: sampleLadder },
    due: 'March',
    why: 'Week 2 of 13. Three runs a week, the long one on Saturday.',
    log: [{ id: 'l-half-1', when: 'Last week', text: 'Finished 3 mi' }],
  },
  {
    id: 'g-books',
    parentId: 'g-relational',
    title: 'Read 20 books',
    pillar: 'Relational',
    ownerIds: [3],
    status: 'on-track',
    progress: { kind: 'number', value: 12, target: 20, unit: 'books' },
    log: [{ id: 'l-books-1', when: 'Saturday', text: 'Logged one of the books' }],
  },
  {
    id: 'g-bjj',
    parentId: 'g-physical',
    title: 'BJJ, twice a week',
    pillar: 'Physical',
    ownerIds: [3],
    status: 'on-track',
    progress: {
      kind: 'rhythm',
      marks: [
        { label: 'Mon', state: 'now' },
        { label: 'Wed', state: 'open' },
      ],
    },
    why: 'Monday and Wednesday at 5:00.',
    log: [],
  },
  {
    id: 'g-fi-time',
    parentId: 'g-relational',
    title: 'One-on-one time',
    pillar: 'Relational',
    ownerIds: [3],
    status: 'push',
    progress: { kind: 'time', marks: monthsWith([0, 2, 3, 5, 8, 9]), weeksSince: 5 },
    why: 'Once a month with each parent.',
    log: [],
  },
  {
    id: 'g-bike',
    parentId: 'g-physical',
    title: 'Ride a bike without help',
    pillar: 'Physical',
    ownerIds: [4],
    status: 'on-track',
    progress: { kind: 'plan', steps: bikeSteps },
    log: [{ id: 'l-bike-1', when: 'Last month', text: 'Finished Balance' }],
  },
  {
    id: 'g-wren-time',
    parentId: 'g-relational',
    title: 'One-on-one time',
    pillar: 'Relational',
    ownerIds: [4],
    status: 'on-track',
    progress: {
      kind: 'time',
      marks: monthsWith([0, 1, 3, 4, 6, 7, 9, 10]),
      weeksSince: 3,
      planned: 'Saturday',
    },
    why: 'Once a month with each parent.',
    log: [],
  },
];
