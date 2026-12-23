import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { PageBar } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { person, session } from '@/test/wireFixtures';
import type { Notice } from '@/lib/wire';
import { Screen } from './Screen';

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
A server that answers notices by reader, as #434 has it: a parent is sent the
parents-only notice, the wall is not.
*/
function wallServer() {
  const wall = { isParent: true, noticeReads: 0 };
  stubApi({
    'GET /session': () =>
      session(wall.isParent ? { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' } : {}),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /modules': () => ({ modules: [] }),
    'GET /notices': () => {
      wall.noticeReads += 1;
      return { notices: wall.isParent ? [parentsOnly] : [] };
    },
    'GET /people': () => ({
      people: [
        person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
        person({ id: 3, name: 'Fi', color: '#9be7b8', role: 'kid', leftCount: 0 }),
      ],
    }),
    'DELETE /session/pin': () => {
      wall.isParent = false;
      return new Response(null, { status: 204 });
    },
  });
  return wall;
}

afterEach(() => {
  vi.useRealTimers();
});

describe('what a parent was sent, once they are gone', () => {
  it.each([
    {
      name: 'they sign out',
      leave: async (wall: { isParent: boolean }) => {
        await userEvent.click(
          screen.getByRole('button', { name: 'A parent is signed in. Sign out' }),
        );
        expect(wall.isParent).toBe(false);
      },
    },
    {
      name: 'their PIN runs out',
      leave: async (wall: { isParent: boolean }) => {
        // The server ends it on its clock; the screen hears at its next ask.
        wall.isParent = false;
        await act(async () => {
          await vi.advanceTimersByTimeAsync(16_000);
        });
      },
    },
  ])('a parents-only notice is gone when $name, without a reload', async ({ leave }) => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const wall = wallServer();
    renderUi(
      <Screen active="/today" header={<PageBar title="Today" />}>
        {null}
      </Screen>,
      { route: '/today' },
    );
    expect(await screen.findByText('Kitchen: 20 wrong PINs today')).toBeVisible();
    const readsBefore = wall.noticeReads;
    await leave(wall);
    await waitFor(() => {
      expect(screen.queryByText('Kitchen: 20 wrong PINs today')).toBeNull();
    });
    // Asked again as the wall, not merely hidden.
    expect(wall.noticeReads).toBeGreaterThan(readsBefore);
    expect(screen.queryByRole('region', { name: 'Alerts' })).toBeNull();
  });
});
