import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import type { ReactElement } from 'react';
import { MemoryRouter } from 'react-router';
import { vi } from 'vitest';
import { modules } from '@/app/modules';
import { RegistryProvider } from '@/shared/board';
import { everyday, ThemedMantine } from '@/shared/ds';

/**
Renders a component inside every provider the app has, with a fresh query
client per call (no retries, so an error state renders immediately).
*/
export function renderUi(
  ui: ReactElement,
  { route = '/', surface = 'wall' }: { route?: string; surface?: 'wall' | 'admin' } = {},
) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <ThemedMantine surface={surface === 'wall' ? everyday : 'admin'}>
        <RegistryProvider modules={modules}>
          <MemoryRouter initialEntries={[route]}>{ui}</MemoryRouter>
        </RegistryProvider>
      </ThemedMantine>
    </QueryClientProvider>,
  );
}

/**
Stubs fetch with a handler keyed by "METHOD /path". A handler is given the
JSON body that was sent, when there was one, and the address it was sent to.
*/
export function stubApi(routes: Record<string, (body: unknown, url: URL) => Response>) {
  const fetchStub = (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(input instanceof Request ? input.url : String(input), 'http://localhost');
    const key = `${init?.method ?? 'GET'} ${url.pathname}`;
    const handler = routes[key];
    if (!handler) throw new Error(`unexpected request: ${key}`);
    const sent: unknown = typeof init?.body === 'string' ? JSON.parse(init.body) : undefined;
    return Promise.resolve(handler(sent, url));
  };
  vi.stubGlobal('fetch', fetchStub);
}

export function json(body: unknown, status = 200): Response {
  return Response.json(body, {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}
