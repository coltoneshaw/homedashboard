import { onlineManager } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleList, personList, session } from '@/test/wireFixtures';
import type { Push, PushSubscribe, Session } from '@/lib/wire';
import { Screen } from './Screen';

// The server's public key, base64url, and the bytes it stands for.
const KEY = 'AQIDBA';
const KEY_BYTES = [1, 2, 3, 4];
const OLD_KEY_BYTES = [9, 9, 9, 9];
const IPHONE = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15';
const IPHONE_LINE = 'To get notices: tap Share, Add to Home Screen, then open it from there.';
const DENIED_LINE = "Notices are blocked here. Turn them on in the phone's settings.";
const DENIED_WIDE = "Notices are blocked here. Turn them on in the browser's settings.";

/**
A browser that can take push: a secure page, a service worker and the Push
API, with what it was asked kept for the test to read.
*/
function pushBrowser({
  permission = 'default',
  answer = 'granted',
  held = undefined as number[] | undefined,
  shown = 0,
} = {}) {
  const subscription = (bytes: number[]) => ({
    endpoint: 'https://push.example/one',
    options: { applicationServerKey: new Uint8Array(bytes).buffer },
    toJSON: () => ({ endpoint: 'https://push.example/one', keys: { p256dh: 'pk', auth: 'au' } }),
    unsubscribe: vi.fn(() => {
      state.subscription = null;
      return Promise.resolve(true);
    }),
  });
  const closed = vi.fn();
  const state: { subscription: ReturnType<typeof subscription> | null } = {
    subscription: held === undefined ? null : subscription(held),
  };
  const pushManager = {
    getSubscription: () => Promise.resolve(state.subscription),
    subscribe: vi.fn((options: { applicationServerKey: Uint8Array }) => {
      state.subscription = subscription([...options.applicationServerKey]);
      return Promise.resolve(state.subscription);
    }),
  };
  const registration = {
    pushManager,
    getNotifications: () =>
      Promise.resolve(Array.from({ length: shown }, () => ({ close: closed }))),
  };
  const register = vi.fn(() => Promise.resolve(registration));
  const requestPermission = vi.fn(() => {
    notification.permission = answer;
    return Promise.resolve(answer);
  });
  const notification = { permission, requestPermission };
  vi.stubGlobal('isSecureContext', true);
  vi.stubGlobal('PushManager', {});
  vi.stubGlobal('Notification', notification);
  Object.defineProperty(navigator, 'serviceWorker', {
    configurable: true,
    value: {
      register,
      ready: Promise.resolve(registration),
      getRegistration: () => Promise.resolve(registration),
    },
  });
  return { state, pushManager, register, requestPermission, closed };
}

/**
The server: a person signed in on a phone unless told otherwise, phone
notices set up, and what each change was sent.
*/
function server({
  who = { deviceKind: 'browser', kind: 'pin', personId: 3, role: 'kid' },
  enabled = true,
  subscribed = false,
}: { who?: Partial<Session>; enabled?: boolean; subscribed?: boolean } = {}) {
  const sent: { put: PushSubscribe[]; deletes: number } = { put: [], deletes: 0 };
  const push = (): Push => ({
    enabled,
    ...(enabled && { publicKey: KEY }),
    thisPhone: { subscribed },
  });
  stubApi({
    'GET /session': () => session(who),
    'GET /people': () => personList(),
    'GET /modules': () => moduleList(),
    'GET /notices': () => ({ notices: [] }),
    'GET /push': push,
    'PUT /push/subscription': ({ body }) => {
      sent.put.push(body);
      subscribed = true;
      return push();
    },
    'DELETE /push/subscription': () => {
      sent.deletes += 1;
      subscribed = false;
    },
  });
  return sent;
}

function draw() {
  renderUi(
    <Screen active="/today" header={<h1>Today</h1>}>
      <p>The page</p>
    </Screen>,
    { route: '/today' },
  );
}

const dock = () => within(screen.getByRole('navigation', { name: 'Screens' }));

/**
Opens More and finds what it holds by name.
*/
async function inMore(name: string | RegExp) {
  const more = await waitFor(() => dock().getByRole('button', { name: /More pages/ }));
  await userEvent.click(more);
  return screen.findByRole('button', { name });
}

/**
Sets the window as wide as a phone, or wider, as the layout's breakpoint reads it.
*/
function atWidth(isPhone: boolean) {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => ({
      matches: isPhone && query === '(max-width: 48em)',
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
    })),
  );
}

beforeEach(() => {
  atWidth(true);
});

afterEach(() => {
  Reflect.deleteProperty(navigator, 'serviceWorker');
  vi.unstubAllGlobals();
});

