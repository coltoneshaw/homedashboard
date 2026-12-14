import type { RouteObject } from 'react-router';

/**
This feature's pages inside the wall. The export name is fixed: the router imports it.
*/
export const goalsWallRoutes: RouteObject[] = [
  {
    path: 'goals',
    lazy: async () => {
      const page = await import('./GoalsPage');
      return { Component: page.GoalsPage };
    },
  },
  {
    path: 'goals/new',
    lazy: async () => {
      const page = await import('./NewGoalPage');
      return { Component: page.NewGoalPage };
    },
  },
  {
    path: 'goals/:goalId',
    lazy: async () => {
      const page = await import('./GoalPage');
      return { Component: page.GoalPage };
    },
  },
];

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const goalsAdminRoutes: RouteObject[] = [
  {
    path: 'goals',
    lazy: async () => {
      const page = await import('./GoalsAdminPage');
      return { Component: page.GoalsAdminPage };
    },
  },
];
