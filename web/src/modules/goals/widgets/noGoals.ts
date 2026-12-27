/**
What the goals list answers when a tile is drawn with nothing behind it.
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
      byGoal: { paused: 0, done: 0, over: 0, behind: 0, push: 0, onTrack: 0, none: 0 },
    },
    isMoreForParents: false,
  }),
};
