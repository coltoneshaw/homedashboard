import type { RouteObject } from 'react-router';

/**
This feature's pages at the top level. The export name is fixed: the router imports it.
*/
export const setupRoutes: RouteObject[] = [
  {
    path: 'enroll',
    lazy: async () => {
      const page = await import('./EnrollPage');
      return { Component: page.EnrollPage };
    },
  },
];
