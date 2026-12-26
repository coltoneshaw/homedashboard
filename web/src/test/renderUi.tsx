import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render } from '@testing-library/react';
import type { ReactElement } from 'react';
import { MemoryRouter } from 'react-router';
import { modules } from '@/app/modules';
import { RegistryProvider, ServerlessContext } from '@/shared/board';
import type { Module } from '@/shared/board';
import { everyday, flushMeasures, ThemedMantine } from '@/shared/ds';

/**
Renders a component inside every provider the app has, with a fresh query
client per call (no retries, so an error state renders immediately). A test
about how long answers are kept passes `client: newQueryClient()` from
`lib/queryClient.ts` to run with the app's own times.
*/
export function renderUi(
  ui: ReactElement,
  {
    route = '/',
    surface = 'wall',
    modules: registered = modules,
    client = new QueryClient({ defaultOptions: { queries: { retry: false } } }),
    isServerless = true,
  }: {
    route?: string;
    surface?: 'wall' | 'admin';
    modules?: readonly Module[];
    client?: QueryClient;
    /**
    A test draws its screen with no server unless it stubs one: a GET /modules
    it does not answer then means everything is there. False for a test of
    what a real screen does when that list fails.
    */
    isServerless?: boolean;
  } = {},
) {
  const result = render(
    <QueryClientProvider client={client}>
      <ThemedMantine surface={surface === 'wall' ? everyday : 'admin'}>
        <ServerlessContext value={isServerless}>
          <RegistryProvider modules={registered}>
            <MemoryRouter initialEntries={[route]}>{ui}</MemoryRouter>
          </RegistryProvider>
        </ServerlessContext>
      </ThemedMantine>
    </QueryClientProvider>,
  );
  // Tiles measure after the commit; a test reads the screen at once.
  act(flushMeasures);
  return Object.assign(result, { client });
}

export { renderAdmin, renderModule } from './renderModule';
export { refuse, stubApi } from './stubApi';
