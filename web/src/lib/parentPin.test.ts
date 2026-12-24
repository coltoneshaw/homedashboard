import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { refuse, stubApi } from '@/test/renderUi';
import { choreJob, health, session } from '@/test/wireFixtures';
import type { Stubs } from '@/test/stubApi';
import { api, ApiError, call, PadClosed } from './api';
import { holdLock } from './lock';
import { holdParentAsk } from './parentPin';
import type { Tried } from './parentPin';
import type { ChoreJobInput } from './wire';

const PIN = 'X-Parent-Pin';
const NEEDED = { type: 'parent_needed' };
const job: ChoreJobInput = {
  title: 'Wash the car',
  cadence: 'weekly',
  stars: 1,
  dayPart: 'anytime',
};

// What the test's server makes of each PIN: Alex's is 4821, Fi's (a kid) is 3307.
const PINS = ['4821', '1111', '3307', '9999', '5555'];

function answerFor(pin: string | null) {
  switch (pin) {
    case null: {
      return refuse(403, 'This needs a parent.', NEEDED);
    }
    case '4821': {
      return choreJob({ id: 99, title: 'Wash the car' });
    }
    case '3307': {
      return refuse(403, "That is not a parent's PIN.");
    }
    case '9999': {
      return Response.json(
        { status: 429, detail: 'Too many wrong PINs. Try again in 5 minutes.' },
        { status: 429, headers: { 'Retry-After': '300' } },
      );
    }
    case '5555': {
      return refuse(409, 'That job is already on the list.');
    }
    default: {
      return refuse(401, 'Wrong PIN. 3 tries left.');
    }
  }
}

/**
A server whose POST /chores/jobs wants a parent, keeping the X-Parent-Pin of
each request it took (null when there was none).
*/
function parentServer(more: Stubs = {}) {
  const sent: (string | null)[] = [];
  stubApi({
    'POST /chores/jobs': ({ headers }) => {
      const pin = headers.get(PIN);
      sent.push(pin);
      return answerFor(pin);
    },
    ...more,
  });
  return sent;
}

/**
A pad that types these PINs in turn, then closes. It keeps what each try said.
*/
function padTyping(...pins: string[]) {
  const pad = { asked: 0, said: [] as Tried[] };
  holdParentAsk(async (tryPin) => {
    pad.asked += 1;
    for (const pin of pins) {
      const tried = await tryPin(pin);
      pad.said.push(tried);
      if (tried.outcome === 'done') return;
    }
  });
  return pad;
}

const logs = ['log', 'info', 'warn', 'error', 'debug'] as const;
const said: unknown[][] = [];

beforeEach(() => {
  said.length = 0;
  for (const name of logs) {
    vi.spyOn(console, name).mockImplementation((...parts: unknown[]) => {
      said.push(parts);
    });
  }
});

function stored(storage: Storage): string[] {
  return Array.from({ length: storage.length }, (_, index) => {
    const key = storage.key(index) ?? '';
    return `${key}=${storage.getItem(key) ?? ''}`;
  });
}

afterEach(() => {
  // The PIN went nowhere it could be read again.
  const kept = [
    ...stored(localStorage),
    ...stored(sessionStorage),
    document.cookie,
    ...said.flat().map(String),
  ];
  for (const pin of PINS) expect(kept.join(' ')).not.toContain(pin);
  holdParentAsk();
  holdLock();
  vi.restoreAllMocks();
});

/**
What a rejected call threw, as text, the PIN's last hiding places checked.
*/
async function thrown(
  request: Promise<unknown>,
): Promise<{ status: number; message: string; name?: string }> {
  let error: unknown;
  try {
    await request;
  } catch (error_: unknown) {
    error = error_;
  }
  if (!(error instanceof Error)) throw new Error('the request went through');
  const text = [error.message, error.stack ?? '', JSON.stringify(error)].join(' ');
  for (const pin of PINS) expect(text).not.toContain(pin);
  const status = (error as Error & { status: number }).status;
  // A closed pad is told apart by its name; every other refusal is as it always was.
  return error instanceof PadClosed
    ? { status, message: error.message, name: 'PadClosed' }
    : { status, message: error.message };
}

