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
    { case: 'a session of nobody', session: () => session({ kind: 'none', canAdmin: false }) },
    { case: 'a refused session', session: () => refuse(401, 'This browser is not enrolled.') },
  ])('says it is not set up and how to set it up, given $case', async ({ session: answer }) => {
    server();
    stubApi({ 'GET /session': answer });
    open('/today');
    expect(
      await screen.findByRole('heading', { name: 'This screen is not set up yet' }),
    ).toBeVisible();
    expect(
      screen.getByText('A parent makes an enroll link for it. Open the link on this screen.'),
    ).toBeVisible();
  });

  it('still opens the enroll link', async () => {
    const { sent } = server();
    open(`/enroll#${TOKEN}`);
    await waitFor(() => {
      expect(sent).toEqual([TOKEN]);
    });
  });
});