describe('phone notices', () => {
  it('asks nothing until the tap, then subscribes with the server key and tells the server', async () => {
    const browser = pushBrowser();
    const sent = server();
    draw();

    const notify = await inMore('Notify this phone');
    expect(browser.requestPermission).not.toHaveBeenCalled();
    await userEvent.click(notify);

    await waitFor(() => {
      expect(sent.put).toEqual([
        { endpoint: 'https://push.example/one', keys: { p256dh: 'pk', auth: 'au' } },
      ]);
    });
    expect(browser.requestPermission).toHaveBeenCalledOnce();
    expect(browser.register).toHaveBeenCalledWith('/sw.js', { scope: '/' });
    const [options] = browser.pushManager.subscribe.mock.calls[0] ?? [];
    expect(options).toMatchObject({ userVisibleOnly: true });
    expect([...(options?.applicationServerKey ?? [])]).toEqual(KEY_BYTES);
    expect(await inMore('Stop notices on this phone')).toBeVisible();
  });

  it('stops notices: the server first, then the browser', async () => {
    const browser = pushBrowser({ permission: 'granted', held: KEY_BYTES });
    const held = browser.state.subscription;
    const sent = server({ subscribed: true });
    draw();

    await userEvent.click(await inMore('Stop notices on this phone'));

    await waitFor(() => {
      expect(held?.unsubscribe).toHaveBeenCalledOnce();
    });
    expect(sent.deletes).toBe(1);
    expect(await inMore('Notify this phone')).toBeVisible();
  });

  it.each([
    { action: 'Notify this phone', held: undefined, permission: 'default' },
    { action: 'Stop notices on this phone', held: KEY_BYTES, permission: 'granted' },
  ] as const)(
    'sends at once even when the browser thinks it is offline: $action',
    async ({ action, held, permission }) => {
      pushBrowser({ permission, held: held ? [...held] : undefined });
      const sent = server({ subscribed: held !== undefined });
      draw();
      const button = await inMore(action);
      onlineManager.setOnline(false);
      try {
        await userEvent.click(button);
        await waitFor(() => {
          expect(sent.put.length + sent.deletes).toBe(1);
        });
      } finally {
        onlineManager.setOnline(true);
      }
    },
  );

  it('offers Notify this phone again when the server key changed, and makes a new one', async () => {
    const browser = pushBrowser({ permission: 'granted', held: OLD_KEY_BYTES });
    const old = browser.state.subscription;
    const sent = server({ subscribed: true });
    draw();

    await userEvent.click(await inMore('Notify this phone'));

    await waitFor(() => {
      expect(sent.put).toHaveLength(1);
    });
    expect(old?.unsubscribe).toHaveBeenCalledOnce();
    expect(browser.pushManager.subscribe).toHaveBeenCalledOnce();
  });

  it('says nothing more when the person says no to the browser', async () => {
    const browser = pushBrowser({ answer: 'denied' });
    const sent = server();
    draw();

    await userEvent.click(await inMore('Notify this phone'));

    await waitFor(() => {
      expect(browser.requestPermission).toHaveBeenCalledOnce();
    });
    expect(browser.register).not.toHaveBeenCalled();
    expect(sent.put).toEqual([]);
  });

  it('says where to turn notices back on when this phone blocked them', async () => {
    pushBrowser({ permission: 'denied' });
    server();
    draw();

    await userEvent.click(await waitFor(() => dock().getByRole('button', { name: /More pages/ })));

    expect(await screen.findByText(DENIED_LINE)).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Notify this phone' })).not.toBeInTheDocument();
  });

  it('says device, not phone, wider than a phone', async () => {
    atWidth(false);
    pushBrowser();
    server();
    draw();
    expect(await inMore('Notify this device')).toBeVisible();
  });

  it('says where to turn notices back on in a browser wider than a phone', async () => {
    atWidth(false);
    pushBrowser({ permission: 'denied' });
    server();
    draw();

    await userEvent.click(await waitFor(() => dock().getByRole('button', { name: /More pages/ })));

    expect(await screen.findByText(DENIED_WIDE)).toBeVisible();
  });

  it('tells an iPhone in a Safari tab how to add it to the Home Screen', async () => {
    vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue(IPHONE);
    server();
    draw();

    await userEvent.click(await waitFor(() => dock().getByRole('button', { name: /More pages/ })));

    expect(await screen.findByText(IPHONE_LINE)).toBeVisible();
  });

  it.each([
    {
      name: 'a wall',
      who: { deviceKind: 'wall' } satisfies Partial<Session>,
      enabled: true,
      canPush: true,
    },
    {
      name: 'nobody signed in',
      who: { deviceKind: 'browser' } satisfies Partial<Session>,
      enabled: true,
      canPush: true,
    },
    { name: 'a server not set up', who: undefined, enabled: false, canPush: true },
    { name: 'a browser without push', who: undefined, enabled: true, canPush: false },
  ])('draws nothing for $name', async ({ who, enabled, canPush }) => {
    if (canPush) pushBrowser();
    server({ enabled, ...(who && { who }) });
    draw();

    expect(await dock().findByRole('button', { name: 'Jo' })).toBeVisible();
    const more = dock().queryByRole('button', { name: /More pages/ });
    if (more !== null) await userEvent.click(more);
    expect(screen.queryByRole('button', { name: /notices|Notify/ })).not.toBeInTheDocument();
    expect(screen.queryByText(IPHONE_LINE)).not.toBeInTheDocument();
  });

  it('closes what it has shown on this phone when the app opens', async () => {
    const browser = pushBrowser({ shown: 2 });
    server();
    draw();

    await waitFor(() => {
      expect(browser.closed).toHaveBeenCalledTimes(2);
    });
  });
});
