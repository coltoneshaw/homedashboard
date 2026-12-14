import type { RouteObject } from 'react-router';

/**
This feature's pages inside the wall. The export name is fixed: the router imports it.
*/
export const resetWallRoutes: RouteObject[] = [
  {
    path: 'goals/reset',
    lazy: async () => {
      const page = await import('./ResetPage');
      return { Component: page.ResetPage };
    },
  },
];
