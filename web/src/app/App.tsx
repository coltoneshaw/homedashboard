import { AppShell, Group, Title } from '@mantine/core';
import { Route, Routes } from 'react-router';
import { AdminPage } from '@/features/admin/AdminPage';
import { CalendarPage } from '@/features/calendar/CalendarPage';
import { ChoresPage } from '@/features/chores/ChoresPage';
import { GoalsPage } from '@/features/goals/GoalsPage';
import { ResetPage } from '@/features/goals/ResetPage';
import { YearPage } from '@/features/goals/YearPage';
import { HousePage } from '@/features/house/HousePage';
import { PersonPage } from '@/features/me/PersonPage';
import { MoneyPage } from '@/features/money/MoneyPage';
import { MoviesPage } from '@/features/movies/MoviesPage';
import { DesignPage } from '@/features/design/DesignPage';
import { MealsPage } from '@/features/meals/MealsPage';
import { StockPage } from '@/features/meals/StockPage';
import { TodayPage } from '@/features/today/TodayPage';
import { HealthBadge } from '@/features/system/HealthBadge';
import { StatusPage } from '@/features/system/StatusPage';
import { ThemedMantine } from '@/shared/ds';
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
Routes. The design system page draws itself with the wall theme; everything else is plain for now.
*/
export function App() {
  return (
    <Routes>
      <Route path="/design" element={<DesignPage />} />
      <Route path="/today" element={<TodayPage />} />
      <Route path="/calendar" element={<CalendarPage />} />
      <Route path="/chores" element={<ChoresPage />} />
      <Route path="/goals/year" element={<YearPage />} />
      <Route path="/goals/reset" element={<ResetPage />} />
      <Route path="/goals/:personId?" element={<GoalsPage />} />
      <Route path="/house" element={<HousePage />} />
      <Route path="/movies" element={<MoviesPage />} />
      <Route path="/money" element={<MoneyPage />} />
      <Route path="/me/:personId" element={<PersonPage />} />
      <Route path="/admin/*" element={<AdminPage />} />
      <Route path="/meals" element={<MealsPage />} />
      <Route path="/stock" element={<StockPage />} />
      <Route path="*" element={<AdminShell />} />
    </Routes>
  );
}
