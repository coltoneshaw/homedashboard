import type { RouteObject } from 'react-router';

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const webhooksAdminRoutes: RouteObject[] = [
  {
    path: 'webhooks',
    lazy: async () => {
      const page = await import('./WebhooksAdminPage');
      return { Component: page.WebhooksAdminPage };
    },
  },
];
