import { MantineProvider } from '@mantine/core';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import type { ReactElement } from 'react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router';
import { vi } from 'vitest';
import type { Session } from '@/lib/wire';
import { WallCanvas } from '@/shared/layout/WallCanvas';
import type { WallMode } from '@/shared/layout/useWallMode';
import { ReadAloudProvider } from '@/shared/read/ReadAloudProvider';
import type { Speaker } from '@/shared/read/speech';
import { SessionProvider } from '@/shared/session/SessionProvider';
import { StepUpProvider } from '@/shared/session/StepUpProvider';
import { ThemeProvider } from '@/shared/theme/ThemeProvider';
import { adminTheme } from '@/shared/theme/adminTheme';
import { everydayTheme } from '@/shared/theme/presets';
import type { WallTheme } from '@/shared/theme/themeContext';
import { setStubSession, stubSession } from './stubSession';
import { personList } from './wireFixtures';

interface RenderOptions {
  /**
  The address the test starts at.
  */
  route?: string;
  /**
  The route pattern the component is mounted at ("/me/:personId"), so
  `useParams` works. Anywhere else the test navigates to shows as
  "Went to /that/address".
  */
  path?: string;
  /**
  `wall` (the default) wraps in the wall root; `admin` is plain Mantine.
  */
  theme?: 'wall' | 'admin';
  /**
  Changes to the stub session, which is an authenticated wall device.
  */
  session?: Partial<Session>;
  wallMode?: WallMode;
  /**
  The active theme; Everyday when left out.
  */
  wallTheme?: WallTheme;
  /**
  A voice for Read to me; the stubbed browser voice when left out.
  */
  speaker?: Speaker;
}

function WentTo() {
  const { pathname, search } = useLocation();
  return (
    <p>
      Went to {pathname}
      {search}
    </p>
  );
}

/**
Renders a component inside every provider the app has: a fresh query client
(no retries, so an error state renders at once), Mantine, a router, the stub
session, the theme, Read to me and the PIN pad host. Returns what
testing-library's `render` returns, plus the query client.
*/
export function renderUi(
  ui: ReactElement,
  {
    route = '/',
    path,
    theme = 'wall',
    session,
    wallMode = 'canvas',
    wallTheme = everydayTheme,
    speaker,
  }: RenderOptions = {},
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const initial = setStubSession(session);
  const page =
    path === undefined ? (
      ui
    ) : (
      <Routes>
        <Route path={path} element={ui} />
        <Route path="*" element={<WentTo />} />
      </Routes>
    );
  const result = render(
    <QueryClientProvider client={client}>
      <MantineProvider theme={adminTheme} env="test">
        <MemoryRouter initialEntries={[route]}>
          <SessionProvider initial={initial}>
            <ThemeProvider theme={wallTheme}>
              <ReadAloudProvider speaker={speaker}>
                {theme === 'wall' ? (
                  <WallCanvas mode={wallMode}>
                    <StepUpProvider variant="wall">{page}</StepUpProvider>
                  </WallCanvas>
                ) : (
                  <StepUpProvider variant="admin">{page}</StepUpProvider>
                )}
              </ReadAloudProvider>
            </ThemeProvider>
          </SessionProvider>
        </MemoryRouter>
      </MantineProvider>
    </QueryClientProvider>,
  );
  return { ...result, client };
}

/**
What a stubbed endpoint is told about the request it answers.
*/
interface StubRequest {
  url: URL;
  /**
  The JSON body, parsed; undefined when there was none.
  */
  body: unknown;
  headers: Headers;
}

type StubHandler = (request: StubRequest) => Response | Promise<Response>;

/**
Stubs fetch with handlers keyed by "METHOD /api/v1/path". The session and the
seed family are answered unless the test overrides them; any other request the
test did not expect fails by name.
*/
export function stubApi(routes: Record<string, StubHandler> = {}) {
  const handlers: Record<string, StubHandler> = {
    'GET /api/v1/session': () => json(stubSession()),
    'GET /api/v1/people': () => json(personList()),
    ...routes,
  };
  const fetchStub = (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(input instanceof Request ? input.url : String(input), 'http://localhost');
    const key = `${init?.method ?? 'GET'} ${url.pathname}`;
    const handler = handlers[key];
    if (!handler) return Promise.reject(new Error(`unexpected request: ${key}`));
    const body: unknown = typeof init?.body === 'string' ? JSON.parse(init.body) : undefined;
    return Promise.resolve(handler({ url, body, headers: new Headers(init?.headers) }));
  };
  vi.stubGlobal('fetch', fetchStub);
}

export function json(body: unknown, status = 200): Response {
  return Response.json(body, {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}
