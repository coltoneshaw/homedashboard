/**
What the server answers when no goal is running.
*/
export const noGoals = {
  'GET /goals': () => ({
    goals: [],
    isMoreForParents: false,
    rollup: {
      counts: { onTrack: 0, push: 0, behind: 0, over: 0, none: 0 },
      worst: 'none' as const,
      label: '',
      tone: 'quiet' as const,
      parts: [],
      goalsOpen: 0,
      goalsDone: 0,
    },
  }),
};
