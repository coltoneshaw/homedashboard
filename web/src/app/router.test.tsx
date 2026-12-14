import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MantineProvider } from '@mantine/core';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider, createMemoryRouter } from 'react-router';
import { describe, expect, it } from 'vitest';
import type { Session } from '@/lib/wire';
import { adminNav } from '@/shared/layout/adminNav';
import { SessionProvider } from '@/shared/session/SessionProvider';
import { adminTheme } from '@/shared/theme/adminTheme';
import { json, stubApi } from '@/test/renderUi';
import { setStubSession } from '@/test/stubSession';
import { apiTokenList, deviceList, health, personDetailList, settings } from '@/test/wireFixtures';
import { routes } from './router';

const PARENT: Partial<Session> = { kind: 'pin', personId: 1, role: 'parent', canAdmin: true };

/**
The real route table and layouts at an address, as a given session.
*/
function renderApp(path: string, session: Partial<Session> = {}) {
  stubApi({
    'GET /api/v1/health': () => json(health()),
    // What Foundation's own admin pages ask for.
    'GET /api/v1/people/details': () => json(personDetailList()),
    'GET /api/v1/devices': () => json(deviceList()),
    'GET /api/v1/tokens': () => json(apiTokenList()),
    'GET /api/v1/settings': () => json(settings()),
  });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  render(
    <QueryClientProvider client={client}>
      <MantineProvider theme={adminTheme} env="test">
        <SessionProvider initial={setStubSession(session)}>
          <RouterProvider router={router} />
        </SessionProvider>
      </MantineProvider>
    </QueryClientProvider>,
  );
  return router;
}

