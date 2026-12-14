import { AppShell, Group, Title } from '@mantine/core';
import { Route, Routes } from 'react-router';
import { NotesPage } from '@/features/notes/NotesPage';
import { HealthBadge } from '@/features/system/HealthBadge';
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
          <Route path="/" element={<NotesPage />} />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </AppShell.Main>
    </AppShell>
  );
}
