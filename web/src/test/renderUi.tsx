import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import type { ReactElement } from 'react';
import { MemoryRouter } from 'react-router';
import { modules } from '@/app/modules';
import { RegistryProvider } from '@/shared/board';
import type { Module } from '@/shared/board';
import { everyday, ThemedMantine } from '@/shared/ds';

/**
Renders a component inside every provider the app has, with a fresh query
client per call (no retries, so an error state renders immediately).
*/
export function renderUi(
  ui: ReactElement,
  {
    route = '/',
    surface = 'wall',
    modules: registered = modules,
  }: { route?: string; surface?: 'wall' | 'admin'; modules?: readonly Module[] } = {},
) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const result = render(
    <QueryClientProvider client={client}>
      <ThemedMantine surface={surface === 'wall' ? everyday : 'admin'}>
        <RegistryProvider modules={registered}>
          <MemoryRouter initialEntries={[route]}>{ui}</MemoryRouter>
        </RegistryProvider>
      </ThemedMantine>
    </QueryClientProvider>,
  );
  return Object.assign(result, { client });
}

export { renderAdmin, renderModule } from './renderModule';
export { refuse, stubApi } from './stubApi';
