import { type RouteObject, createBrowserRouter } from 'react-router';
import { calendarAdminRoutes, calendarWallRoutes } from '@/features/calendar/routes';
import { choresAdminRoutes } from '@/features/chores/routes';
import { devicesAdminRoutes } from '@/features/devices/routes';
import { goalsAdminRoutes, goalsWallRoutes } from '@/features/goals/routes';
import { meRoutes } from '@/features/me/routes';
import { mealsAdminRoutes, mealsWallRoutes } from '@/features/meals/routes';
import { integrationsAdminRoutes, notConnectedWallRoutes } from '@/features/notConnected/routes';
import { peopleAdminRoutes } from '@/features/people/routes';
import { resetWallRoutes } from '@/features/reset/routes';
import { rewardsAdminRoutes, rewardsWallRoutes } from '@/features/rewards/routes';
import { setupRoutes } from '@/features/setup/routes';
import { tasksAdminRoutes } from '@/features/tasks/routes';
import { themesAdminRoutes } from '@/features/themes/routes';
import { todayRoutes } from '@/features/today/routes';
import { webhooksAdminRoutes } from '@/features/webhooks/routes';
import { yearAdminRoutes, yearWallRoutes } from '@/features/year/routes';
import { AdminHome } from './AdminHome';
import { AdminLayout } from './AdminLayout';
import { NotFound } from './NotFound';
import { RouteError } from './RouteError';
import { RouteLoading } from './RouteLoading';
import { WallLayout } from './WallLayout';

/**
Every address the app answers, composed from the fixed lists each feature
exports. This file is complete: a feature changes its own `routes.ts`, never
this one. Every page is loaded on demand.
*/
export const routes: RouteObject[] = [
  {
    ErrorBoundary: RouteError,
    HydrateFallback: RouteLoading,
    children: [
      ...setupRoutes,
      {
        path: '/',
        Component: WallLayout,
        children: [
          ...todayRoutes,
          ...meRoutes,
          ...calendarWallRoutes,
          ...rewardsWallRoutes,
          ...mealsWallRoutes,
          ...goalsWallRoutes,
          ...yearWallRoutes,
          ...resetWallRoutes,
          ...notConnectedWallRoutes,
        ],
      },
      {
        path: '/admin',
        Component: AdminLayout,
        children: [
          { index: true, Component: AdminHome },
          ...peopleAdminRoutes,
          ...devicesAdminRoutes,
          ...choresAdminRoutes,
          ...tasksAdminRoutes,
          ...rewardsAdminRoutes,
          ...themesAdminRoutes,
          ...calendarAdminRoutes,
          ...webhooksAdminRoutes,
          ...mealsAdminRoutes,
          ...goalsAdminRoutes,
          ...yearAdminRoutes,
          ...integrationsAdminRoutes,
        ],
      },
      { path: '*', Component: NotFound },
    ],
  },
];

/**
The router for the real page. Made on demand, not at import, so loading this
module (a test does) does not start reading the address bar.
*/
export function createRouter() {
  return createBrowserRouter(routes);
}
