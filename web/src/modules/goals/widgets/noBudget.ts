/**
What the budget answers when it has nothing: a goal that follows a limit asks for it.
*/
export const noBudget = {
  'GET /money/budget': () => ({
    month: '2026-12-01',
    day: 1,
    days: 31,
    gone: 3,
    categories: [],
    groups: [],
    spending: [],
    savings: [],
    went: [],
    goals: [],
    biggestDays: [],
    isMoreForParents: false,
  }),
};
