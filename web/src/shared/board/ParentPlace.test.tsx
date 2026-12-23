import { act, fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Form, Text } from '@/shared/ds';
import { renderModule } from '@/test/renderModule';
import { idlePhotos, session } from '@/test/wireFixtures';
import { defineModule } from './module';
import { IdleHost } from './idle/IdleHost';
import { ParentPlace } from './ParentPlace';
import { unsavedLimitSeconds } from './useIdle';

// A test about time: fake timers, moved by hand.
const SECOND = 1000;
const PIN_IDLE = 300;
const ALEX = 1;

function Console() {
  const [draft, setDraft] = useState({ key: '' });
  return (
    <ParentPlace name="Admin">
      <Text>The console</Text>
      <Form
        fields={[{ kind: 'text', key: 'key', label: 'Key' }]}
        value={draft}
        onChange={setDraft}
        onSubmit={() => undefined}
      />
    </ParentPlace>
  );
}

/**
Today as the wall draws it: its shell brings its own idle host.
*/
function Today() {
  return (
    <>
      <Text>Today</Text>
      <IdleHost />
    </>
  );
}

const consoleModule = defineModule({
  id: 'console',
  name: 'Console',
  routes: [
    { path: '/admin/*', Component: Console },
    { path: '/today', Component: Today },
    { path: '/', Component: Today },
  ],
});

/**
A screen with a parent signed in by PIN, a server that can end it, and an
empty album so the idle wall shows at once.
*/
function open(deviceKind: 'wall' | 'browser') {
  const server: { personId: number | undefined; log: string[] } = { personId: ALEX, log: [] };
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
      'GET /session': () => who(),
      'DELETE /session/pin': () => {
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
    expect(idle()).not.toBeNull();
    // A wall left Admin for Today under its photos; a browser stays where it was.
    expect(screen.queryByText('The console') === null).toBe(leaves);
    expect(screen.queryByText('Today') !== null).toBe(leaves);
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
    expect(idle()).not.toBeNull();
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
