import type { RouteObject } from 'react-router';

/**
This feature's pages inside the wall. The export name is fixed: the router imports it.
*/
export const calendarWallRoutes: RouteObject[] = [
  {
    path: 'calendar',
    lazy: async () => {
      const page = await import('./CalendarPage');
      return { Component: page.CalendarPage };
    },
  },
];

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const calendarAdminRoutes: RouteObject[] = [
  {
    path: 'calendar',
    lazy: async () => {
      const page = await import('./CalendarAdminPage');
      return { Component: page.CalendarAdminPage };
    },
  },
];
