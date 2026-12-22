import { AppShell, Group } from '@mantine/core';
import { Navigate, Route, Routes } from 'react-router';
import { useLiveUpdates } from '@/lib/useLiveUpdates';
import { EnrollPage } from '@/modules/system/EnrollPage';
import { HealthBadge } from '@/modules/system/HealthBadge';
import { StatusPage } from '@/modules/system/StatusPage';
import { RegistryProvider, useRegistry } from '@/shared/board';
import { ThemedMantine, Title } from '@/shared/ds';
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
            <Route path="/status" element={<StatusPage />} />
            <Route path="/enroll" element={<EnrollPage />} />
            <Route path="*" element={<NotFound />} />
          </Routes>
        </AppShell.Main>
      </AppShell>
    </ThemedMantine>
  );
}

/**
The shell. Every page comes from a module in `modules.ts`; nothing here
names one, except that the start opens the wall. An address no module
answers, or one whose module is switched off, gets the plain shell: the
enroll link's page, the status page, or Page not found.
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
      <Route path="/" element={<Navigate to="/today" replace />} />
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
