/**
What the goals routes answer when the household has none, for a tile's empty state.
*/
export const noGoals = {
  'GET /goals': () => ({
    goals: [],
    rollup: {
      counts: { onTrack: 0, push: 0, behind: 0, over: 0, none: 0 },
      worst: 'none' as const,
      label: '',
      tone: 'quiet' as const,
      parts: [],
      goalsOpen: 0,
      goalsDone: 0,
      paused: 0,
      gone: 0,
      byGoal: { paused: 0, gone: 0, done: 0, over: 0, behind: 0, push: 0, onTrack: 0, none: 0 },
    },
    isMoreForParents: false,
  }),
};

/**
What the entries route answers when nothing was logged.
*/
export const noEntries = {
  'GET /goal-entries': () => ({ entries: [], isMoreForParents: false }),
};
