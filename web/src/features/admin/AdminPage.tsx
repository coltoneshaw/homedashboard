import {
  Anchor,
  AppShell,
  Burger,
  Card,
  Group,
  NavLink,
  SimpleGrid,
  Stack,
  Text,
  Title,
} from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { Link, Route, Routes, useLocation } from 'react-router';
import { ThemedMantine } from '@/shared/ds';
import { adminSections } from './adminSections';
import { CalendarAdmin } from './CalendarAdmin';
import { ChoresAdmin } from './ChoresAdmin';
import { DevicesAdmin } from './DevicesAdmin';
import { GoalsAdmin } from './GoalsAdmin';
import { IntegrationsAdmin } from './IntegrationsAdmin';
import { MealsAdmin } from './MealsAdmin';
import { PeopleAdmin } from './PeopleAdmin';
import { RewardsAdmin } from './RewardsAdmin';
import { TasksAdmin } from './TasksAdmin';
import { ThemesAdmin } from './ThemesAdmin';
import { WebhooksAdmin } from './WebhooksAdmin';
import { YearAdmin } from './YearAdmin';

const pages = {
  people: <PeopleAdmin />,
  chores: <ChoresAdmin />,
  tasks: <TasksAdmin />,
  rewards: <RewardsAdmin />,
  goals: <GoalsAdmin />,
  year: <YearAdmin />,
  meals: <MealsAdmin />,
  calendar: <CalendarAdmin />,
  themes: <ThemesAdmin />,
  devices: <DevicesAdmin />,
  webhooks: <WebhooksAdmin />,
  integrations: <IntegrationsAdmin />,
} as const;

function Overview() {
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Admin</Title>
        <Text c="dimmed">Everything the wall shows is set up here.</Text>
      </Stack>
      <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }}>
        {adminSections.map((section) => (
          <Card key={section.path} withBorder component={Link} to={`/admin/${section.path}`}>
            <Title order={3} size="h4">
              {section.label}
            </Title>
            <Text c="dimmed">{section.about}</Text>
          </Card>
        ))}
      </SimpleGrid>
    </Stack>
  );
}

/**
The admin area: plain forms and tables for a laptop or phone, one section
per thing the wall shows, all on sample data for now.
*/
export function AdminPage() {
  const [isMenuOpen, menu] = useDisclosure(false);
  const { pathname } = useLocation();
  return (
    <ThemedMantine surface="admin">
      <AppShell
        header={{ height: 56 }}
        navbar={{ width: 240, breakpoint: 'sm', collapsed: { mobile: !isMenuOpen } }}
        padding="md"
      >
        <AppShell.Header>
          <Group h="100%" px="md" justify="space-between" wrap="nowrap">
            <Group gap="sm" wrap="nowrap">
              <Burger
                opened={isMenuOpen}
                onClick={menu.toggle}
                hiddenFrom="sm"
                size="sm"
                aria-label="Menu"
              />
              <Title order={1} fz={{ base: 'md', sm: 'lg' }} textWrap="nowrap">
                <Anchor component={Link} to="/admin" inherit c="inherit" underline="never">
                  Home dashboard admin
                </Anchor>
              </Title>
            </Group>
            <Anchor component={Link} to="/today" size="sm" style={{ whiteSpace: 'nowrap' }}>
              Back to the wall
            </Anchor>
          </Group>
        </AppShell.Header>
        <AppShell.Navbar p="xs" aria-label="Admin sections">
          <AppShell.Section grow>
            {adminSections.map((section) => (
              <NavLink
                key={section.path}
                component={Link}
                to={`/admin/${section.path}`}
                label={section.label}
                active={pathname === `/admin/${section.path}`}
                onClick={menu.close}
              />
            ))}
          </AppShell.Section>
        </AppShell.Navbar>
        <AppShell.Main>
          <Routes>
            <Route index element={<Overview />} />
            {adminSections.map((section) => (
              <Route key={section.path} path={section.path} element={pages[section.path]} />
            ))}
            <Route path="*" element={<Text>There is no Admin page here.</Text>} />
          </Routes>
        </AppShell.Main>
      </AppShell>
    </ThemedMantine>
  );
}
