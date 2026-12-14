import type { RouteObject } from 'react-router';

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const tasksAdminRoutes: RouteObject[] = [
  {
    path: 'tasks',
    lazy: async () => {
      const page = await import('./TasksAdminPage');
      return { Component: page.TasksAdminPage };
    },
  },
];