describe("a write only a parent may make, with a parent's PIN", () => {
  it.each<{ name: string; typed: string[]; sent: (string | null)[]; said: Tried[] }>([
    {
      name: "a parent's PIN sends it again once, as the parent",
      typed: ['4821'],
      sent: [null, '4821'],
      said: [{ outcome: 'done' }],
    },
    {
      name: 'a wrong PIN says so and takes another',
      typed: ['1111', '4821'],
      sent: [null, '1111', '4821'],
      said: [{ outcome: 'again', sentence: 'Wrong PIN. 3 tries left.' }, { outcome: 'done' }],
    },
    {
      name: "a kid's own PIN says it is not a parent's and takes another",
      typed: ['3307', '4821'],
      sent: [null, '3307', '4821'],
      said: [{ outcome: 'again', sentence: "That is not a parent's PIN." }, { outcome: 'done' }],
    },
  ])('$name', async ({ typed, sent, said }) => {
    const requests = parentServer();
    const pad = padTyping(...typed);
    await expect(api('POST /chores/jobs', { body: job })).resolves.toMatchObject({ id: 99 });
    expect(requests).toEqual(sent);
    expect(pad).toEqual({ asked: 1, said });
  });

  it.each<{ name: string; typed: string[]; sent: (string | null)[]; said: Tried[] }>([
    { name: 'closing the pad', typed: [], sent: [null], said: [] },
    {
      name: 'closing it after a wrong PIN',
      typed: ['1111'],
      sent: [null, '1111'],
      said: [{ outcome: 'again', sentence: 'Wrong PIN. 3 tries left.' }],
    },
    {
      name: 'a screen that takes no PIN for a while, however many are typed after',
      typed: ['9999', '4821', '4821'],
      sent: [null, '9999'],
      said: [
        { outcome: 'stop', sentence: 'Too many wrong PINs. Try again in 5 minutes.' },
        { outcome: 'stop', sentence: 'Too many wrong PINs. Try again in 5 minutes.' },
        { outcome: 'stop', sentence: 'Too many wrong PINs. Try again in 5 minutes.' },
      ],
    },
  ])('$name says nothing: the caller gets a closed pad', async ({ typed, sent, said }) => {
    const requests = parentServer();
    const pad = padTyping(...typed);
    await expect(thrown(api('POST /chores/jobs', { body: job }))).resolves.toEqual({
      status: 403,
      message: '',
      name: 'PadClosed',
    });
    expect(requests).toEqual(sent);
    expect(pad).toEqual({ asked: 1, said });
  });

  it("gives the caller the write's own refusal once a parent's PIN let it through", async () => {
    const requests = parentServer();
    padTyping('5555');
    await expect(thrown(api('POST /chores/jobs', { body: job }))).resolves.toEqual({
      status: 409,
      message: 'That job is already on the list.',
    });
    expect(requests).toEqual([null, '5555']);
  });

  it('gives the caller the refusal when there is no pad to ask', async () => {
    const requests = parentServer();
    await expect(thrown(api('POST /chores/jobs', { body: job }))).resolves.toMatchObject({
      status: 403,
    });
    expect(requests).toEqual([null]);
  });

  it('asks once for each write, and each PIN goes with its own write only', async () => {
    const requests = parentServer();
    const pad = padTyping('4821');
    await Promise.all([
      api('POST /chores/jobs', { body: job }),
      api('POST /chores/jobs', { body: job }),
    ]);
    expect(pad.asked).toBe(2);
    expect(requests.filter((pin) => pin !== null)).toEqual(['4821', '4821']);
    expect(requests).toHaveLength(4);
  });
});

