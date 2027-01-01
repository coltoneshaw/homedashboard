import type { Goal, GoalTrack } from '@/lib/wire';

/**
A made-up track for the gallery, never the family's own: on track with nothing drawn, changed by what is given.
*/
export function previewTrackOf(overrides: Partial<GoalTrack>): GoalTrack {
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

/**
A made-up goal for the gallery, never the family's own: a family count for the year with one track, changed by what is given.
*/
export function previewGoalOf(overrides: Partial<Goal> & Pick<Goal, 'id' | 'title'>): Goal {
  return {
    seriesId: overrides.id,
    containerId: 0,
    createdAt: '2027-01-01T00:00:00Z',
    containerPath: [],
    shortTitle: overrides.title,
    isUnderPlus: false,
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
    tracks: [previewTrackOf({ trackId: overrides.id })],
    drawings: [],
    can: { canManage: false, canLogByHand: false, canSwitchToHand: false, canSkip: false },
    ...overrides,
  };
}

export const previewTrack: GoalTrack = previewTrackOf({
  fraction: 0.6,
  dueFraction: 0.5,
  standing: '12 of 20 books',
  amounts: { currentMilli: 12_000, targetMilli: 20_000, beside: 'of 20 books' },
});

export const previewGoal: Goal = previewGoalOf({
  id: 0,
  containerPath: [{ id: 0, name: 'Learning' }],
  title: 'Read 20 books',
  shortTitle: 'Books',
  unit: { kind: 'count', label: 'books', decimals: 0, stepMilli: 1000 },
  startOn: '',
  tracks: [previewTrack],
  drawings: ['boxes', 'bar'],
});
