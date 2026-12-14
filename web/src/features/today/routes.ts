import type { RouteObject } from 'react-router';

/**
This feature's pages inside the wall. The export name is fixed: the router imports it.
*/
export const todayRoutes: RouteObject[] = [
  {
    index: true,
    lazy: async () => {
      const page = await import('./TodayPage');
      return { Component: page.TodayPage };
    },
  },
];
