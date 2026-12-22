/**
What GET /chores answers when the household has no jobs and nobody to rank, for a tile's empty state.
*/
export const noChores = {
  'GET /chores': () => ({
    date: '2026-12-14',
    weekStart: '2026-12-14',
    weekEnd: '2026-12-20',
    monthStart: '2026-12-01',
    family: { doneSoFar: 0, dueSoFar: 0, starsThisWeek: 0, starsLastWeek: 0 },
    people: [],
    grabs: [],
    days: [],
    isMoreForParents: false,
  }),
};
