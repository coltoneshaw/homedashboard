import type { RouteObject } from 'react-router';

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const peopleAdminRoutes: RouteObject[] = [
  {
    path: 'people',
    lazy: async () => {
      const page = await import('./PeopleAdminPage');
      return { Component: page.PeopleAdminPage };
    },
  },
];
