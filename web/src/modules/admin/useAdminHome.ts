import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { countOf } from '@/lib/words';
import type { Device, Health, Integration, LogEntry, Notice, PersonDetail } from '@/lib/wire';
import { useNoticeList, useNow } from '@/shared/board';
import { useDevices } from './useDevices';
import { useIntegrations } from './useIntegrations';
import { useLogs } from './useLogs';

/**
How much one need matters: urgent first, then normal, then quiet.
*/
export type NeedWeight = 'urgent' | 'normal' | 'quiet';

/**
One thing on the first page of Admin that wants a parent: what it is, the
word on its button and the section that fixes it.
*/
export interface Need {
  key: string;
  words: string;
  action: string;
  to: string;
  weight: NeedWeight;
}

/**
One line of the system's health: its name, how it is, a few words more, and
whether that is fine.
*/
export interface HealthLine {
  name: string;
  state: string;
  detail: string;
  isFine: boolean;
}

const DAY = 24 * 60 * 60 * 1000;

const order: Record<NeedWeight, number> = { urgent: 0, normal: 1, quiet: 2 };

/**
What the server says of itself, asked again every half minute.
*/
function useServerHealth() {
  return useQuery({
    queryKey: qk.health.all(),
    queryFn: () => api('GET /health'),
    refetchInterval: 30_000,
  });
}

function usePeopleDetails() {
  return useQuery({
    queryKey: qk.people.sub('details'),
    queryFn: () => api('GET /people/details'),
  });
}

/**
What a service in each state asks of a parent, after its name.
*/
const servicesAsk: Partial<Record<string, { words: string; action: string; weight: NeedWeight }>> =
  {
    failing: { words: 'is not answering', action: 'Fix', weight: 'urgent' },
    needs_choice: { words: 'needs a choice', action: 'Choose', weight: 'normal' },
    needs_connecting: { words: 'needs a sign-in', action: 'Connect', weight: 'normal' },
  };

/**
What a parent should see to: open notices, services that fail or wait, people
with no PIN and failures in the last day. An update is not among them: the
banner above the page says that once.
*/
export function needsOf(given: {
  notices: readonly Notice[];
  services: readonly Integration[];
  people: readonly PersonDetail[];
  failures: number;
}): readonly Need[] {
  const needs: Need[] = given.notices.map((notice) => ({
    key: `notice-${String(notice.id)}`,
    words: notice.title,
    action: 'Open',
    to: '/admin/notices',
    weight: notice.level === 'urgent' ? 'urgent' : 'normal',
  }));
  const to = '/admin/integrations';
  for (const service of given.services) {
    const asks = servicesAsk[service.state];
    if (asks !== undefined)
      needs.push({
        key: service.key,
        words: `${service.name} ${asks.words}`,
        action: asks.action,
        to,
        weight: asks.weight,
      });
  }
  for (const person of given.people) {
    if (person.active && !person.hasPin)
      needs.push({
        key: `pin-${String(person.id)}`,
        words: `${person.name} has no PIN`,
        action: 'Set PIN',
        to: '/admin/people',
        weight: 'normal',
      });
  }
  if (given.failures > 0)
    needs.push({
      key: 'logs',
      words: `${countOf(given.failures, 'failure')} in the last day`,
      action: 'Logs',
      to: '/admin/logs',
      weight: 'urgent',
    });
  const notSetUp = given.services.filter((service) => service.state === 'needs_setup').length;
  if (notSetUp > 0)
    needs.push({
      key: 'setup',
      words: `${countOf(notSetUp, 'service')} not set up`,
      action: 'Set up',
      to,
      weight: 'quiet',
    });
  return needs.toSorted((a, b) => order[a.weight] - order[b.weight]);
}

/**
The four lines of Health: the server, its database, the outside services and
the screens seen in the last day.
*/
export function healthOf(given: {
  health: Health;
  services: readonly Integration[];
  screens: readonly Device[];
  at: number;
}): readonly HealthLine[] {
  const { health, services, screens, at } = given;
  const working = services.filter(
    (service) => service.state === 'connected' || service.state === 'ready',
  ).length;
  const failing = services.filter((service) => service.state === 'failing').length;
  const notSetUp = services.filter((service) => service.state === 'needs_setup').length;
  const seen = screens.filter(
    (screen) => screen.lastSeenAt !== undefined && at - Date.parse(screen.lastSeenAt) < DAY,
  ).length;
  const isDatabaseUp = health.database === 'ok';
  return [
    {
      name: 'Server',
      state: health.status === 'ok' ? 'OK' : 'Trouble',
      detail: `Version ${health.version}`,
      isFine: health.status === 'ok',
    },
    {
      name: 'Database',
      state: isDatabaseUp ? 'OK' : 'Down',
      detail: isDatabaseUp ? 'Answering' : health.database,
      isFine: isDatabaseUp,
    },
    {
      name: 'Services',
      state: `${String(working)} working`,
      detail: failing > 0 ? `${String(failing)} failing` : `${String(notSetUp)} not set up`,
      isFine: failing === 0,
    },
    {
      name: 'Screens',
      state: `${String(seen)} of ${String(screens.length)} seen`,
      detail: 'In the last day',
      isFine: seen === screens.length,
    },
  ];
}

/**
Everything the first page of Admin shows, from what the server already offers.
Needs are built from what has come back so far; Health waits for the server's
own answer.
*/
export function useAdminHome() {
  const now = useNow();
  const health = useServerHealth();
  const people = usePeopleDetails();
  const errors = useLogs({ level: 'error' }, 50);
  const devices = useDevices();
  const notices = useNoticeList();
  const services = useIntegrations().data?.integrations ?? [];
  const failures = (errors.data?.entries ?? []).filter(
    (entry: LogEntry) => now.at - Date.parse(entry.time) < DAY,
  ).length;
  return {
    needs: needsOf({
      notices: notices.data?.notices ?? [],
      services,
      people: people.data?.people ?? [],
      failures,
    }),
    health,
    healthLines: (said: Health) =>
      healthOf({ health: said, services, screens: devices.data?.devices ?? [], at: now.at }),
  };
}
