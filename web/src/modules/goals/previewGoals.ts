import type { Goal, GoalList, GoalTrack } from '@/lib/wire';
import type { FamilyPerson } from '@/shared/board';
import { personColours } from '@/shared/ds';

/**
Made-up goals for the gallery: never the family's own.
*/
function track(overrides: Partial<GoalTrack>): GoalTrack {
  return {
    trackId: 0,
    health: 'on_track',
    healthLabel: 'On track',
    tone: 'good',
    standing: '',
    standingInWords: '',
    hasReachedTarget: false,
    cells: [],
    series: [],
    can: { canLog: false, logPersonIds: [] },
    ...overrides,
  };
}

function goal(overrides: Partial<Goal> & Pick<Goal, 'id' | 'title'>): Goal {
  return {
    seriesId: overrides.id,
    containerId: 0,
    createdAt: '2027-01-01T00:00:00Z',
    containerPath: [],
    shortTitle: overrides.title,
    typeKey: 'count',
    shape: 'total',
    frame: 'year',
    isStepsOrdered: false,
    unit: { kind: 'count', label: '', decimals: 0, stepMilli: 1000 },
    audience: 'household',
    tracking: 'shared',
    ownerIds: [],
    supportIds: [],
    state: 'active',
    startOn: '2026-01-01',
    isCatchUp: false,
    tracks: [track({ trackId: overrides.id })],
    drawings: [],
    can: { canManage: false, canLogByHand: false, canSwitchToHand: false, canSkip: false },
    ...overrides,
  };
}

/**
A few goals in every standing, with streaks and dates.
*/
const previewGoals: readonly Goal[] = [
  goal({
    id: 1,
    title: 'Date night: plan one',
    tracks: [
      track({
        trackId: 1,
        health: 'behind',
        healthLabel: 'Behind',
        tone: 'attention',
        standing: '6 weeks without one',
        streak: { count: 5, best: 8, label: '5 month streak' },
      }),
    ],
  }),
  goal({
    id: 2,
    title: 'Run 3 a week',
    shortTitle: 'Run',
    audience: 'people',
    ownerIds: [1],
    dueOn: '2027-03-14',
    daysLeft: 82,
    tracks: [
      track({
        trackId: 2,
        streak: { count: 4, best: 9, label: '4 week streak' },
        ask: {
          text: '1 more run by Sunday',
          textInWords: '',
          short: '1 more run by Sunday',
          by: '2026-12-27',
          isTickable: false,
        },
      }),
    ],
  }),
  goal({
    id: 3,
    title: 'Yoga twice a week',
    shortTitle: 'Yoga',
    audience: 'people',
    ownerIds: [2],
    tracks: [
      track({
        trackId: 3,
        health: 'push',
        healthLabel: 'Needs a push',
        tone: 'attention',
        standing: '0 of 2 this week',
      }),
    ],
  }),
  goal({
    id: 4,
    title: 'Practice piano',
    shortTitle: 'Piano',
    audience: 'people',
    ownerIds: [3],
    dueOn: '2026-12-31',
    daysLeft: 9,
    tracks: [track({ trackId: 4, streak: { count: 12, best: 12, label: '12 day streak' } })],
  }),
];

/**
The list those goals make, with a roll-up that counts them.
*/
export const previewList: GoalList = {
  goals: [...previewGoals],
  isMoreForParents: false,
  rollup: {
    counts: { onTrack: 2, push: 1, behind: 1, over: 0, none: 0 },
    worst: 'behind',
    label: '',
    tone: 'attention',
    parts: [],
    goalsOpen: 4,
    goalsDone: 0,
    paused: 0,
    gone: 0,
    byGoal: { paused: 0, gone: 0, done: 0, over: 0, behind: 0, push: 0, onTrack: 4, none: 0 },
  },
};

/**
Made-up people for the gallery, so a drawing needs no server.
*/
export const previewPeople: readonly FamilyPerson[] = [
  { id: 1, name: 'Alex', color: personColours[0].value, isKid: false, hasPin: true, left: 0 },
  { id: 2, name: 'Jo', color: personColours[1].value, isKid: false, hasPin: true, left: 0 },
  { id: 3, name: 'Fi', color: personColours[2].value, isKid: true, hasPin: false, left: 0 },
];