describe('when the pad goes away', () => {
  it('closes the write the pad was shown for, and settles one waiting its turn with its refusal', async () => {
    const requests = parentServer();
    // The pad is asked about the first write and is gone before it answers.
    let shown = 0;
    let leave: (() => void) | undefined;
    holdParentAsk(
      () =>
        new Promise<void>((resolve) => {
          shown += 1;
          leave = resolve;
        }),
    );
    const first = thrown(api('POST /chores/jobs', { body: job }));
    const second = thrown(api('POST /chores/jobs', { body: job }));
    await vi.waitFor(() => {
      expect(shown).toBe(1);
    });
    holdParentAsk();
    leave?.();
    await expect(first).resolves.toEqual({ status: 403, message: '', name: 'PadClosed' });
    await expect(second).resolves.toEqual({ status: 403, message: 'This needs a parent.' });
    expect(shown).toBe(1);
    expect(requests).toEqual([null, null]);
  });
});

describe('where a PIN is never asked for or sent', () => {
  // Each server answers the way only a parent's PIN would undo, and keeps what it was sent.
  type Server = (answer: (headers: Headers) => Response) => Stubs;
  const needed = () => refuse(403, 'This needs a parent.', NEEDED);
  it.each<{ name: string; call: () => Promise<unknown>; server: Server; refusal?: Response }>([
    {
      name: 'a read',
      call: () => api('GET /health'),
      server: (answer) => ({ 'GET /health': ({ headers }) => answer(headers) }),
    },
    {
      name: 'signing in',
      call: () => api('POST /session/pin', { body: { pin: '4821', parentOnly: true } }),
      server: (answer) => ({ 'POST /session/pin': ({ headers }) => answer(headers) }),
    },
    {
      name: 'signing out',
      call: () => api('DELETE /session/pin'),
      server: (answer) => ({ 'DELETE /session/pin': ({ headers }) => answer(headers) }),
    },
    {
      name: 'setup',
      call: () =>
        api('POST /session/setup', {
          body: { setupCode: 'x', pin: '4821', deviceName: 'Kitchen', kind: 'wall' },
        }),
      server: (answer) => ({ 'POST /session/setup': ({ headers }) => answer(headers) }),
    },
    {
      name: 'claiming a screen',
      call: () =>
        api('POST /devices/claims', { body: { code: 'ABCD-EFGH', name: 'Kitchen', kind: 'wall' } }),
      server: (answer) => ({ 'POST /devices/claims': ({ headers }) => answer(headers) }),
    },
    {
      name: 'a 403 without the type',
      call: () => api('POST /chores/jobs', { body: job }),
      server: (answer) => ({ 'POST /chores/jobs': ({ headers }) => answer(headers) }),
      refusal: refuse(403, 'This needs a parent.'),
    },
    {
      name: 'a 403 that names it some other way',
      call: () => api('POST /chores/jobs', { body: job }),
      server: (answer) => ({ 'POST /chores/jobs': ({ headers }) => answer(headers) }),
      refusal: refuse(403, 'This needs a parent.', { code: 'parent_needed' }),
    },
  ])('$name: the refusal as it came', async ({ call, server, refusal }) => {
    const carried: (string | null)[] = [];
    stubApi(
      server((headers) => {
        carried.push(headers.get(PIN));
        return refusal ?? needed();
      }),
    );
    const pad = padTyping('4821');
    await expect(thrown(call())).resolves.toEqual({ status: 403, message: 'This needs a parent.' });
    expect(pad.asked).toBe(0);
    expect(carried).toEqual([null]);
  });

  it('locking the screen is a parent write like any other', async () => {
    const carried: (string | null)[] = [];
    stubApi({
      'PUT /session/lock': ({ headers }) => {
        const pin = headers.get(PIN);
        carried.push(pin);
        return pin === '4821' ? session({ isLocked: true }) : refuse(403, 'No.', NEEDED);
      },
    });
    padTyping('4821');
    await api('PUT /session/lock', { body: { isLocked: true } });
    expect(carried).toEqual([null, '4821']);
  });

  it('a read that comes after carries nothing', async () => {
    const reads: (string | null)[] = [];
    parentServer({
      'GET /health': ({ headers }) => {
        reads.push(headers.get(PIN));
        return health({ status: 'ok' });
      },
    });
    padTyping('4821');
    await api('POST /chores/jobs', { body: job });
    await api('GET /health');
    expect(reads).toEqual([null]);
  });
});

