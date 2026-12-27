import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Button, PageBar, Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { moduleList, person, session, themes } from '@/test/wireFixtures';
import { Page } from './Page';
import { Screen } from './Screen';
import { useIdle } from './useIdle';
import { useFamily } from './useFamily';
import { useHere } from './useHere';
import { useSession } from './useSession';

// A test about time: every test here runs on fake timers and moves the clock
// by hand, so "90 seconds with nobody touching the screen" takes no time.

const SECOND = 1000;

// The made-up family: Alex is a parent with a PIN, Fi a kid without.
const ALEX = 11;
const FI = 13;
const family = [
  person({ id: ALEX, name: 'Alex', initial: 'A', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
  person({
    id: FI,
    name: 'Fi',
    initial: 'F',
    color: '#9be7b8',
    role: 'kid',
    hasPin: false,
    leftCount: 0,
  }),
];
const roleOf = (id: number) => family.find((each) => each.id === id)?.role;

/**
A wall with one session, the way the real server keeps it, and the screen's
idle seconds as the session says them.
*/
function wallServer(start: { personId?: number; deviceKind?: 'wall' | 'browser' } = {}) {
  const { deviceKind = 'wall', ...rest } = start;
  const wall: { personId?: number | undefined; idleSeconds: number } = {
    idleSeconds: 90,
    ...rest,
  };
  const log: string[] = [];
  const who = () => {
    const role = wall.personId === undefined ? undefined : roleOf(wall.personId);
    return session({
      deviceKind,
      idleSeconds: wall.idleSeconds,
      pinIdleSeconds: 300,
      ...(wall.personId !== undefined &&
        role !== undefined && { kind: 'pin', personId: wall.personId, role }),
    });
  };
  stubApi({
    'GET /session': () => who(),
    'GET /people': () => ({ people: family }),
    'GET /themes': () => themes({ active: 'everyday', shown: '', themes: [] }),
    'GET /modules': () => moduleList(),
    'GET /notices': () => ({ notices: [] }),
    'POST /session/pin': ({ body }) => {
      log.push(`pin ${body.pin}`);
      if (body.pin !== '1111') return refuse(401, 'Wrong PIN. 4 tries left.');
      wall.personId = ALEX;
      return who();
    },
    'POST /session/face': ({ body }) => {
      log.push(`face ${String(body.personId)}`);
      wall.personId = body.personId;
      return who();
    },
    'DELETE /session/pin': () => {
      log.push('left');
      wall.personId = undefined;
      return new Response(null, { status: 204 });
    },
  });
  return { wall, log };
}

/**
Says who a write would name, and asks the server who this screen is again,
as the event stream does when a setting changes.
*/
// Says whether the server has named the family yet.
function FamilySource() {
  const family = useFamily();
  return <Text>{family.status === 'ready' ? 'Family from the server' : 'No family yet'}</Text>;
}

function Probe() {
  const here = useHere();
  const asked = useSession();
  return (
    <>
      <Text>{`For ${here.forId === undefined ? 'nobody' : String(here.forId)}`}</Text>
      <FamilySource />
      <Button
        onClick={() => {
          void asked.refetch();
        }}
      >
        Ask again
      </Button>
    </>
  );
}

function renderScreen() {
  renderUi(
    <Screen active="/today" header={<PageBar title="Today" />}>
      <Probe />
    </Screen>,
    { route: '/today' },
  );
}

function renderPage(children: ReactNode) {
  renderUi(
    <Page title="Looking back">
      {children}
      <FamilySource />
    </Page>,
    { route: '/today' },
  );
}

const dock = () => within(screen.getByRole('navigation', { name: 'Screens' }));

/**
Lets the clock run for a while with nobody touching the screen.
*/
async function wait(seconds: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(seconds * SECOND);
  });
}

const user = userEvent.setup({
  advanceTimers: (delay) => {
    vi.advanceTimersByTime(delay);
  },
});

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
});

afterEach(() => {
  vi.useRealTimers();
});

function Waits({ seconds, onIdle }: { seconds: number; onIdle: () => void }) {
  useIdle(seconds, onIdle);
  return <Text>Waiting</Text>;
}

describe('useIdle', () => {
  it('fires after the idle seconds with no touch, and not before', async () => {
    const onIdle = vi.fn();
    renderUi(<Waits seconds={90} onIdle={onIdle} />);
    await wait(89);
    expect(onIdle).not.toHaveBeenCalled();
    await wait(1);
    expect(onIdle).toHaveBeenCalledOnce();
    await wait(600);
    expect(onIdle).toHaveBeenCalledOnce();
  });

  it('starts again on a touch or a key', async () => {
    const onIdle = vi.fn();
    renderUi(<Waits seconds={90} onIdle={onIdle} />);
    await wait(80);
    fireEvent.pointerDown(document.body);
    await wait(80);
    fireEvent.keyDown(document.body, { key: 'a' });
    await wait(80);
    fireEvent.wheel(document.body);
    await wait(80);
    expect(onIdle).not.toHaveBeenCalled();
    await wait(10);
    expect(onIdle).toHaveBeenCalledOnce();
  });

  it('does not wait while the seconds are not a positive number', async () => {
    const onIdle = vi.fn();
    renderUi(<Waits seconds={0} onIdle={onIdle} />);
    await wait(3600);
    expect(onIdle).not.toHaveBeenCalled();
  });
});

