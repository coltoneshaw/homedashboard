import { AppShell, Group } from '@mantine/core';
import { Navigate, Route, Routes, useLocation } from 'react-router';
import { ApiError } from '@/lib/api';
import { useReloadOnNewVersion } from '@/lib/newVersion';
import { useLiveUpdates } from '@/lib/useLiveUpdates';
import { ClaimScreen } from '@/modules/system/ClaimScreen';
import { EnrollPage } from '@/modules/system/EnrollPage';
import { HealthBadge } from '@/modules/system/HealthBadge';
import { StatusPage } from '@/modules/system/StatusPage';
import { RegistryProvider, ShellRules, useRegistry, useSession } from '@/shared/board';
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
          <ShellRules />
        </AppShell.Main>
      </AppShell>
    </ThemedMantine>
  );
}

/**
The shell. Every page comes from a module in `modules.ts`; nothing here
names one, except that the start opens the wall. An address no module
answers, or one whose module is switched off, gets the plain shell: the
enroll link's page, the status page, or Page not found. A browser nobody has
enrolled sees only its claim code, whatever the address.
*/
function ModuleRoutes() {
  const registry = useRegistry();
  const session = useSession();
  const { pathname } = useLocation();
  const isOpenToAll = pathname === '/enroll' || pathname === '/status';
  const isNobody =
    (session.error instanceof ApiError && session.error.status === 401) ||
    session.data?.kind === 'none';
  if (isNobody && !isOpenToAll)
    return (
      <ClaimScreen
        serverClock={
          session.data
            ? { serverTime: session.data.serverTime, readAt: session.dataUpdatedAt }
            : undefined
        }
      />
    );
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
  const session = useSession();
  const { pathname } = useLocation();
  // Who the screen is: a new reader gets a stream that carries what they may know of.
  const who = session.data;
  useLiveUpdates(
    who?.kind !== 'none',
    who && `${who.kind}:${String(who.personId ?? '')}:${String(who.canAdmin)}`,
  );
  useReloadOnNewVersion(pathname);
  return (
    <RegistryProvider modules={modules}>
      <ModuleRoutes />
    </RegistryProvider>
  );
}
