import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { PageBar, Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { person, session } from '@/test/wireFixtures';
import type { Notice, NoticeList, Session } from '@/lib/wire';
import { PinAsk } from './PinAsk';
import { Screen } from './Screen';
import { useStartPin } from './useSession';

/**
Fi's PIN pad beside the parent's page, as any screen that asks her draws it.
*/
function FiPad() {
  const start = useStartPin();
  return (
    <section aria-label="Fi's PIN">
      <PinAsk start={start} who={{ personId: 3 }} />
    </section>
  );
}

const parentsOnly: Notice = {
  id: 7,
  type: 'admin.pinDayFull',
  module: 'admin',
  subject: '2',
  kind: 'standing',
  level: 'urgent',
  title: 'Kitchen: 20 wrong PINs today',
  detail: 'PIN sign-in is locked on this screen.',
  count: 1,
  createdAt: '2026-12-14T08:00:00Z',
};

/**
How the server answers notices once the parent is gone: held back (the
refetch still running) or refused (the refetch failed). Either way the
parent's notice must not be on screen: a screen that only marked it stale
would still draw it.
*/
type Afterwards = 'held' | 'fails';

/**
A server that answers notices by reader, as #434 has it: a parent is sent
the parents-only notice; anyone else is answered as `afterwards` says.
*/
function wallServer(afterwards: Afterwards) {
  type Who = 'parent' | 'kid' | 'wall';
  const wall = { who: 'parent' as Who, noticeReads: 0 };
  const sessions: Record<Who, Partial<Session>> = {
    parent: { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' },
    kid: { kind: 'pin', canAdmin: false, personId: 3, role: 'kid' },
    wall: {},
  };
  const sessionNow = () => session(sessions[wall.who]);
  stubApi({
    'GET /session': () => sessionNow(),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /modules': () => ({ modules: [] }),
    'GET /notices': () => {
      wall.noticeReads += 1;
      if (wall.who === 'parent') return { notices: [parentsOnly] };
      return afterwards === 'held'
        ? new Promise<NoticeList>(() => undefined)
        : refuse(500, 'internal error');
    },
    'GET /people': () => ({
      people: [
        person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
        person({ id: 3, name: 'Fi', color: '#9be7b8', role: 'kid', leftCount: 0 }),
      ],
    }),
    'DELETE /session/pin': () => {
      wall.who = 'wall';
      return new Response(null, { status: 204 });
    },
    'PUT /session/lock': ({ body }) => session({ isLocked: body.isLocked }),
    'POST /session/pin': ({ body }) => {
      if (body.personId !== 3 || body.pin !== '2580') return refuse(401, 'Wrong PIN.');
      wall.who = 'kid';
      return sessionNow();
    },
  });
  return wall;
}

type Wall = ReturnType<typeof wallServer>;

const ways: { name: string; leave: (wall: Wall) => Promise<void> }[] = [
  {
    name: 'they sign out',
    leave: async () => {
      await userEvent.click(
        screen.getByRole('button', { name: 'A parent is signed in. Sign out' }),
      );
    },
  },
  {
    name: 'their PIN runs out',
    leave: async (wall) => {
      // The server ends it on its clock; the screen hears at its next ask.
      wall.who = 'wall';
      await act(async () => {
        await vi.advanceTimersByTimeAsync(16_000);
      });
    },
  },
  {
    name: 'they lock the screen',
    leave: async () => {
      await userEvent.click(screen.getByRole('button', { name: 'Lock this screen' }));
    },
  },
  {
    name: 'a kid signs in over them',
    leave: async () => {
      const pad = within(screen.getByRole('region', { name: "Fi's PIN" }));
      for (const digit of '2580') await userEvent.click(pad.getByRole('button', { name: digit }));
    },
  },
];

afterEach(() => {
  vi.useRealTimers();
});

describe('what a parent was sent, once they are gone', () => {
  it.each(
    ways.flatMap((way) =>
      (['held', 'fails'] as const).map((afterwards) => ({ ...way, afterwards })),
    ),
  )(
    'a parents-only notice is gone when $name, the wall answer $afterwards',
    async ({ leave, afterwards }) => {
      vi.useFakeTimers({ shouldAdvanceTime: true });
      const wall = wallServer(afterwards);
      renderUi(
        <Screen active="/today" header={<PageBar title="Today" />}>
          <Text>Alex&apos;s page</Text>
          <FiPad />
        </Screen>,
        { route: '/today' },
      );
      expect(await screen.findByText('Kitchen: 20 wrong PINs today')).toBeVisible();
      const readsBefore = wall.noticeReads;
      await leave(wall);
      await waitFor(() => {
        expect(wall.noticeReads).toBeGreaterThan(readsBefore);
      });
      expect(wall.who).not.toBe('parent');
      // Gone while the wall's answer is held, or after it failed: dropped, not merely stale.
      await waitFor(() => {
        expect(screen.queryByText('Kitchen: 20 wrong PINs today')).toBeNull();
      });
      expect(screen.queryByRole('region', { name: 'Alerts' })).toBeNull();
    },
  );
});
