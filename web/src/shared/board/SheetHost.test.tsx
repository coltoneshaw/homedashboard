import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { QueryClient } from '@tanstack/react-query';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { qk } from '@/lib/queryKeys';
import { Button, Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { qk } from '@/lib/queryKeys';
import { defineModule } from './module';
import { defineSheet } from './sheet';
import type { SheetProperties } from './sheet';
import { SheetHost } from './SheetHost';
import { usePeopleIds } from './useFamily';
import { useNoticeList } from './useNotices';
import { useOpenSheet } from './useOpenSheet';

/**
Every subject the wheel was drawn with, in order: undefined is closed.
*/
const wheelGiven: (string | undefined)[] = [];

function say(name: string, subject: string | undefined) {
  return <Text>{subject === undefined ? `${name} closed` : `${name} open on ${subject}`}</Text>;
}

/**
The dinner sheet reads the family (`GET /people`) and the wheel the notices
(`GET /notices`), so each one mounted shows up as its own request. Each
says whether it is mounted, and with what: "closed" means mounted closed.
*/
function DinnerSheet({ subject }: SheetProperties) {
  usePeopleIds();
  return say('dinner', subject);
}

function WheelSheet({ subject }: SheetProperties) {
  useNoticeList();
  wheelGiven.push(subject);
  return say('wheel', subject);
}

const design = defineModule({
  id: 'design',
  name: 'Design',
  sheets: [
    defineSheet({ id: 'design.dinner', Component: DinnerSheet }),
    defineSheet({ id: 'design.wheel', Component: WheelSheet }),
  ],
});

function Controls() {
  const { open, close } = useOpenSheet();
  return (
    <>
      <Button
        onClick={() => {
          open('design.wheel', '3');
        }}
      >
        Open wheel
      </Button>
      <Button
        onClick={() => {
          open('design.dinner', '2026-12-23');
        }}
      >
        Open dinner
      </Button>
      <Button onClick={close}>Close</Button>
      <SheetHost />
    </>
  );
}

/**
The requests each sheet made, by the route it reads.
*/
function show(route: string, who: Parameters<typeof session>[0] = {}) {
  wheelGiven.length = 0;
  const asked = { dinner: 0, wheel: 0 };
  stubApi({
    'GET /modules': () => ({ modules: [] }),
    'GET /integrations/states': () => ({ states: [] }),
    'GET /session': () => session(who),
    'GET /people': () => {
      asked.dinner += 1;
      return { people: [] };
    },
    'GET /notices': () => {
      asked.wheel += 1;
      return { notices: [] };
    },
  });
  const { client } = renderUi(<Controls />, { route, modules: [design] });
  return { asked, client };
}

/**
Longer than a closed sheet stays mounted for its fade. The clock is the
test's, so this costs no real time.
*/
const PAST_THE_FADE = 5000;

/**
Takes the clock past the wheel's fade, then waits for it to be let go: off
the screen, and no longer reading the notices. React takes a sheet off the
screen before it lets go of what the sheet read, so the text going is not
enough.
*/
async function wheelGone(client: QueryClient) {
  await vi.advanceTimersByTimeAsync(PAST_THE_FADE);
  await waitFor(() => {
    expect(screen.queryByText(/^wheel /)).not.toBeInTheDocument();
  });
  await waitFor(() => {
    expect(client.getQueryCache().find({ queryKey: qk.notices.all() })?.getObserversCount()).toBe(
      0,
    );
  });
}

/**
Clicks on a clock that moves only when a test moves it, or as real time passes.
*/
function clicker() {
  return userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
}

describe('SheetHost', () => {
  beforeEach(() => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it.each([
    { route: '/', open: [], closed: ['dinner', 'wheel'], dinner: 0, wheel: 0 },
    {
      route: '/?sheet=design.dinner&subject=2026-12-23',
      open: ['dinner'],
      closed: ['wheel'],
      dinner: 1,
      wheel: 0,
    },
    {
      route: '/?sheet=design.wheel&subject=',
      open: ['wheel'],
      closed: ['dinner'],
      dinner: 0,
      wheel: 1,
    },
  ])(
    'mounts and asks for only the sheet $route names',
    async ({ route, open, closed, dinner, wheel }) => {
      const { asked } = show(route);
      for (const name of open) {
        expect(await screen.findByText(new RegExp(`^${name} open on`))).toBeInTheDocument();
      }
      for (const name of closed) {
        expect(screen.queryByText(new RegExp(`^${name} `))).not.toBeInTheDocument();
      }
      await waitFor(() => {
        expect(asked).toEqual({ dinner, wheel });
      });
    },
  );

  it('asks for a sheet only once it opens, and not after it has gone', async () => {
    const { asked, client } = show('/');
    const user = clicker();
    await user.click(screen.getByRole('button', { name: 'Open wheel' }));
    expect(await screen.findByText('wheel open on 3')).toBeInTheDocument();
    // Mounted closed first, so it fades in.
    expect(wheelGiven[0]).toBeUndefined();
    await user.click(screen.getByRole('button', { name: 'Close' }));
    await wheelGone(client);
    expect(asked).toEqual({ dinner: 0, wheel: 1 });
  });

  it('mounts a sheet fresh when it opens again after it has gone, and asks for what went stale', async () => {
    const { asked, client } = show('/?sheet=design.wheel&subject=3');
    const user = clicker();
    expect(await screen.findByText('wheel open on 3')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Close' }));
    await wheelGone(client);
    // Nothing shows the notices now, so marking them stale asks for nothing.
    await client.invalidateQueries();
    expect(asked.wheel).toBe(1);
    wheelGiven.length = 0;
    await user.click(screen.getByRole('button', { name: 'Open wheel' }));
    expect(await screen.findByText('wheel open on 3')).toBeInTheDocument();
    expect(wheelGiven[0]).toBeUndefined();
    await waitFor(() => {
      expect(asked.wheel).toBe(2);
    });
    expect(asked.dinner).toBe(0);
  });

  it('lets a sheet fade out while another opens', async () => {
    const { client } = show('/?sheet=design.wheel&subject=3');
    const user = clicker();
    expect(await screen.findByText('wheel open on 3')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Open dinner' }));
    expect(await screen.findByText('dinner open on 2026-12-23')).toBeInTheDocument();
    // The wheel is still there, closed, for its fade, then goes; dinner stays.
    expect(screen.getByText('wheel closed')).toBeInTheDocument();
    await wheelGone(client);
    expect(screen.getByText('dinner open on 2026-12-23')).toBeInTheDocument();
  });

  it.each([
    {
      name: 'someone signs in',
      from: {},
      to: { kind: 'pin' as const, personId: 3, role: 'kid' as const },
    },
    {
      name: 'someone signs out',
      from: { kind: 'pin' as const, personId: 1, role: 'parent' as const },
      to: {},
    },
    {
      name: 'someone else signs in',
      from: { kind: 'pin' as const, personId: 1, role: 'parent' as const },
      to: { kind: 'pin' as const, personId: 3, role: 'kid' as const },
    },
  ])(
    'closes the open sheet when $name: it was drawn for whoever was here',
    async ({ from, to }) => {
      const { client } = show('/?sheet=design.dinner&subject=2026-12-23', from);
      await waitFor(() => {
        expect(client.getQueryData(qk.session.all())).toBeDefined();
      });
      expect(await screen.findByText('dinner open on 2026-12-23')).toBeVisible();
      act(() => {
        client.setQueryData(qk.session.all(), session(to));
      });
      await waitFor(
        () => {
          expect(screen.queryByText(/^dinner /)).not.toBeInTheDocument();
        },
        { timeout: 2000 },
      );
    },
  );

  it('keeps the open sheet while the same person is here', async () => {
    const { client } = show('/?sheet=design.dinner&subject=2026-12-23', {
      kind: 'pin',
      personId: 1,
      role: 'parent',
    });
    await waitFor(() => {
      expect(client.getQueryData(qk.session.all())).toBeDefined();
    });
    expect(await screen.findByText('dinner open on 2026-12-23')).toBeVisible();
    act(() => {
      client.setQueryData(
        qk.session.all(),
        session({ kind: 'pin', personId: 1, role: 'parent', canAdmin: true }),
      );
    });
    await new Promise((done) => setTimeout(done, 1200));
    expect(screen.getByText('dinner open on 2026-12-23')).toBeVisible();
  });
});
