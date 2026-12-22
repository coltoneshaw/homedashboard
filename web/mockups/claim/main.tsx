import '@mantine/core/styles.css';
import '@mantine/dates/styles.css';
import '@fontsource-variable/fredoka';
import '@fontsource-variable/nunito';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createRoot } from 'react-dom/client';
import { MemoryRouter } from 'react-router';
import { modules } from '@/app/modules';
import { RegistryProvider } from '@/shared/board';
import { everyday, ThemedMantine } from '@/shared/ds';
import { AddDevice } from './AddDevice';
import { ClaimScreen } from './ClaimScreen';
import { FirstTime } from './FirstTime';
import { stubServer } from './stub';

stubServer();
const query = new URLSearchParams(location.search);
const screen = query.get('screen') ?? 'A';
const state = query.get('state') ?? '';
const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
const root = document.querySelector('#root');
if (!root) throw new Error('root element missing');
createRoot(root).render(
  <QueryClientProvider client={client}>
    <RegistryProvider modules={modules}>
      {screen === 'C' ? (
        <ThemedMantine surface="admin">
          <MemoryRouter initialEntries={['/admin/devices']}>
            <AddDevice state={state} />
          </MemoryRouter>
        </ThemedMantine>
      ) : (
        <ThemedMantine surface={everyday}>
          {screen === 'A' ? <ClaimScreen state={state} /> : <FirstTime state={state} />}
        </ThemedMantine>
      )}
    </RegistryProvider>
  </QueryClientProvider>,
);
