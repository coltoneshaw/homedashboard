import { act, fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useEffect, useState } from 'react';
import { Navigate } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Button, Form, Text } from '@/shared/ds';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { idlePhotos, personList, session } from '@/test/wireFixtures';
import { defineModule } from './module';
import { HereHost } from './HereHost';
import { IdleSeat } from './idle/IdleSeat';
import { ParentPlace } from './ParentPlace';
import { unsavedLimitSeconds } from './useIdle';
import { leaveAgainMs, touchLeaveMs } from './leaving';

// A test about time: fake timers, moved by hand.
const SECOND = 1000;
const PIN_IDLE = 300;
// The session fixture's idle seconds on Today.
const WALL_IDLE = 90;
const ALEX = 1;

function Console() {
  const [draft, setDraft] = useState({ key: '' });
  const [isOpen, setIsOpen] = useState(true);
  return (
    <ParentPlace name="Admin">
      <Text>The console</Text>
      <Button
        onClick={() => {
          setIsOpen(false);
        }}
      >
        Close the form
      </Button>
      {isOpen ? (
        <Form
          fields={[{ kind: 'text', key: 'key', label: 'Key' }]}
          value={draft}
          onChange={setDraft}
          onSubmit={() => undefined}
        />
      ) : null}
    </ParentPlace>
  );
}

/**
Today as the wall draws it: its shell brings its own hosts.
*/
const mounts = { today: 0 };

function Today() {
  useEffect(() => {
    mounts.today += 1;
  }, []);
  return (
    <>
      <Text>Today</Text>
      <IdleSeat />
      <HereHost />
    </>
  );
}

const consoleModule = defineModule({
  id: 'console',
  name: 'Console',
  routes: [
    { path: '/admin/*', Component: Console },
    { path: '/today', Component: Today },
    // As the app does: the start is Today.
    { path: '/', Component: () => <Navigate to="/today" replace /> },
  ],
});

/**
A screen with a parent signed in by PIN, a server that can end it, and an
empty album so the idle wall shows at once.
*/
/**
Never answers: a server the screen cannot reach.
*/
const away = () => new Promise<never>(() => undefined);

function open(deviceKind: 'wall' | 'browser', { failedSignOuts = 0, failing = 'refuses' } = {}) {
  const server: {
    personId: number | undefined;
    log: string[];
    peopleReads: number;
    // How the server answers a sign-out: it goes through, it refuses (it
    // answers but keeps the session), or it cannot be reached at all.
    answer: 'through' | 'refuses' | 'away';
  } = { personId: ALEX, log: [], peopleReads: 0, answer: 'through' };
  let failures = failedSignOuts;
  const who = () =>
    session({
      deviceKind,
      pinIdleSeconds: PIN_IDLE,
      ...(server.personId === undefined
        ? { kind: 'device', canAdmin: false }
        : { kind: 'pin', canAdmin: true, personId: server.personId, role: 'parent' }),
    });
  renderModule(consoleModule, {
    at: '/admin',
    api: {
      'GET /session': () => (server.answer === 'away' ? away() : who()),
      'GET /people': () => {
        server.peopleReads += 1;
        return personList();
      },
      'DELETE /session/pin': () => {
        if (failures > 0 || server.answer !== 'through') {
          failures -= 1;
          server.log.push('failed');
          return failing === 'away' || server.answer === 'away'
            ? away()
            : refuse(503, 'The server is busy.');
        }
        server.log.push('left');
        server.personId = undefined;
        return new Response(null, { status: 204 });
      },
      'GET /idle/photos': () => idlePhotos({ state: 'notFound', photos: [] }),
    },
  });
  return server;
}

async function wait(seconds: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(seconds * SECOND);
  });
}

const idle = () => screen.queryByRole('region', { name: 'Idle wall' });

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  mounts.today = 0;
});
afterEach(() => {
  vi.useRealTimers();
});

describe('a parent in Admin, nobody touching it', () => {
  it.each([
    { kind: 'wall' as const, log: ['left'], leaves: true },
    { kind: 'browser' as const, log: [], leaves: false },
  ])('on a $kind, after a PIN session’s idle time', async ({ kind, log, leaves }) => {
    const server = open(kind);
    expect(await screen.findByText('The console')).toBeVisible();
    await wait(PIN_IDLE - 1);
    expect(idle()).toBeNull();
    await wait(2);
    expect(server.log).toEqual(log);
    // Only a wall has photos; a browser in Admin stays as it is.
    expect(idle() !== null).toBe(leaves);
    // A wall left Admin for Today under its photos; a browser stays where it was.
    expect(screen.queryByText('The console') === null).toBe(leaves);
    expect(screen.queryByText('Today') !== null).toBe(leaves);
    // Today is drawn once and stays: nothing moves the wall again under its photos.
    await wait(30);
    expect(mounts.today).toBe(leaves ? 1 : 0);
    expect(idle() !== null).toBe(leaves);
  });
});

const [first = 0] = leaveAgainMs;

/**
Opens a wall in Admin and waits for its idle sign-out.
*/
async function idleOut(options: Parameters<typeof open>[1] = {}) {
  const server = open('wall', options);
  expect(await screen.findByText('The console')).toBeVisible();
  await wait(PIN_IDLE + 1);
  return server;
}

const touch = () => {
  fireEvent.click(screen.getByRole('button', { name: 'Open the wall' }));
};

