import { AppShell, Group, Title } from '@mantine/core';
import { Route, Routes } from 'react-router';
import { HealthBadge } from '@/features/system/HealthBadge';
import { StatusPage } from '@/features/system/StatusPage';
import { NotFound } from './NotFound';

export function App() {
  return (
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
  );
}
