import type { RouteObject } from 'react-router';

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const choresAdminRoutes: RouteObject[] = [
  {
    path: 'chores',
    lazy: async () => {
      const page = await import('./ChoresAdminPage');
      return { Component: page.ChoresAdminPage };
    },
  },
];
