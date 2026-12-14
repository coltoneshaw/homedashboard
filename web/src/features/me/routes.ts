import type { RouteObject } from 'react-router';

/**
This feature's pages inside the wall. The export name is fixed: the router imports it.
*/
export const meRoutes: RouteObject[] = [
  {
    path: 'me/:personId',
    lazy: async () => {
      const page = await import('./PersonPage');
      return { Component: page.PersonPage };
    },
  },
];
