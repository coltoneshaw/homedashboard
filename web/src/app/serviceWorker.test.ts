import { readFileSync } from 'node:fs';
import { createContext, runInContext } from 'node:vm';
import { describe, expect, it, vi } from 'vitest';

// The phone notices worker, public/sw.js, run as a phone runs it: its own
// global, a push in, a notification out.
const source = readFileSync('public/sw.js', 'utf8');
const ORIGIN = 'https://home.test';
const NEUTRAL = 'Something new on the wall.';
const TOKEN = 'AbCdEfGhIjKlMnOpQrStUv';

interface Answer {
  status?: number;
  body?: unknown;
  fails?: boolean;
}

/**
A worker with nothing else in its world: it can only call what is given here.
*/
function worker(answer: Answer = {}) {
  type Handler = (event: unknown) => void;
  const handlers: Record<string, Handler> = {};
  const shown: { title: string; options: unknown }[] = [];
  const focus = vi.fn(() => Promise.resolve());
  const openWindow = vi.fn(() => Promise.resolve());
  const windows: { url: string; focus?: () => Promise<void> }[] = [];
  const fetched = vi.fn((url: string, init: { body: string }) => {
    if (answer.fails) return Promise.reject(new TypeError('offline'));
    const status = answer.status ?? 200;
    return Promise.resolve({
      ok: status >= 200 && status < 300,
      status,
      json: () => Promise.resolve(answer.body),
      url,
      init,
    });
  });
  const self = {
    location: new URL(ORIGIN),
    addEventListener: (type: string, handler: Handler) => {
      handlers[type] = handler;
    },
    registration: {
      showNotification: (title: string, options: unknown) => {
        shown.push({ title, options });
        return Promise.resolve();
      },
    },
    clients: {
      matchAll: () => Promise.resolve(windows),
      openWindow,
    },
  };
  const context = createContext({ self, fetch: fetched, URL, JSON });
  runInContext(source, context);

  async function dispatch(type: string, event: object) {
    let waited: Promise<unknown> = Promise.resolve();
    handlers[type]?.({
      ...event,
      waitUntil: (promise: Promise<unknown>) => {
        waited = promise;
      },
    });
    await waited;
  }

  return {
    handlers,
    shown,
    fetched,
    focus,
    openWindow,
    windows,
    push: (text?: string) =>
      dispatch('push', { data: text === undefined ? null : { text: () => text } }),
    tap: () => dispatch('notificationclick', { notification: { close: vi.fn() } }),
  };
}

const payload = (token: string) => `${JSON.stringify({ v: 1, d: token })}${' '.repeat(480)}`;

describe('a push', () => {
  it('asks the wall for the line with the token in the body and shows it', async () => {
    const phone = worker({ body: { line: 'Time to leave' } });
    await phone.push(payload(TOKEN));
    expect(phone.fetched).toHaveBeenCalledTimes(1);
    const [url, init] = phone.fetched.mock.calls[0] ?? [];
    expect(url).toBe('/api/v1/push/deliveries');
    expect(init).toMatchObject({ method: 'POST', credentials: 'same-origin' });
    expect(JSON.parse(init?.body ?? '')).toEqual({ token: TOKEN });
    expect(phone.shown).toEqual([{ title: 'Time to leave', options: { tag: TOKEN } }]);
  });

  it.each([
    { case: 'the wall refuses', answer: { status: 401 } },
    { case: 'the wall is out of reach', answer: { fails: true } },
    { case: 'the answer has no line', answer: { body: {} } },
    { case: 'the line is not words', answer: { body: { line: 7 } } },
    { case: 'the line is empty', answer: { body: { line: '' } } },
    { case: 'the line is too long', answer: { body: { line: 'x'.repeat(41) } } },
  ])('shows the neutral line when $case', async ({ answer }) => {
    const phone = worker(answer);
    await phone.push(payload(TOKEN));
    expect(phone.shown).toEqual([{ title: NEUTRAL, options: { tag: TOKEN } }]);
  });

  it.each([
    { case: 'no data', text: undefined },
    { case: 'not JSON', text: 'Time to leave' },
    { case: 'words where the token goes', text: payload('Fi: your reading goal') },
    { case: 'another version', text: JSON.stringify({ v: 2, d: TOKEN }) },
    { case: 'a title beside no token', text: JSON.stringify({ v: 1, title: 'Bill due' }) },
  ])('shows the neutral line and asks nothing for $case', async ({ text }) => {
    const phone = worker({ body: { line: 'Time to leave' } });
    await phone.push(text);
    expect(phone.fetched).not.toHaveBeenCalled();
    expect(phone.shown).toEqual([{ title: NEUTRAL, options: { tag: 'wall' } }]);
  });

  it('has a push and a tap handler and nothing else: no fetch handler', () => {
    expect(Object.keys(worker().handlers).toSorted((a, b) => a.localeCompare(b))).toEqual([
      'notificationclick',
      'push',
    ]);
  });
});

describe('a tap', () => {
  it('brings forward the wall already open', async () => {
    const phone = worker();
    phone.windows.push(
      { url: 'https://elsewhere.test/', focus: vi.fn() },
      { url: `${ORIGIN}/today`, focus: phone.focus },
    );
    await phone.tap();
    expect(phone.focus).toHaveBeenCalledTimes(1);
    expect(phone.openWindow).not.toHaveBeenCalled();
  });

  it('opens the wall at its start when none is open', async () => {
    const phone = worker();
    phone.windows.push({ url: 'https://elsewhere.test/', focus: vi.fn() });
    await phone.tap();
    expect(phone.openWindow).toHaveBeenCalledWith('/');
  });
});
