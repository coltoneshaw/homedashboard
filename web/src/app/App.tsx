import { AppShell, Center, Group, Stack } from '@mantine/core';
import { useEffect, useState, type ReactNode } from 'react';
import { matchPath, Navigate, Route, Routes, useLocation } from 'react-router';
import { pageOf } from '@/lib/previewPath';
import { ApiError } from '@/lib/api';
import { useReloadOnNewVersion } from '@/lib/newVersion';
import { useLiveUpdates } from '@/lib/useLiveUpdates';
import { ClaimScreen } from '@/modules/system/ClaimScreen';
import { EnrollPage } from '@/modules/system/EnrollPage';
import { OnboardingFlow } from '@/modules/system/OnboardingFlow';
import { HealthBadge } from '@/modules/system/HealthBadge';
import { StatusPage } from '@/modules/system/StatusPage';
import {
  AwayScreen,
  IdleRoot,
  PagesKnown,
  readerOf,
  RegistryProvider,
  ShellRules,
  useModuleSwitches,
  useRegistry,
  useIsAwayWall,
  useSession,
} from '@/shared/board';
import { Button, Callout, everyday, ThemedMantine, Title } from '@/shared/ds';
import { modules } from './modules';
import { MadeBoardPage } from './MadeBoardPage';
import { NotFound } from './NotFound';

function AdminShell({ children }: { children: ReactNode }) {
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
          {children}
          <ShellRules />
        </AppShell.Main>
      </AppShell>
    </ThemedMantine>
  );
}

/**
The shell. Every page comes from a module in `modules.ts`; nothing here
names one, except that the start opens the wall. An address no module
answers, or one whose module is switched off, is Page not found, a page of
the wall. The enroll link's page and the status page are the plain shell. A browser nobody has
enrolled sees only its claim code, whatever the address.
*/
function ModuleRoutes() {
  const registry = useRegistry();
  const session = useSession();
  const location = useLocation();
  const pathname = pageOf(location.pathname);
  const reader = readerOf(session.data);
  const isTakenAway = useIsTakenAway(pathname, registry.modules, reader);
  const drawing = useReaderCount(reader);
  // A parent who said Later sees the wall until the page is opened again.
  const [isLater, setLater] = useState(false);
  const isOpenToAll = pathname === '/enroll' || pathname === '/status';
  const isNobody =
    (session.error instanceof ApiError && session.error.status === 401) ||
    session.data?.kind === 'none';
  // The server did not say who is here: a 5xx, no network, or no answer in
  // time (the read gives up after fifteen seconds, in useSession).
  // Only before the first answer: a later read that fails keeps what was said
  // (React Query keeps the data beside the error), so one blip never swaps a
  // working wall for this.
  if (!isNobody && !isOpenToAll && session.isError && session.data === undefined) {
    return (
      <Failed
        title="Could not reach the server"
        detail={session.error.message}
        onRetry={() => {
          void session.refetch();
        }}
      />
    );
  }
  // Until the server says who is here, the screen is its background only: no
  // dock, no title and no controls, so a browser nobody enrolled never shows
  // the household's tabs before its claim code.
  if (!isOpenToAll && session.isPending) {
    return (
      // Busy until the session answers: the layout guard waits on main:not([aria-busy]).
      // Plain HTML: nothing above App provides Mantine's theme (main.tsx), and
      // the theme is not known until the session is.
      <main aria-busy="true" aria-label="Loading" style={{ minHeight: '100vh' }} />
    );
  }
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
  // A parent whose household is not set up yet: the steps that are left, in place of the wall.
  // The keys are on a parent's session only, so a kid and a bare screen never get here.
  if (!isOpenToAll && !isLater && session.data?.onboardingPending === true) {
    return (
      <ThemedMantine surface={everyday}>
        <OnboardingFlow
          session={session.data}
          onLater={() => {
            setLater(true);
          }}
        />
      </ThemedMantine>
    );
  }
  // The server's list of modules failed: nothing is drawn from a list it did not send.
  if (!isOpenToAll && registry.isFailed) return <ModulesFailed />;
  // The page on the screen went away under it (a kid signed in on Admin, a
  // module switched off): the screen goes to Today, not to Page not found.
  if (isTakenAway) return <Navigate to="/today" replace />;
  // A new reader whose pages are not known yet: the page the last one had open
  // is not mounted again until the server says this one may open it, so it
  // asks nothing as someone who may not, and draws no refusal in between.
  if (drawing > 0 && !registry.isPagesKnown) {
    return <main aria-busy="true" aria-label="Loading" style={{ minHeight: '100vh' }} />;
  }
  // A page the server keeps from this reader is no page, even where an open
  // route with a parameter would take its address (/goals/:personId? and a
  // closed /goals/year): no module route is mounted for it.
  if (registry.isClosed(pathname)) return <NotFound />;
  // A new reader gets the page drawn afresh: nothing the page held for whoever
  // was here (a half-typed key, an open dialog) is drawn for them.
  const routes = (
    <Routes key={drawing} location={{ ...location, pathname }}>
      {registry.modules.flatMap((module) =>
        (module.routes ?? []).map((route) => (
          <Route key={route.path} path={route.path} element={<route.Component />} />
        )),
      )}
      <Route path="/boards/:key" element={<MadeBoardPage />} />
      <Route path="/" element={<Navigate to="/today" replace />} />
      <Route
        path="/status"
        element={
          <AdminShell>
            <StatusPage />
          </AdminShell>
        }
      />
      <Route
        path="/enroll"
        element={
          <AdminShell>
            <EnrollPage />
          </AdminShell>
        }
      />
      <Route path="*" element={<NotFound />} />
    </Routes>
  );
  // The enroll link's page and the status page are for a screen nobody has
  // enrolled too, which has no list of pages to wait for.
  return isOpenToAll ? routes : <PagesKnown>{routes}</PagesKnown>;
}

