import { AppShell, Burger, Button, Group, NavLink, Title } from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { Link, Outlet, useLocation } from 'react-router';
import { SetupNeeded } from '@/features/setup/SetupNeeded';
import { HealthBadge } from '@/features/system/HealthBadge';
import { adminNav } from '@/shared/layout/adminNav';
import { RequireParent } from '@/shared/session/RequireParent';
import { StepUpProvider } from '@/shared/session/StepUpProvider';
import { useIdleReturn } from '@/shared/session/useIdleReturn';
import { useSession } from '@/shared/session/useSession';

/**
The frame around every Admin page: plain Mantine, the navigation, the API's
health and the way back to the wall. Parents only; on a device it asks for a
PIN, and locks again when nobody has touched it for a while.
*/
export function AdminLayout() {
  const { authenticated } = useSession();
  if (!authenticated) return <SetupNeeded />;
  return (
    <StepUpProvider variant="admin">
      <AdminShell />
    </StepUpProvider>
  );
}

function AdminShell() {
  useIdleReturn();
  const { pathname } = useLocation();
  const [menuOpen, menu] = useDisclosure();

  return (
    <AppShell
      header={{ height: 56 }}
      navbar={{ width: 240, breakpoint: 'sm', collapsed: { mobile: !menuOpen } }}
      padding="md"
    >
      <AppShell.Header>
        <Group h="100%" px="md" justify="space-between" wrap="nowrap">
          <Group gap="sm" wrap="nowrap">
            <Burger
              opened={menuOpen}
              onClick={menu.toggle}
              hiddenFrom="sm"
              size="sm"
              aria-label="Menu"
            />
            <Title order={1} size="h4">
              Admin
            </Title>
          </Group>
          <Group gap="sm" wrap="nowrap">
            <HealthBadge />
            <Button component={Link} to="/" variant="default" size="xs">
              Back to the wall
            </Button>
          </Group>
        </Group>
      </AppShell.Header>
      <AppShell.Navbar p="sm" aria-label="Admin">
        {adminNav.map((item) => (
          <NavLink
            key={item.to}
            component={Link}
            to={item.to}
            label={item.label}
            active={pathname === item.to}
            aria-current={pathname === item.to ? 'page' : undefined}
            onClick={menu.close}
          />
        ))}
      </AppShell.Navbar>
      <AppShell.Main>
        <RequireParent>
          <Outlet />
        </RequireParent>
      </AppShell.Main>
    </AppShell>
  );
}