describe('the shell forgets who is here', () => {
  it('follows a changed number of seconds', async () => {
    const server = wallServer({ personId: ALEX });
    renderScreen();
    await screen.findByText('Family from the server');
    await user.click(dock().getByRole('button', { name: 'Fi' }));
    expect(await screen.findByText('Alex for Fi')).toBeInTheDocument();
    // A parent changes the household's idle seconds in Admin.
    server.wall.idleSeconds = 30;
    await user.click(screen.getByRole('button', { name: 'Ask again' }));
    await wait(29);
    expect(screen.getByText('Alex for Fi')).toBeInTheDocument();
    await wait(1);
    expect(screen.queryByText('Alex for Fi')).not.toBeInTheDocument();
  });

  it('holds for the long time on a page that asks to stay', async () => {
    const server = wallServer();
    renderUi(
      <Page title="Looking back" stay="long">
        <Text>The week</Text>
        <FamilySource />
      </Page>,
      { route: '/today' },
    );
    await screen.findByText('Family from the server');
    await user.click(dock().getByRole('button', { name: 'Fi' }));
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Signed in: Fi' })).toBeVisible();
    });
    // Well past the screen's 90 seconds: still here.
    await wait(299);
    expect(server.log).toEqual([`face ${String(FI)}`]);
    expect(dock().getByRole('button', { name: 'Signed in: Fi' })).toBeVisible();
    // The PIN session's 300 seconds.
    await wait(1);
    await waitFor(() => {
      expect(server.log).toEqual([`face ${String(FI)}`, 'left']);
    });
  });

  it('keeps the screen its own idle time on a page that does not ask', async () => {
    const server = wallServer();
    renderPage(<Text>The week</Text>);
    await screen.findByText('Family from the server');
    await user.click(dock().getByRole('button', { name: 'Fi' }));
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Signed in: Fi' })).toBeVisible();
    });
    await wait(90);
    await waitFor(() => {
      expect(server.log).toEqual([`face ${String(FI)}`, 'left']);
    });
  });

  it('ends acting and signs out a face session when it fires', async () => {
    const server = wallServer();
    renderScreen();
    // Alex by her own face: the pad the shell opened.
    // The sample family has the same names, so wait for the people the server sent.
    await screen.findByText('Family from the server');
    await user.click(await dock().findByRole('button', { name: 'Alex' }));
    const pad = await screen.findByRole('dialog', { name: "Alex's PIN" });
    for (const digit of '1111') {
      await user.click(within(pad).getByRole('button', { name: digit }));
    }
    await user.click(within(pad).getByRole('button', { name: 'OK' }));
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Signed in: Alex' })).toBeVisible();
    });
    await user.click(dock().getByRole('button', { name: 'Fi' }));
    expect(await screen.findByText('Alex for Fi')).toBeInTheDocument();
    await wait(90);
    await waitFor(() => {
      expect(server.log).toEqual(['pin 1111', 'left']);
    });
    await waitFor(() => {
      expect(screen.getByText('For nobody')).toBeVisible();
    });
    expect(screen.queryByText('Alex for Fi')).not.toBeInTheDocument();
    expect(screen.getByText('Tap your face')).toBeInTheDocument();
  });

  it.each([
    { kind: 'wall' as const, log: ['left'], after: undefined },
    { kind: 'browser' as const, log: [], after: ALEX },
  ])("on a $kind, a parent's own PIN session when it fires", async ({ kind, log, after }) => {
    // Alex came in by the key at the top: the shell did not open this session.
    // A wall signs out whoever is on it; a browser leaves it to the server.
    const server = wallServer({ personId: ALEX, deviceKind: kind });
    renderScreen();
    await screen.findByText('Family from the server');
    await user.click(dock().getByRole('button', { name: 'Fi' }));
    expect(await screen.findByText('Alex for Fi')).toBeInTheDocument();
    await wait(90);
    expect(screen.queryByText('Alex for Fi')).not.toBeInTheDocument();
    expect(server.log).toEqual(log);
    expect(server.wall.personId).toBe(after);
  });

  it('does nothing with nobody here', async () => {
    const server = wallServer();
    renderScreen();
    expect(await screen.findByText('For nobody')).toBeVisible();
    await wait(600);
    expect(server.log).toEqual([]);
  });
});