describe('wall routes', () => {
  it.each([
    ['/', 'Today', 'Today'],
    ['/calendar', 'Calendar', 'Calendar'],
    ['/chores', 'Chores and rewards', 'Chores'],
    ['/meals', 'Meals', 'Meals'],
    ['/meals/recipes/7', 'Recipe', 'Meals'],
    ['/goals', 'Our goals', 'Goals'],
    ['/goals/new', 'New goal', 'Goals'],
    ['/goals/12', 'Goal', 'Goals'],
    ['/goals/year', 'Our year', 'Goals'],
    ['/house', 'House', 'House'],
    ['/movies', 'Movies', 'Movies'],
    ['/money', 'Money', 'Money'],
  ])('%s shows %s inside the wall, with %s lit in the dock', async (path, name, dockItem) => {
    renderApp(path);
    expect(await screen.findByRole('heading', { level: 1, name })).toBeInTheDocument();
    expect(screen.getByRole('main')).toHaveTextContent('Not built yet');

    const dock = screen.getByRole('navigation', { name: 'Wall' });
    const lit = within(dock)
      .getAllByRole('link')
      .filter((link) => link.getAttribute('aria-current') === 'page');
    expect(lit.map((link) => link.textContent)).toEqual([dockItem]);
    expect(await within(dock).findByRole('link', { name: 'Philip, 7 left' })).toBeInTheDocument();
  });

  it.each([
    ['/me/3', 'My day'],
    ['/goals/reset', 'Sunday reset'],
  ])('%s shows %s with nothing lit in the dock', async (path, name) => {
    renderApp(path);
    expect(await screen.findByRole('heading', { level: 1, name })).toBeInTheDocument();
    const dock = screen.getByRole('navigation', { name: 'Wall' });
    for (const link of within(dock).getAllByRole('link')) {
      expect(link).not.toHaveAttribute('aria-current');
    }
  });

  it('moves between screens from the dock', async () => {
    renderApp('/');
    await screen.findByRole('heading', { level: 1, name: 'Today' });
    await userEvent.click(screen.getByRole('link', { name: 'Meals' }));
    expect(await screen.findByRole('heading', { level: 1, name: 'Meals' })).toBeInTheDocument();
  });

  it('says Talk to me is not connected yet', async () => {
    renderApp('/');
    await screen.findByRole('heading', { level: 1, name: 'Today' });
    await userEvent.click(screen.getByRole('button', { name: 'Talk to me' }));
    const dialog = await screen.findByRole('dialog', { name: 'Talk to me' });
    expect(dialog).toHaveTextContent('Talking to the dashboard is not connected yet.');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Close' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('shows how to set the screen up to a browser that is not enrolled', async () => {
    renderApp('/goals', { authenticated: false, kind: 'none' });
    expect(
      await screen.findByRole('heading', { level: 1, name: 'This screen is not set up' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
  });
});

describe('admin routes', () => {
  it('sends /admin to People', async () => {
    const router = renderApp('/admin', PARENT);
    expect(await screen.findByRole('heading', { level: 2, name: 'People' })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/admin/people');
    expect(await screen.findByRole('row', { name: /Colton/ })).toBeInTheDocument();
  });

  it('shows the screens, the service tokens and the household settings under Devices', async () => {
    renderApp('/admin/devices', PARENT);
    expect(await screen.findByRole('row', { name: /Living room wall/ })).toBeInTheDocument();
    expect(await screen.findByRole('row', { name: /Home Assistant/ })).toBeInTheDocument();
    expect(await screen.findByRole('combobox', { name: /^Timezone/ })).toHaveValue(
      'America/Chicago',
    );
  });

  it.each([
    ['/admin/people', 'People'],
    ['/admin/devices', 'Devices and settings'],
    ['/admin/chores', 'Chores'],
    ['/admin/tasks', 'Tasks'],
    ['/admin/rewards', 'Rewards'],
    ['/admin/themes', 'Themes'],
    ['/admin/calendar', 'Calendar'],
    ['/admin/webhooks', 'Webhooks'],
    ['/admin/meals', 'Meals'],
    ['/admin/goals', 'Goals'],
    ['/admin/year', 'Our year'],
    ['/admin/integrations', 'Integrations'],
  ])('%s shows %s to a parent, in plain Admin', async (path, name) => {
    renderApp(path, PARENT);
    expect(await screen.findByRole('heading', { level: 2, name })).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 1, name: 'Admin' })).toBeInTheDocument();
    // Plain Mantine: no wall root, no dock.
    expect(document.querySelector('[data-wall]')).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name })).toHaveAttribute('aria-current', 'page');
    expect(await screen.findByText('API ok')).toBeInTheDocument();
  });

  it('has a navigation link for every admin page, and the way back to the wall', async () => {
    renderApp('/admin/people', PARENT);
    await screen.findByRole('heading', { level: 2, name: 'People' });
    for (const item of adminNav) {
      expect(screen.getByRole('link', { name: item.label })).toHaveAttribute('href', item.to);
    }
    expect(screen.getByRole('link', { name: 'Back to the wall' })).toHaveAttribute('href', '/');
  });

  it('asks a bare device for a parent PIN before showing anything', async () => {
    renderApp('/admin/people');
    const dialog = await screen.findByRole('dialog', { name: 'Parents only' });
    expect(await within(dialog).findByText('Who is unlocking?')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { level: 2, name: 'People' })).not.toBeInTheDocument();
  });

  it('lets an SSO parent straight in', async () => {
    renderApp('/admin/goals', { kind: 'sso', personId: 2, role: 'parent', canAdmin: true });
    expect(await screen.findByRole('heading', { level: 2, name: 'Goals' })).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('shows how to set the screen up to a browser that is not enrolled', async () => {
    renderApp('/admin/people', { authenticated: false, kind: 'none' });
    expect(
      await screen.findByRole('heading', { level: 1, name: 'This screen is not set up' }),
    ).toBeInTheDocument();
  });
});

describe('routes outside both layouts', () => {
  it('/enroll is the enrolment page, even for a browser that is not enrolled', async () => {
    // No code after a # here, so it says so instead of asking the server.
    renderApp('/enroll', { authenticated: false, kind: 'none' });
    expect(
      await screen.findByRole('heading', { name: 'This link is not complete' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
  });

  it.each(['/nowhere', '/me', '/admin/nowhere/else'])('%s is not found', async (path) => {
    renderApp(path, PARENT);
    expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to the wall' })).toHaveAttribute('href', '/');
  });
});
