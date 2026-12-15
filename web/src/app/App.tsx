import { AppShell, Group, Title } from '@mantine/core';
import { Route, Routes } from 'react-router';
import { useLiveUpdates } from '@/lib/useLiveUpdates';
import { HealthBadge } from '@/modules/system/HealthBadge';
import { StatusPage } from '@/modules/system/StatusPage';
import { RegistryProvider, useRegistry } from '@/shared/board';
import { ThemedMantine } from '@/shared/ds';
import { modules } from './modules';
import { NotFound } from './NotFound';

function AdminShell() {
  return (
    <ThemedMantine surface="admin">
      <AppShell header={{ height: 56 }} padding="md">
        <AppShell.Header>
          <Group h="100%" px="md" justify="space-between">
            <Title order={3}>homedashboard</Title>
            <HealthBadge />
          </Group>
        </AppShell.Header>
        <AppShell.Main>
          <Routes>
            <Route path="/" element={<StatusPage />} />
            <Route path="*" element={<NotFound />} />
          </Routes>
        </AppShell.Main>
      </AppShell>
    </ThemedMantine>
  );
}

/**
The shell. Every page comes from a module in `modules.ts`; nothing here
names one. An address no module answers, or one whose module is switched
off, gets the plain status page.
*/
function ModuleRoutes() {
  const registry = useRegistry();
  return (
    <Routes>
      {registry.modules.flatMap((module) =>
        (module.routes ?? []).map((route) => (
          <Route key={route.path} path={route.path} element={<route.Component />} />
        )),
      )}
      <Route path="*" element={<AdminShell />} />
    </Routes>
  );
}

export function App() {
  useLiveUpdates();
  return (
    <RegistryProvider modules={modules}>
      <ModuleRoutes />
    </RegistryProvider>
  );
}
