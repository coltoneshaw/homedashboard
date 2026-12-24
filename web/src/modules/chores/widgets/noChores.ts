/**
What the chores board answers when a tile is drawn with nothing behind it.
*/
export const noChores = {
  'GET /chores': () => ({
    date: '2026-01-05',
    weekStart: '2026-01-05',
    weekEnd: '2026-01-11',
    monthStart: '2026-01-01',
    family: { doneSoFar: 0, dueSoFar: 0, starsThisWeek: 0, starsLastWeek: 0 },
    people: [],
    grabs: [],
    days: [],
    isMoreForParents: false,
    defaultStars: 1,
  }),
};
