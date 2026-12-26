import { AppShell, Burger, Group, NavLink, ScrollArea, SimpleGrid, Stack } from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { Link, Route, Routes, useLocation } from 'react-router';
import { useIsFirstLoad } from '@/lib/useIsFirstLoad';
import { ParentPlace, SheetHost, useRegistry } from '@/shared/board';
import type { AdminSection } from '@/shared/board';
import { Panel, Text, TextLink, ThemedMantine, Title } from '@/shared/ds';
import { DevicesAdmin } from './DevicesAdmin';
import { HouseholdAdmin } from './HouseholdAdmin';
import { IntegrationsAdmin } from './IntegrationsAdmin';
import { LogsAdmin } from './LogsAdmin';
import { ModulesAdmin } from './ModulesAdmin';
import { NoticesAdmin } from './NoticesAdmin';
import { PhonesAdmin } from './PhonesAdmin';
import { PlusAdmin } from './PlusAdmin';
import { PeopleAdmin } from './PeopleAdmin';
import { ScreensAdmin } from './ScreensAdmin';
import { ThemesAdmin } from './ThemesAdmin';
import { VersionLine } from './VersionLine';
import { VisibilityAdmin } from './VisibilityAdmin';
import classes from './AdminPage.module.css';

/**
The household and the family come first: every other section asks "who".
*/
const first: readonly AdminSection[] = [
  {
    path: 'household',
    label: 'Household',
    about: 'Its name, time zone, the weekly reset, dinner time and where the house is.',
    Component: HouseholdAdmin,
  },
  {
    path: 'people',
    label: 'People',
    about: 'Names, colors, who is a grown-up, and PINs.',
    Component: PeopleAdmin,
  },
];

/**
What belongs to the dashboard itself and to no module, after the modules' own.
*/
const last: readonly AdminSection[] = [
  {
    path: 'plus',
    label: 'Plus button',
    about: 'What Add in the dock offers, and in what order.',
    Component: PlusAdmin,
  },
  {
    path: 'modules',
    label: 'Modules',
    about: 'Which parts of the dashboard this family has on.',
    Component: ModulesAdmin,
  },
  {
    path: 'notices',
    label: 'Notices',
    about: 'What the dashboard is telling the family, and a test of each kind.',
    Component: NoticesAdmin,
  },
  {
    path: 'phones',
    label: 'Phones',
    about: 'Phones that get notices, quiet hours, and what is sent.',
    Component: PhonesAdmin,
  },
  {
    path: 'visibility',
    label: 'Visibility',
    about: 'Who sees what: which numbers the children may have on their pages.',
    Component: VisibilityAdmin,
  },
  {
    path: 'themes',
    label: 'Themes',
    about: 'The look of the wall, and which one is showing.',
    Component: ThemesAdmin,
  },
  {
    path: 'screens',
    label: 'Screens',
    about: 'How long a screen waits before it forgets who is here.',
    Component: ScreensAdmin,
  },
  {
    path: 'devices',
    label: 'Devices',
    about: 'Screens that are let in, and revoking one.',
    Component: DevicesAdmin,
  },
  {
    path: 'integrations',
    label: 'Integrations',
    about: 'Outside services and what each will feed.',
    Component: IntegrationsAdmin,
  },
  {
    path: 'logs',
    label: 'Logs',
    about: 'Every fetch from an outside service, and what failed.',
    Component: LogsAdmin,
  },
];

/**
Every Admin section: the family, then what each module that is switched on
brings, then the dashboard's own.
*/
function useAdminSections(): readonly AdminSection[] {
  const { modules } = useRegistry();
  return [...first, ...modules.flatMap((module) => module.admin ?? []), ...last];
}

function Overview() {
  const adminSections = useAdminSections();
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Admin</Title>
        <Text tone="quiet">Everything the wall shows is set up here.</Text>
      </Stack>
      <SimpleGrid cols={{ base: 1, sm: 2, lg: 3, xl: 4 }} spacing="sm" verticalSpacing="sm">
        {adminSections.map((section) => (
          <Panel
            key={section.path}
            kind="outlined"
            p="sm"
            component={Link}
            to={`/admin/${section.path}`}
          >
            <Title order={3} size="h4">
              {section.label}
            </Title>
            <Text size="sm" tone="quiet">
              {section.about}
            </Text>
          </Panel>
        ))}
      </SimpleGrid>
    </Stack>
  );
}

/**
The admin area: plain forms and tables for a laptop or phone. Its sections
are the family, whatever each module brings, and the dashboard's own.
*/
export function AdminPage() {
  const [isMenuOpen, menu] = useDisclosure(false);
  const isBusy = useIsFirstLoad();
  const { pathname } = useLocation();
  const adminSections = useAdminSections();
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
                className={classes['burger']}
                aria-label="Menu"
              />
              <Title order={1} fz={{ base: 'md', sm: 'lg' }} textWrap="nowrap">
                <TextLink component={Link} to="/admin" kind="plain" isStandalone>
                  Home dashboard admin
                </TextLink>
              </Title>
            </Group>
            <TextLink component={Link} to="/today" size="sm" isOneLine isStandalone>
              Back to the wall
            </TextLink>
          </Group>
        </AppShell.Header>
        <AppShell.Navbar p="xs" aria-label="Admin sections">
          <AppShell.Section grow component={ScrollArea} mih={0}>
            {adminSections.map((section) => (
              <NavLink
                key={section.path}
                component={Link}
                to={`/admin/${section.path}`}
                label={section.label}
                active={pathname === `/admin/${section.path}`}
                className={classes['navLink']}
                onClick={menu.close}
              />
            ))}
          </AppShell.Section>
          <AppShell.Section>
            <VersionLine />
          </AppShell.Section>
        </AppShell.Navbar>
        <AppShell.Main aria-busy={isBusy || undefined}>
          <ParentPlace name="Admin">
            <Routes>
              <Route index element={<Overview />} />
              {adminSections.map((section) => (
                <Route key={section.path} path={section.path} element={<section.Component />} />
              ))}
              <Route path="*" element={<Text>There is no Admin page here.</Text>} />
            </Routes>
            <SheetHost />
          </ParentPlace>
        </AppShell.Main>
      </AppShell>
    </ThemedMantine>
  );
}
