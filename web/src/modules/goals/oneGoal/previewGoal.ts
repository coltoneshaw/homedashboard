import { addDays, shortDay } from '@/lib/dates';
import type { GoalDetail, GoalMark, GoalPoint } from '@/lib/wire';

/**
Made-up content for the gallery: a running habit, never the family's own.
*/
const outcomes: GoalMark['outcome'][] = [
  'hit',
  'hit',
  'missed',
  'hit',
  'hit',
  'hit',
  'hit',
  'missed',
  'hit',
  'hit',
  'hit',
  'hit',
];

const marks: GoalMark[] = outcomes.map((outcome, index) => {
  const from = addDays('2026-12-14', (index - outcomes.length) * 7);
  const to = addDays(from, 6);
  return { from, to, outcome, label: `${shortDay(from)} to ${shortDay(to)}` };
});

const points: GoalPoint[] = Array.from({ length: 12 }, (_, index) => ({
  on: `2026-${String(index + 1).padStart(2, '0')}-15`,
  valueMilli: (index + 1) * 12_000 + index * 600,
  dueMilli: (index + 1) * 11_000,
}));

/**
A goal with every part a one-goal tile reads.
*/
export const previewGoal: GoalDetail = {
  id: 0,
  seriesId: 0,
  containerId: 0,
  createdAt: '2027-01-01T00:00:00Z',
  containerPath: [
    { id: 0, name: 'Our year' },
    { id: 1, name: 'Physical' },
  ],
  title: 'This goal',
  shortTitle: 'Goal',
  typeKey: 'goal',
  shape: 'total',
  frame: 'repeating',
  rhythm: 'week',
  period: 'week',
  isStepsOrdered: true,
  unit: { kind: 'count', label: 'runs', decimals: 0, stepMilli: 1000 },
  audience: 'people',
  tracking: 'each',
  ownerIds: [],
  supportIds: [],
  state: 'active',
  startOn: '2026-01-05',
  isCatchUp: false,
  drawings: ['marks'],
  can: { canManage: false, canLogByHand: false, canSwitchToHand: false, canSkip: false },
  why: 'Why it matters, in your words',
  people: [],
  skips: [],
  steps: [
    { id: 1, title: 'Balance bike round the garden', sortOrder: 1, isGate: false, isDone: true },
    { id: 2, title: 'Glide with feet up', sortOrder: 2, isGate: false, isDone: true },
    { id: 3, title: 'Pedal on the grass', sortOrder: 3, isGate: false, isDone: false },
    { id: 4, title: 'Start off alone', sortOrder: 4, isGate: false, isDone: false },
  ],
  tracks: [
    {
      trackId: 0,
      health: 'on_track',
      healthLabel: 'On track',
      tone: 'good',
      standing: '2 of 3 runs',
      standingInWords: '',
      hasReachedTarget: false,
      streak: { count: 4, best: 9, label: '4 week streak' },
      record: { marks },
      running: {
        from: '2026-12-14',
        to: '2026-12-20',
        doneMilli: 2000,
        ofMilli: 3000,
        isMet: false,
        label: '2 of 3 runs this week',
        labelInWords: '',
      },
      pace: {
        text: 'What it asks, in words',
        textInWords: '',
        short: '3 a week',
        shareMilli: 3000,
        dueMilli: 152_000,
        shortBy: 0,
      },
      cells: [],
      series: points,
      amounts: { currentMilli: 154_000 },
      lastLabel: 'Today, 7:10',
      can: { canLog: false, logPersonIds: [] },
    },
  ],
};