describe('a sign-out the server did not get', () => {
  it('ends when the server confirms it', async () => {
    const server = await idleOut({ failedSignOuts: 1 });
    expect(server.log).toEqual(['failed']);
    await wait(first / SECOND);
    expect(server.log).toEqual(['failed', 'left']);
    touch();
    // The photos lift once the page under them has its first answers. Those
    // are read off the real event loop, not the fake clock: wait for the wake,
    // not for a time.
    await vi.waitFor(() => {
      expect(idle()).toBeNull();
    });
    expect(screen.getByText('Today')).toBeVisible();
  });

  it('ends when the server says nobody is signed in', async () => {
    const server = await idleOut({ failedSignOuts: 1000 });
    // The server's own PIN idle time ends the session; the next answer says so.
    server.personId = undefined;
    await wait(16);
    touch();
    // As above: wait for the wake, not for a time.
    await vi.waitFor(() => {
      expect(idle()).toBeNull();
    });
    expect(screen.getByText('Today')).toBeVisible();
  });

  it('is asked again past any count', async () => {
    const server = await idleOut({ failedSignOuts: 1000 });
    for (let step = 0; step < 60; step += 1) await wait(30);
    expect(server.log.length).toBeGreaterThan(50);
    expect(idle()).not.toBeNull();
  });

  it('asks for nothing the parent may see while it is on its way', async () => {
    const server = await idleOut({ failedSignOuts: 1000 });
    const reads = server.peopleReads;
    for (let step = 0; step < 10; step += 1) await wait(30);
    expect(server.peopleReads).toBe(reads);
    server.personId = undefined;
    await wait(16);
    // Over: the screen reads again, as itself.
    expect(server.peopleReads).toBeGreaterThan(reads);
  });
});

describe('a touch while a sign-out is on its way', () => {
  it('asks for it again at once, and keeps the photos up while the server refuses', async () => {
    const server = await idleOut({ failedSignOuts: 1000 });
    const asked = server.log.length;
    const reads = server.peopleReads;
    touch();
    await wait(0);
    expect(server.log.length).toBe(asked + 1);
    expect(idle()).not.toBeNull();
    expect(screen.getByText('Signing out. One moment.')).toHaveAttribute('role', 'status');
    expect(server.peopleReads).toBe(reads);
  });

  it('wakes the wall once the sign-out goes through on the touch', async () => {
    const server = await idleOut({ failedSignOuts: 1 });
    expect(server.log).toEqual(['failed']);
    touch();
    // The photos lift once the sign-out is through and the page under them has
    // its first answers: a few turns, not one.
    await vi.waitFor(() => {
      expect(idle()).toBeNull();
    });
    expect(server.log).toEqual(['failed', 'left']);
    expect(screen.getByText('Today')).toBeVisible();
  });

  it('wakes the wall from the photos when the server cannot be reached', async () => {
    const server = await idleOut({ failedSignOuts: 1, failing: 'away' });
    server.answer = 'away';
    const reads = server.peopleReads;
    touch();
    await wait(touchLeaveMs / SECOND + 1);
    // The photos lift a turn after the touch's answer.
    await wait(1);
    expect(idle()).toBeNull();
    expect(screen.getByText('Today')).toBeVisible();
    // Nothing can be read: the people were never asked for again.
    expect(server.peopleReads).toBe(reads);
  });
});

describe('unsaved text in Admin on a wall', () => {
  it('holds the idle until the cap, and the text goes with the sign-out', async () => {
    const server = open('wall');
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await user.type(await screen.findByRole('textbox', { name: 'Key' }), 'half a key');
    await wait(PIN_IDLE + 10);
    expect(server.log).toEqual([]);
    expect(idle()).toBeNull();
    await wait(unsavedLimitSeconds - PIN_IDLE - 10);
    expect(server.log).toEqual(['left']);
    expect(screen.queryByRole('textbox', { name: 'Key' })).toBeNull();
    // The sign-out answers at once here, so Today is under the wall before the
    // photos' own timer (due the same second) runs, and it waits Today's seconds
    // again. A real server answers after that timer has run.
    await wait(WALL_IDLE);
    expect(idle()).not.toBeNull();
  });

  it('lets go when the form closes', async () => {
    const server = open('wall');
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await user.type(await screen.findByRole('textbox', { name: 'Key' }), 'half a key');
    await user.click(screen.getByRole('button', { name: 'Close the form' }));
    await wait(PIN_IDLE + 1);
    expect(server.log).toEqual(['left']);
  });

  it('goes with the session when the server ends it first', async () => {
    // Typing writes nothing, so the server's own idle time can end the
    // session before the cap: the wall goes to Today and the text goes.
    const server = open('wall');
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await user.type(await screen.findByRole('textbox', { name: 'Key' }), 'half a key');
    await wait(PIN_IDLE - 10);
    server.personId = undefined;
    await wait(16);
    expect(await screen.findByText('Today')).toBeVisible();
    expect(screen.queryByRole('textbox', { name: 'Key' })).toBeNull();
  });

  it('starts the cap again on a touch', async () => {
    const server = open('wall');
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await user.type(await screen.findByRole('textbox', { name: 'Key' }), 'half a key');
    await wait(unsavedLimitSeconds - 10);
    fireEvent.pointerDown(document.body);
    await wait(unsavedLimitSeconds - 10);
    expect(server.log).toEqual([]);
    await wait(20);
    expect(server.log).toEqual(['left']);
  });
});

describe('the parent gone while a screen is in Admin', () => {
  it.each([
    { kind: 'wall' as const, shows: 'Today' },
    { kind: 'browser' as const, shows: 'Admin needs a parent' },
  ])('on a $kind, shows $shows', async ({ kind, shows }) => {
    const server = open(kind);
    expect(await screen.findByText('The console')).toBeVisible();
    // The server's own limit ended the session; the screen asks again soon.
    server.personId = undefined;
    await wait(16);
    expect(await screen.findByText(shows)).toBeVisible();
    expect(screen.queryByText('The console')).toBeNull();
  });
});
