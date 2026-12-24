import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { qk } from '@/lib/queryKeys';
import { samplePeople } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { board, health, moduleList, personList, session } from '@/test/wireFixtures';
import { App } from './App';

const notEnrolled = () => refuse(401, 'This browser is not enrolled.');

/**
A browser nobody has enrolled, whose GET /session is held until it is told
`notEnrolled`. Every other read is refused as the server refuses it.
*/
function unclaimed() {
  let answer: ((response: Response) => void) | undefined;
  // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
  const held = new Promise<Response>((resolve) => {
    answer = resolve;
  });
  stubApi({
    'GET /session': () => held,
    'GET /health': () => health({ version: 'v0.0.0' }),
    'GET /modules': notEnrolled,
    'GET /people': notEnrolled,
    'GET /themes': notEnrolled,
    'GET /notices': notEnrolled,
    'GET /boards/{key}': notEnrolled,
    'POST /session/claim': () => ({
      code: 'K7QM-3XPD',
      expiresAt: '2099-01-01T00:00:00Z',
      pollSeconds: 3,
    }),
    'GET /session/claim': () => ({ state: 'waiting', expiresAt: '2099-01-01T00:00:00Z' }),
  });
  return {
    notEnrolled: () => {
      answer?.(notEnrolled());
    },
  };
}

const names = new RegExp(String.raw`\b(${samplePeople.map((person) => person.name).join('|')})\b`);

describe('a browser before it knows who it is', () => {
  it.each(['/today', '/me/1', '/chores'])(
    'at %s draws the background only, then only the claim code',
    async (route) => {
      const server = unclaimed();
      renderUi(<App />, { route });
      // While the session is on its way: the background only. No tab, no
      // title, nobody named and no claim code guessed.
      expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
      expect(screen.queryByRole('link')).not.toBeInTheDocument();
      expect(screen.queryByRole('heading')).not.toBeInTheDocument();
      expect(document.body.textContent).not.toMatch(names);
      server.notEnrolled();
      expect(await screen.findByRole('heading', { name: 'K7QM' })).toBeVisible();
      expect(screen.queryByRole('navigation', { name: 'Screens' })).not.toBeInTheDocument();
      expect(document.body.textContent).not.toMatch(names);
    },
  );
});

describe('the app as main.tsx mounts it', () => {
  it('draws a busy main with no theme above it, then the claim code', async () => {
    const server = unclaimed();
    // No ThemedMantine and no registry from the test harness: only what main.tsx gives.
    render(
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <MemoryRouter initialEntries={['/today']}>
          <App />
        </MemoryRouter>
      </QueryClientProvider>,
    );
    expect(screen.getByRole('main', { name: 'Loading' })).toHaveAttribute('aria-busy', 'true');
    server.notEnrolled();
    expect(await screen.findByRole('heading', { name: 'K7QM' })).toBeVisible();
  });

  it('draws a busy main with no theme above it, then the wall for a signed-in screen', async () => {
    let answer: ((response: Response) => void) | undefined;
    // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
    const held = new Promise<Response>((resolve) => {
      answer = resolve;
    });
    stubApi({
      'GET /session': () => held,
      'GET /health': () => health({ version: 'v0.0.0' }),
      'GET /modules': () => moduleList(),
      'GET /people': () => personList(),
      'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
      'GET /notices': () => ({ notices: [] }),
      'GET /boards/{key}': () => board(),
      'GET /made-boards': () => ({ boards: [] }),
    });
    render(
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <MemoryRouter initialEntries={['/today']}>
          <App />
        </MemoryRouter>
      </QueryClientProvider>,
    );
    expect(screen.getByRole('main', { name: 'Loading' })).toHaveAttribute('aria-busy', 'true');
    answer?.(Response.json(session({ kind: 'device', canAdmin: false })));
    // The shell draws the page again once it knows the reader: wait for the dock that stays.
    await waitFor(() => {
      expect(screen.getByRole('navigation', { name: 'Screens' })).toBeVisible();
    });
  });
});

