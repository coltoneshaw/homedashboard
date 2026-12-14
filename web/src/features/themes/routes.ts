import type { RouteObject } from 'react-router';

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const themesAdminRoutes: RouteObject[] = [
  {
    path: 'themes',
    lazy: async () => {
      const page = await import('./ThemesAdminPage');
      return { Component: page.ThemesAdminPage };
    },
  },
];
