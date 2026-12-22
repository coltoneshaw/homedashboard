import { screen, waitFor, within } from '@testing-library/react';
import { useLocation } from 'react-router';
import { beforeEach, describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { health, personList, session } from '@/test/wireFixtures';
import { App } from './App';

const TOKEN = 'inert-enroll-token';

/**
The address the app is at now, drawn so a test can read it.
*/
function Address() {
  const location = useLocation();
  return (
    <output aria-label="Address">{location.pathname + location.search + location.hash}</output>
  );
}

/**
A server that enrolls this browser for `TOKEN` and for nothing else, and
says who the screen is: nobody before, the wall after.
*/
function server() {
  let isEnrolled = false;
  const sent: string[] = [];
  stubApi({
    'GET /session': () =>
      isEnrolled
        ? session({ kind: 'device', canAdmin: false })
        : refuse(401, 'This browser is not enrolled.'),
    'POST /session/device': ({ body }) => {
      sent.push(body.token);
      if (body.token !== TOKEN) {
        return refuse(401, 'That link does not work any more. Ask a parent for a new one.');
      }
      isEnrolled = true;
      return undefined;
    },
    'GET /health': () => health({ version: 'v0.0.0' }),
    'GET /modules': () => ({ modules: [] }),
    'GET /people': () => personList(),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /boards/{key}': () => refuse(404, 'Nobody has arranged this board.'),
  });
  return { sent };
}

function open(route: string) {
  renderUi(
    <>
      <App />
      <Address />
    </>,
    { route },
  );
}

const address = () => screen.getByRole('status', { name: 'Address' });

describe('the enroll link', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('enrolls this browser and opens the wall, with the token gone from the address', async () => {
    const { sent } = server();
    open(`/enroll#${TOKEN}`);
    const dock = within(await screen.findByRole('navigation', { name: 'Screens' }));
    expect(dock.getByRole('link', { name: 'Today' })).toBeVisible();
    expect(address()).toHaveTextContent(/^\/today$/);
    expect(sent).toEqual([TOKEN]);
    expect(document.body.textContent).not.toContain(TOKEN);
  });

  it.each([
    { case: 'a token the server refuses', route: '/enroll#not-a-token', asked: 1 },
    { case: 'no token at all', route: '/enroll', asked: 0 },
    { case: 'an empty token', route: '/enroll#', asked: 0 },
  ])('says what to do with $case', async ({ route, asked }) => {
    const { sent } = server();
    open(route);
    expect(
      await screen.findByText('This link does not work. Ask a parent for a new link.'),
    ).toBeVisible();
    expect(address()).toHaveTextContent(/^\/enroll$/);
    expect(sent).toHaveLength(asked);
    expect(document.body.textContent).not.toContain('not-a-token');
  });

  it('shows the loading state while the server answers', async () => {
    server();
    open(`/enroll#${TOKEN}`);
    expect(screen.getByLabelText('Loading')).toBeVisible();
    await waitFor(() => {
      expect(address()).toHaveTextContent(/^\/today$/);
    });
  });
});

describe('the start', () => {
  it('opens the wall', async () => {
    server();
    open('/');
    await waitFor(() => {
      expect(address()).toHaveTextContent(/^\/today$/);
    });
  });

  it('keeps the status page at an address of its own', async () => {
    server();
    open('/status');
    expect(await screen.findByText('v0.0.0')).toBeVisible();
  });
});

describe('a screen that is not enrolled', () => {
  it.each([
    { case: 'a session of nobody', answer: () => session({ kind: 'none', authenticated: false }) },
    { case: 'a refused session', answer: () => refuse(401, 'This browser is not enrolled.') },
  ])('shows its code and nothing of the household, given $case', async ({ answer }) => {
    server();
    stubApi({
      'GET /session': answer,
      'POST /session/claim': () => ({
        code: 'K7QM-3XPD',
        expiresAt: '2099-01-01T00:00:00Z',
        pollSeconds: 3,
      }),
      'GET /session/claim': () => ({ state: 'waiting', expiresAt: '2099-01-01T00:00:00Z' }),
    });
    open('/today');
    expect(await screen.findByText('Add this screen')).toBeVisible();
    expect(screen.queryByRole('navigation', { name: 'Screens' })).not.toBeInTheDocument();
  });
});

const refused = () => refuse(401, 'This browser is not enrolled.');

describe('a browser with no device cookie', () => {
  it.each([
    { size: 'a phone', width: 390 },
    { size: 'a wall', width: 2560 },
  ])(
    'sees Add this screen on $size when every call but the claim is refused',
    async ({ width }) => {
      window.innerWidth = width;
      const refused = () => refuse(401, 'This browser is not enrolled.');
      stubApi({
        'GET /session': refused,
        'GET /modules': refused,
        'GET /people': refused,
        'GET /themes': refused,
        'GET /notices': refused,
        'GET /settings': refused,
        'GET /boards/{key}': refused,
        'POST /session/claim': () => ({
          code: 'K7QM-3XPD',
          expiresAt: '2099-01-01T00:00:00Z',
          pollSeconds: 3,
        }),
        'GET /session/claim': () => ({ state: 'waiting', expiresAt: '2099-01-01T00:00:00Z' }),
      });
      open('/');
      expect(await screen.findByText('Add this screen')).toBeVisible();
      expect(screen.getByRole('group', { name: 'Code K7QM 3XPD' })).toBeVisible();
    },
  );
});
