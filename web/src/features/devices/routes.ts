import type { RouteObject } from 'react-router';

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const devicesAdminRoutes: RouteObject[] = [
  {
    path: 'devices',
    lazy: async () => {
      const page = await import('./DevicesAdminPage');
      return { Component: page.DevicesAdminPage };
    },
  },
];
