import '@mantine/core/styles.css';
import '@mantine/notifications/styles.css';
import '@fontsource-variable/fredoka';
import '@fontsource-variable/nunito';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { MantineProvider } from '@mantine/core';
import { Notifications } from '@mantine/notifications';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider } from 'react-router';
import { SessionProvider } from '@/shared/session/SessionProvider';
import { adminTheme } from '@/shared/theme/adminTheme';
import { ColorSchemeSync } from './ColorSchemeSync';
import { LiveUpdates } from './LiveUpdates';
import { createRouter } from './router';

// Live updates say what changed as it happens. The five-minute refetch is the
// net under them: a wall that missed an event is never wrong for long.
const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: 1, staleTime: 2000, refetchInterval: 5 * 60_000 } },
});

const root = document.querySelector('#root');
if (!root) throw new Error('root element missing');

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <MantineProvider theme={adminTheme} defaultColorScheme="auto">
        <Notifications position="top-right" />
        <SessionProvider>
          <ColorSchemeSync />
          <LiveUpdates />
          <RouterProvider router={createRouter()} />
        </SessionProvider>
      </MantineProvider>
    </QueryClientProvider>
  </StrictMode>,
);
