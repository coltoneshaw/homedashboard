import '@mantine/core/styles.css';
import '@mantine/charts/styles.css';
import '@fontsource-variable/fredoka';
import '@fontsource-variable/nunito';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createRoot } from 'react-dom/client';
import { MemoryRouter } from 'react-router';
import { modules } from '@/app/modules';
import { RegistryProvider } from '@/shared/board';
import { everyday, ThemedMantine } from '@/shared/ds';
import { Sheet } from './Sheet';
import { stubServer } from './stub';

stubServer();
const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
const root = document.querySelector('#root');
if (!root) throw new Error('root element missing');
createRoot(root).render(
  <QueryClientProvider client={client}>
    <ThemedMantine surface={everyday}>
      <RegistryProvider modules={modules}>
        <MemoryRouter>
          <Sheet />
        </MemoryRouter>
      </RegistryProvider>
    </ThemedMantine>
  </QueryClientProvider>,
);