/**
The server's list of modules failed (a 500, no network): no page, no dock and
no tile, only what went wrong and the way to ask again.
*/
function ModulesFailed() {
  const switches = useModuleSwitches();
  return (
    <Failed
      title="Could not load the screens"
      detail={switches.error?.message}
      onRetry={() => {
        void switches.refetch();
      }}
    />
  );
}

/**
How often a failed screen asks again by itself: a wall nobody is at comes
back on its own once the server does.
*/
const ASK_AGAIN_MS = 30_000;

/**
A read the shell cannot go on without that failed: what went wrong and the
way to ask again, in the plain theme (nothing above App provides one). It
also asks again by itself every ASK_AGAIN_MS.
*/
function Failed({
  title,
  detail,
  onRetry,
}: {
  title: string;
  detail?: string | undefined;
  onRetry: () => void;
}) {
  useEffect(() => {
    const timer = setInterval(onRetry, ASK_AGAIN_MS);
    return () => {
      clearInterval(timer);
    };
  }, [onRetry]);
  return (
    <ThemedMantine surface="admin">
      <Center component="main" mih="100vh" p="lg">
        <Callout kind="error" title={title}>
          <Stack gap="sm" align="flex-start">
            {detail}
            <Button kind="quiet" onClick={onRetry}>
              Try again
            </Button>
          </Stack>
        </Callout>
      </Center>
    </ThemedMantine>
  );
}

/**
How many times the reader has changed since the screen first knew who it
was: a number that goes up when one reader gives way to another, and not on
the first answer about who is here.
*/
function useReaderCount(reader: string | null | undefined) {
  const [seen, setSeen] = useState({ reader, count: 0 });
  if (reader !== undefined && reader !== seen.reader) {
    setSeen({ reader, count: seen.reader === undefined ? seen.count : seen.count + 1 });
  }
  return seen.count;
}

/**
Whether the person signed in changed and took the page at this address away
with them: it was a page for whoever was here, and is not for whoever is
here now. A page the server never listed for this reader (a typed address,
a first load, a module switched off) is not taken away; it is Page not
found.
*/
function useIsTakenAway(
  pathname: string,
  modules: ReturnType<typeof useRegistry>['modules'],
  reader: string | null | undefined,
) {
  const isPage = modules.some((module) =>
    (module.routes ?? []).some((route) => matchPath(route.path, pathname) !== null),
  );
  const [last, setLast] = useState({ pathname, isPage, reader });
  // What to compare with next: a new address, this one a page again, or the
  // first answer about who is here.
  if (
    last.pathname !== pathname ||
    (isPage && !last.isPage) ||
    (reader !== undefined && last.reader === undefined)
  ) {
    setLast({ pathname, isPage, reader });
  }
  return (
    last.pathname === pathname &&
    last.isPage &&
    !isPage &&
    last.reader !== undefined &&
    last.reader !== reader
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
  // An away wall is the clock and nothing else: no board, sheet or idle screen is mounted.
  const isAway = useIsAwayWall();
  if (isAway) return <AwayScreen />;
  return (
    <RegistryProvider modules={modules}>
      <ModuleRoutes />
      {/* Beside every way ModuleRoutes can end (a closed page, a Navigate, the onboarding steps): a page that draws a seat always has its idle screen. */}
      <IdleRoot />
    </RegistryProvider>
  );
}