describe('beside the kid lock', () => {
  type Reply = 'locked' | 'needed' | 'byPin';
  const reply = (kind: Reply | undefined, pin: string | null): Response | object => {
    if (kind === 'locked') return refuse(423, 'This screen is locked.');
    if (kind === 'needed') return refuse(403, 'This needs a parent.', NEEDED);
    if (kind === 'byPin') return answerFor(pin);
    return refuse(500, 'asked too often');
  };
  it.each<{ name: string; replies: Reply[]; lockAsked: number }>([
    {
      name: 'a write that meets the lock, then wants a parent, asks each once',
      replies: ['locked', 'needed', 'byPin'],
      lockAsked: 1,
    },
    {
      name: 'a write that wants a parent, then meets the lock, asks no more',
      replies: ['needed', 'locked'],
      lockAsked: 0,
    },
  ])('$name', async ({ replies, lockAsked }) => {
    const carried: (string | null)[] = [];
    stubApi({
      'POST /chores/jobs': ({ headers }) => {
        const pin = headers.get(PIN);
        carried.push(pin);
        const answer = reply(replies[carried.length - 1], pin);
        return answer instanceof Response ? answer : choreJob({ id: 99 });
      },
    });
    let asked = 0;
    holdLock(true, () => {
      asked += 1;
      return Promise.resolve(() => Promise.resolve());
    });
    const pad = padTyping('4821');
    try {
      await api('POST /chores/jobs', { body: job });
    } catch {
      // The second row ends refused; what was sent is the point.
    }
    expect(carried).toHaveLength(replies.length);
    expect(asked).toBe(lockAsked);
    expect(pad.asked).toBe(1);
    expect(carried.filter((pin) => pin !== null)).toEqual(['4821']);
  });
});

describe('a kid-lock pad closed without a PIN', () => {
  it('says nothing: the caller gets a closed pad, and the write is sent once', async () => {
    let sent = 0;
    stubApi({
      'POST /chores/jobs': () => {
        sent += 1;
        return refuse(423, 'This screen is locked.');
      },
    });
    let asked = 0;
    holdLock(true, () => {
      asked += 1;
      return Promise.resolve(undefined);
    });
    await expect(thrown(api('POST /chores/jobs', { body: job }))).resolves.toEqual({
      status: 423,
      message: '',
      name: 'PadClosed',
    });
    expect({ sent, asked }).toEqual({ sent: 1, asked: 1 });
  });

  it("gives the screen's own sentence when no pad could be put up", async () => {
    stubApi({ 'POST /chores/jobs': () => refuse(423, 'This screen is locked.') });
    holdLock(true);
    await expect(thrown(api('POST /chores/jobs', { body: job }))).resolves.toEqual({
      status: 423,
      message: 'This screen is locked.',
    });
  });
});

describe('a write that never asks (willAsk: false)', () => {
  it.each([
    { name: 'a locked screen', refusal: () => refuse(423, 'This screen is locked.'), status: 423 },
    {
      name: 'a write only a parent may make',
      refusal: () => refuse(403, 'This needs a parent.', NEEDED),
      status: 403,
    },
  ])('throws $name as a plain refusal and opens no pad', async ({ refusal, status }) => {
    let sent = 0;
    stubApi({
      'POST /chores/jobs': () => {
        sent += 1;
        return refusal();
      },
    });
    let lockAsked = 0;
    holdLock(true, () => {
      lockAsked += 1;
      return Promise.resolve(() => Promise.resolve());
    });
    const pad = padTyping('4821');
    let error: unknown;
    try {
      await call('POST /chores/jobs', { body: job }, { willAsk: false });
    } catch (error_) {
      error = error_;
    }
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ status });
    expect(sent).toBe(1);
    expect(lockAsked).toBe(0);
    expect(pad.asked).toBe(0);
  });
});