type Fault = 'hangs' | 'fails with a 500' | 'meets a network fault';

/**
A browser nobody has enrolled whose session read goes wrong as `fault` says
until it is told `heal`; then it is answered "not enrolled".
*/
function faulty(fault: Fault) {
  const server = { isHealed: false };
  stubApi({
    'GET /session': () => {
      if (server.isHealed) return notEnrolled();
      if (fault === 'hangs') return new Promise<never>(() => undefined);
      if (fault === 'fails with a 500') return refuse(500, 'Something went wrong.');
      return Promise.reject(new TypeError('Failed to fetch'));
    },
    'GET /health': () => health({ version: 'v0.0.0' }),
    'POST /session/claim': () => ({
      code: 'K7QM-3XPD',
      expiresAt: '2099-01-01T00:00:00Z',
      pollSeconds: 3,
    }),
    'GET /session/claim': () => ({ state: 'waiting', expiresAt: '2099-01-01T00:00:00Z' }),
  });
  return {
    heal: () => {
      server.isHealed = true;
    },
  };
}

function mountAsMain() {
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <MemoryRouter initialEntries={['/today']}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe('a session read that goes wrong, in the app as main.tsx mounts it', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it.each<{ fault: Fault; again: 'by itself' | 'with Try again' }>([
    { fault: 'hangs', again: 'by itself' },
    { fault: 'fails with a 500', again: 'by itself' },
    { fault: 'meets a network fault', again: 'by itself' },
    { fault: 'fails with a 500', again: 'with Try again' },
  ])('says so when it $fault, and asks again $again', async ({ fault, again }) => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const server = faulty(fault);
    mountAsMain();
    // A read that never answers is given up on after fifteen seconds.
    if (fault === 'hangs') await vi.advanceTimersByTimeAsync(15_000);
    expect(await screen.findByText('Could not reach the server')).toBeVisible();
    server.heal();
    if (again === 'by itself') await vi.advanceTimersByTimeAsync(30_000);
    else await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByRole('heading', { name: 'K7QM' })).toBeVisible();
    expect(screen.queryByText('Could not reach the server')).toBeNull();
  });

  it.each([
    { read: 'session', fault: '500' },
    { read: 'session', fault: 'network' },
    { read: 'modules', fault: '500' },
    { read: 'modules', fault: 'network' },
  ] as const)(
    'keeps a working wall when a later $read read fails ($fault)',
    async ({ read, fault }) => {
      const server = { isDown: false };
      const failed = () =>
        fault === '500'
          ? refuse(500, 'Something went wrong.')
          : Promise.reject(new TypeError('Failed to fetch'));
      stubApi({
        'GET /session': () =>
          read === 'session' && server.isDown
            ? failed()
            : session({ kind: 'device', canAdmin: false }),
        'GET /health': () => health({ version: 'v0.0.0' }),
        'GET /modules': () => (read === 'modules' && server.isDown ? failed() : moduleList()),
        'GET /people': () => personList(),
        'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
        'GET /notices': () => ({ notices: [] }),
        'GET /boards/{key}': () => board(),
        'GET /made-boards': () => ({ boards: [] }),
      });
      const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
      render(
        <QueryClientProvider client={client}>
          <MemoryRouter initialEntries={['/today']}>
            <App />
          </MemoryRouter>
        </QueryClientProvider>,
      );
      await waitFor(() => {
        expect(screen.getByRole('navigation', { name: 'Screens' })).toBeVisible();
      });
      server.isDown = true;
      const key = read === 'session' ? qk.session.all() : qk.modules.all();
      await client.refetchQueries({ queryKey: key });
      expect(client.getQueryState(key)?.status).toBe('error');
      expect(screen.getByRole('navigation', { name: 'Screens' })).toBeVisible();
      expect(screen.queryByText(/^Could not (reach the server|load the screens)$/)).toBeNull();
    },
  );
});
