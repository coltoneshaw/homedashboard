import { QueryClient } from '@tanstack/react-query';
import { act, fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { Navigate, Route, Routes } from 'react-router';
import type * as RouterTypes from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { qk } from '@/lib/queryKeys';
import type { Notice } from '@/lib/wire';
import { Button } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { useTestDinner } from '@/test/useTestDinner';
import { AlertHost } from '../AlertHost';
import { IdleHost } from './IdleHost';
import { whenCovered } from './idleState';
import { IdleRoot, IdleSeat } from './IdleSeat';
import type { IdleAlbum } from './IdleScreen';
import { everyPace, slots } from './collage';
import { motion } from './motion';
import type { Photo, Shape } from './collage';

const album = vi.hoisted((): { current: IdleAlbum; isHeldBack: boolean } => ({
  current: { kind: 'loading' },
  isHeldBack: false,
}));
// A page that arrives late: while `isHeldAway`, the wall's trip to Today does not happen.
const route = vi.hoisted(() => ({ isHeldAway: false }));
vi.mock('react-router', async (original) => {
  const real = await original<typeof RouterTypes>();
  return {
    ...real,
    useNavigate: () => {
      const go = real.useNavigate();
      return (...asked: Parameters<typeof go>) => (route.isHeldAway ? undefined : go(...asked));
    },
  };
});
vi.mock('./useIdleAlbum', () => ({
  useIdleAlbum: (_isIdle: boolean, isHeldBack = false) => {
    album.isHeldBack = isHeldBack;
    return album.current;
  },
}));

// A test about time: fake timers, moved by hand.
const SECOND = 1000;
const IDLE = 90;
const SLOW_ANSWER_MS = 3000;
// The wake's own cap (WAKE_WAITS_MS), with room.
const WAKE_CAP_MS = 4000;

function make(shape: Shape, count: number): Photo[] {
  return Array.from({ length: count }, (_, index) => ({
    id: `${shape}${String(index)}`,
    shape,
    url: `/api/v1/idle/photos/${shape}${String(index)}/image`,
    color: '#445566',
  }));
}

function photos(): Photo[] {
  return [...make('wide', 9), ...make('tall', 6), ...make('square', 9)];
}

/**
Reads something nobody has read yet, as a page does: its first answer is the page's first load.
*/
function Reader() {
  useTestDinner();
  return null;
}

function Wall() {
  const [pressed, setPressed] = useState(0);
  const [isLoaded, setIsLoaded] = useState(false);
  return (
    <>
      <Button
        onClick={() => {
          setIsLoaded(true);
        }}
      >
        Page under the idle screen loads
      </Button>
      {isLoaded ? <Reader /> : null}
      <Button
        onClick={() => {
          setPressed((n) => n + 1);
        }}
      >
        Under the idle screen
      </Button>
      <p>Pressed {pressed}</p>
      <IdleHost />
      <AlertHost />
    </>
  );
}

function serve(overrides: Parameters<typeof session>[0] = {}, notices: unknown[] = []) {
  stubApi({
    'GET /session': () => session({ idleSeconds: IDLE, ...overrides }),
    'GET /notices': () => ({ notices: notices as Notice[] }),
  });
}

// How long the photos take to deal in and cover the screen.
const dealt = slots.length * motion.dealStaggerMs + motion.dealMs;

async function goIdle() {
  await screen.findByRole('button', { name: 'Under the idle screen' });
  await act(async () => {
    await vi.advanceTimersByTimeAsync((IDLE + 1) * SECOND);
  });
}

function sources() {
  return [...document.querySelectorAll('[data-slot]')].map((slot) =>
    [...slot.querySelectorAll('img')].at(-1)?.getAttribute('src'),
  );
}

function bigSource() {
  return [...(document.querySelector('[data-slot="big"]')?.querySelectorAll('img') ?? [])]
    .at(-1)
    ?.getAttribute('src');
}

const idle = () => screen.queryByRole('region', { name: 'Idle wall' });

/**
Hides or shows the tab, as the browser says it.
*/
function setShown(isShown: boolean) {
  Object.defineProperty(document, 'visibilityState', {
    configurable: true,
    get: () => (isShown ? 'visible' : 'hidden'),
  });
  act(() => {
    document.dispatchEvent(new Event('visibilitychange'));
  });
}

/**
Mantine's overlay layer, where the idle screen is drawn. jsdom cannot resolve
its variable.
*/
const MANTINE_OVERLAY = 400;

/**
How high an element is drawn, from the compiled CSS.
*/
function depth(element: Element) {
  return Number(getComputedStyle(element).zIndex);
}

async function wait(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

/**
Media queries that answer yes: the rest answer no.
*/
function prefer(...yes: string[]) {
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: yes.includes(query),
    media: query,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    addListener: vi.fn(),
    removeListener: vi.fn(),
  }));
}

function bigSlot() {
  const slot = document.querySelector<HTMLElement>('[data-slot="big"]');
  if (!slot) throw new Error('no big slot');
  return slot;
}

/**
The slot that changed between two lists of sources.
*/
function changedSlot(before: (string | null | undefined)[]) {
  const after = sources();
  const index = after.findIndex((source, at) => source !== before[at]);
  return [...document.querySelectorAll<HTMLElement>('[data-slot]')][index];
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  album.current = { kind: 'photos', photos: photos(), pace: everyPace, dimPercent: 100 };
});
afterEach(() => {
  vi.useRealTimers();
  Reflect.deleteProperty(HTMLImageElement.prototype, 'decode');
});

/**
How a picture comes in: ready at once, slow (ready after three seconds),
never, or failing.
*/
type Arrival = 'ready' | 'slow' | 'never' | 'fails';
const SLOW = 3 * SECOND;

/**
Stands in for the browser's decoding: `rule` says how each picture arrives,
by its address and the order it was first asked for (0 is the first). Fake
timers drive the slow ones. Returns the addresses asked for.
*/
function stubPictures(rule: (source: string, nth: number) => Arrival) {
  const asked: string[] = [];
  const counts = new Map<string, number>();
  Object.defineProperty(HTMLImageElement.prototype, 'decode', {
    configurable: true,
    value(this: HTMLImageElement) {
      const source = this.getAttribute('src') ?? '';
      if (!asked.includes(source)) asked.push(source);
      counts.set(source, (counts.get(source) ?? 0) + 1);
      const arrival = rule(source, asked.indexOf(source));
      if (arrival === 'ready') return Promise.resolve();
      if (arrival === 'fails') return Promise.reject(new Error('broken'));
      return new Promise<void>((resolve) => {
        if (arrival === 'slow') setTimeout(resolve, SLOW);
      });
    },
  });
  return counts;
}

/**
Whether the slot draws a picture of its own, a stand-in, or nothing.
*/
function filling(slot: HTMLElement) {
  if (slot.querySelector('img') === null) return 'nothing';
  return slot.dataset['standIn'] === 'yes' ? 'stand-in' : 'own';
}

describe('the idle wall', () => {
  it('comes after the idle seconds and says how to open the wall', async () => {
    serve();
    renderUi(<Wall />);
    await screen.findByRole('button', { name: 'Under the idle screen' });
    expect(idle()).toBeNull();
    await goIdle();
    expect(idle()).not.toBeNull();
    expect(screen.getByText('Touch anywhere to open the wall')).toBeInTheDocument();
    expect(screen.getByText('Monday, December 14')).toBeInTheDocument();
  });

  it('only wakes on a touch: the screen under it is not pressed', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await user.click(screen.getByRole('button', { name: 'Open the wall' }));
    expect(idle()).toBeNull();
    expect(screen.getByText('Pressed 0')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Under the idle screen' }));
    expect(screen.getByText('Pressed 1')).toBeInTheDocument();
  });

  it('tells a due run the screen is covered only after two painted frames', async () => {
    // Frames are the test's to give: each flush runs what was asked for since the last one.
    const asked: FrameRequestCallback[] = [];
    vi.spyOn(globalThis, 'requestAnimationFrame').mockImplementation((frame) => {
      asked.push(frame);
      return asked.length;
    });
    vi.spyOn(globalThis, 'cancelAnimationFrame').mockImplementation(() => undefined);
    const flush = async () => {
      act(() => {
        for (const frame of asked.splice(0)) frame(0);
      });
      await wait(0);
    };
    try {
      serve();
      album.current = { kind: 'none' };
      renderUi(<Wall />);
      await screen.findByRole('button', { name: 'Under the idle screen' });
      await wait((IDLE + 1) * SECOND);
      expect(idle()).not.toBeNull();
      const run = vi.fn();
      whenCovered(run);
      await wait(0);
      expect(run).not.toHaveBeenCalled();
      await flush();
      expect(run).not.toHaveBeenCalled();
      await flush();
      expect(run).toHaveBeenCalledTimes(1);
    } finally {
      vi.restoreAllMocks();
    }
  });

  it('keeps the photos up after a touch until the page under them has its first answers', async () => {
    stubApi({
      'GET /session': () => session({ idleSeconds: IDLE }),
      'GET /notices': () => ({ notices: [] }),
      // The page's first answer comes a few seconds after the touch.
      'GET /modules/{id}/settings': () =>
        new Promise<{ settings: { dishes: string[] } }>((resolve) => {
          setTimeout(() => {
            resolve({ settings: { dishes: [] } });
          }, SLOW_ANSWER_MS);
        }),
    });
    album.current = { kind: 'none' };
    renderUi(<Wall />);
    await screen.findByRole('button', { name: 'Under the idle screen' });
    await wait((IDLE + 1) * SECOND);
    expect(idle()).not.toBeNull();
    // The page under the photos starts to load as the wall wakes (it goes to Today).
    fireEvent.click(screen.getByRole('button', { name: 'Page under the idle screen loads' }));
    await userEvent
      .setup({ advanceTimers: vi.advanceTimersByTime })
      .click(screen.getByRole('button', { name: 'Open the wall' }));
    await wait(SECOND);
    expect(idle()).not.toBeNull();
    await wait(SLOW_ANSWER_MS);
    expect(idle()).toBeNull();
  });

  it('puts the dark ground up at once when the sign-in runs out as the screen comes due', async () => {
    let isHere = true;
    stubApi({
      'GET /session': () =>
        session(
          isHere
            ? { kind: 'pin', personId: 1, idleSeconds: IDLE }
            : { kind: 'device', canAdmin: false, idleSeconds: IDLE },
        ),
      'GET /notices': () => ({ notices: [] }),
    });
    // The pictures are not ready, so the screen waits unseen.
    album.current = { kind: 'loading' };
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    renderUi(<Wall />, { client });
    await screen.findByRole('button', { name: 'Under the idle screen' });
    await wait((IDLE + 1) * SECOND);
    expect(idle()).toBeNull();
    expect(document.querySelector('[data-ground]')).toBeNull();
    // The sign-in runs out on the server, and the screen asks who is here again: nobody.
    isHere = false;
    await act(async () => {
      await client.invalidateQueries({ queryKey: qk.session.all() });
    });
    await wait(SECOND);
    expect(document.querySelector('[data-ground="night"]')).not.toBeNull();
  });

  it('takes a press on the dark ground as the wake, and the page under it is not pressed', async () => {
    let isHere = true;
    stubApi({
      'GET /session': () =>
        session(
          isHere
            ? { kind: 'pin', personId: 1, idleSeconds: IDLE }
            : { kind: 'device', canAdmin: false, idleSeconds: IDLE },
        ),
      'GET /notices': () => ({ notices: [] }),
    });
    album.current = { kind: 'loading' };
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    renderUi(<Wall />, { client });
    await screen.findByRole('button', { name: 'Under the idle screen' });
    await wait((IDLE + 1) * SECOND);
    isHere = false;
    await act(async () => {
      await client.invalidateQueries({ queryKey: qk.session.all() });
    });
    await wait(SECOND);
    const ground = document.querySelector<HTMLElement>('[data-ground="night"]');
    expect(ground).not.toBeNull();
    // The wake is there on the ground (not hidden with the rest of what it holds).
    const wake = ground?.querySelector<HTMLButtonElement>('button[aria-label="Open the wall"]');
    if (!wake) throw new Error('the dark ground has no wake button');
    fireEvent.click(wake);
    await vi.waitFor(() => {
      expect(document.querySelector('[data-ground]')).toBeNull();
    });
    expect(screen.getByText('Pressed 0')).toBeInTheDocument();
  });

  it('swallows a key on the dark ground: it wakes the wall and types nothing under it', async () => {
    let isHere = true;
    stubApi({
      'GET /session': () =>
        session(
          isHere
            ? { kind: 'pin', personId: 1, idleSeconds: IDLE }
            : { kind: 'device', canAdmin: false, idleSeconds: IDLE },
        ),
      'GET /notices': () => ({ notices: [] }),
    });
    album.current = { kind: 'loading' };
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    renderUi(<Wall />, { client });
    await screen.findByRole('button', { name: 'Under the idle screen' });
    await wait((IDLE + 1) * SECOND);
    isHere = false;
    await act(async () => {
      await client.invalidateQueries({ queryKey: qk.session.all() });
    });
    await wait(SECOND);
    expect(document.querySelector('[data-ground="night"]')).not.toBeNull();
    const isPressed = fireEvent.keyDown(document.body, { key: 'Enter' });
    // Cancelled: nothing under the ground got the key.
    expect(isPressed).toBe(false);
    await vi.waitFor(() => {
      expect(document.querySelector('[data-ground]')).toBeNull();
    });
    expect(screen.getByText('Pressed 0')).toBeInTheDocument();
  });

  it('keeps the photos up while the wall is still on its way to Today, until the cap', async () => {
    serve({ deviceKind: 'wall' });
    route.isHeldAway = true;
    try {
      renderUi(<Wall />, { route: '/goals' });
      await goIdle();
      const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
      await user.click(screen.getByRole('button', { name: 'Open the wall' }));
      await wait(SECOND);
      expect(idle()).not.toBeNull();
      await wait(WAKE_CAP_MS);
      expect(idle()).toBeNull();
    } finally {
      route.isHeldAway = false;
    }
  });

  it('does not darken a bare wall that waits for its pictures', async () => {
    serve({ kind: 'device', canAdmin: false });
    album.current = { kind: 'loading' };
    renderUi(<Wall />);
    await goIdle();
    await wait(20 * SECOND);
    expect(document.querySelector('[data-ground]')).toBeNull();
  });

  it('wakes on a key and does not type into the screen under it', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    fireEvent.keyDown(document.body, { key: 'a' });
    await wait(0);
    expect(idle()).toBeNull();
  });

  it.each([
    { kind: 'pin' as const, isHeld: true },
    { kind: 'sso' as const, isHeld: true },
    { kind: 'device' as const, isHeld: false },
  ])(
    'holds the album back on a wall when the session is $kind: $isHeld',
    async ({ kind, isHeld }) => {
      serve({
        deviceKind: 'wall',
        kind,
        ...(kind !== 'device' && { personId: 1, role: 'parent' as const, canAdmin: true }),
      });
      renderUi(<Wall />);
      await goIdle();
      expect(album.isHeldBack).toBe(isHeld);
    },
  );

  it('never shows on a phone', async () => {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: true,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }));
    serve();
    renderUi(<Wall />);
    await goIdle();
    expect(idle()).toBeNull();
  });

  it('keeps a notice on top of the photos until it is dealt with', async () => {
    serve({}, [
      {
        id: 4,
        type: 'house.doorbell',
        module: 'house',
        subject: '',
        kind: 'event',
        level: 'attention',
        title: 'Someone is at the door',
        detail: '',
        count: 1,
        createdAt: '2026-12-14T16:05:00Z',
      },
    ]);
    renderUi(<Wall />);
    await goIdle();
    const alert = screen.getByRole('region', { name: 'Alerts' });
    expect(idle()).not.toBeNull();
    expect(alert).toHaveTextContent('Someone is at the door');
    // The alert is drawn above the idle screen by its height, not by where it
    // sits in the page.
    const screenLayer = idle();
    if (!screenLayer) throw new Error('no idle screen');
    expect(screenLayer.contains(alert)).toBe(false);
    // The idle screen is on Mantine's overlay layer, 400.
    expect(depth(alert)).toBeGreaterThan(MANTINE_OVERLAY);
  });
});

describe('the timers', () => {
  it('stop when the wall wakes', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await user.click(screen.getByRole('button', { name: 'Open the wall' }));
    const random = vi.spyOn(Math, 'random');
    await act(async () => {
      await vi.advanceTimersByTimeAsync(10 * SECOND);
    });
    expect(random).not.toHaveBeenCalled();
    random.mockRestore();
  });

  it('leave nothing running when the screen goes away', async () => {
    serve();
    // A cache that never collects starts no timer when the screen's queries let go.
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false, gcTime: Infinity } },
    });
    const { unmount } = renderUi(<Wall />, { client });
    await goIdle();
    expect(vi.getTimerCount()).toBeGreaterThan(0);
    unmount();
    // The cache tells its listeners on the next tick; let that run, and nothing may be left.
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    expect(vi.getTimerCount()).toBe(0);
    const random = vi.spyOn(Math, 'random');
    await act(async () => {
      await vi.advanceTimersByTimeAsync(10 * 60 * SECOND);
    });
    expect(random).not.toHaveBeenCalled();
    random.mockRestore();
  });

  it('change the big slot after five minutes', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const before = bigSource();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(4 * 60 * SECOND + 50 * SECOND);
    });
    expect(bigSource()).toBe(before);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(10 * SECOND);
    });
    expect(bigSource()).not.toBe(before);
  });
});

function Today() {
  const [pressed, setPressed] = useState(0);
  return (
    <>
      <Button
        onClick={() => {
          setPressed((n) => n + 1);
        }}
      >
        On Today
      </Button>
      <p>Today pressed {pressed}</p>
    </>
  );
}

function Pages() {
  return (
    <>
      <Routes>
        <Route path="/" element={<Navigate to="/today" replace />} />
        <Route path="/today" element={<Today />} />
        <Route path="/elsewhere" element={<p>Elsewhere</p>} />
      </Routes>
      <Wall />
    </>
  );
}

// As the app draws it: every page draws its own shell (a seat), and the idle screen is
// drawn once, above the routes.
function SeatedPages() {
  return (
    <>
      <Routes>
        <Route
          path="/today"
          element={
            <>
              <IdleSeat />
              <p>Today page</p>
            </>
          }
        />
        <Route
          path="/elsewhere"
          element={
            <>
              <IdleSeat />
              <p>Elsewhere page</p>
            </>
          }
        />
      </Routes>
      <IdleRoot />
    </>
  );
}

describe('the photos across the wall going to Today', () => {
  it('a wall idle on another page keeps the very same photos up while it goes to Today', async () => {
    serve({ deviceKind: 'wall' });
    renderUi(<SeatedPages />, { route: '/elsewhere' });
    await screen.findByText('Elsewhere page');
    await act(async () => {
      await vi.advanceTimersByTimeAsync((IDLE + 1) * SECOND);
    });
    const shown = idle();
    expect(shown).not.toBeNull();
    // It goes to Today once the photos cover the screen: a page drawn again under it must not
    // draw the photos again, or they blink off and come back.
    expect(screen.getByText('Elsewhere page')).toBeInTheDocument();
    await wait(dealt + 50);
    expect(screen.getByText('Today page')).toBeInTheDocument();
    expect(screen.queryByText('Elsewhere page')).toBeNull();
    expect(idle()).toBe(shown);
    expect(shown?.isConnected).toBe(true);
    await wait(10);
    expect(idle()).toBe(shown);
  });

  it('a wall with no photos coming goes to Today at once, with nothing to wait for', async () => {
    serve({ deviceKind: 'wall' });
    album.current = { kind: 'none' };
    renderUi(<SeatedPages />, { route: '/elsewhere' });
    await screen.findByText('Elsewhere page');
    await act(async () => {
      await vi.advanceTimersByTimeAsync((IDLE + 1) * SECOND);
    });
    expect(screen.getByText('Today page')).toBeInTheDocument();
    expect(screen.queryByText('Elsewhere page')).toBeNull();
  });
});

describe('waking', () => {
  it.each([
    { kind: 'wall' as const, by: 'touch', page: 'Today pressed 0' },
    { kind: 'wall' as const, by: 'key', page: 'Today pressed 0' },
    { kind: 'browser' as const, by: 'touch', page: 'Elsewhere' },
    { kind: 'browser' as const, by: 'key', page: 'Elsewhere' },
  ])('a $kind woken by a $by shows "$page"', async ({ kind, by, page }) => {
    serve({ deviceKind: kind });
    renderUi(<Pages />, { route: '/elsewhere' });
    await goIdle();
    if (by === 'touch') {
      const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
      await user.click(screen.getByRole('button', { name: 'Open the wall' }));
    } else {
      fireEvent.keyDown(document.body, { key: 'Enter' });
      fireEvent.keyUp(document.body, { key: 'Enter' });
    }
    await wait(motion.wakeMs + 50);
    expect(idle()).toBeNull();
    expect(screen.getByText(page)).toBeInTheDocument();
  });

  it.each([
    { kind: 'wall' as const, page: 'Today pressed 0' },
    { kind: 'browser' as const, page: 'Elsewhere' },
  ])('a $kind under the photos is on "$page" before they lift', async ({ kind, page }) => {
    serve({ deviceKind: kind });
    renderUi(<Pages />, { route: '/elsewhere' });
    await goIdle();
    // Not yet woken: the page under the photos is already the one it wakes to.
    await wait(dealt + 50);
    expect(idle()).not.toBeNull();
    expect(screen.getByText(page)).toBeInTheDocument();
  });

  it('a wall stays on its page while the photos are not ready: Today only once they cover the screen', async () => {
    serve({ deviceKind: 'wall' });
    renderUi(<Pages />, { route: '/elsewhere' });
    album.current = { kind: 'loading' };
    await goIdle();
    await wait(motion.wakeMs + 50);
    expect(screen.getByText('Elsewhere')).toBeInTheDocument();
    expect(screen.queryByText('Today pressed 0')).toBeNull();
  });

  it('a wall woken on Today keeps the page it was showing: nothing is drawn again', async () => {
    serve({ deviceKind: 'wall' });
    renderUi(<Pages />, { route: '/today' });
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await user.click(await screen.findByRole('button', { name: 'On Today' }));
    await goIdle();
    await user.click(screen.getByRole('button', { name: 'Open the wall' }));
    await wait(motion.wakeMs + 50);
    expect(idle()).toBeNull();
    // The same Today, not a new one: it still holds the press from before.
    expect(screen.getByText('Today pressed 1')).toBeInTheDocument();
  });

  it('swallows the key coming up too, so Enter does not press what is under the wall', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const button = screen.getByRole('button', { name: 'Under the idle screen' });
    button.focus();
    fireEvent.keyDown(button, { key: 'Enter' });
    await wait(0);
    expect(idle()).toBeNull();
    fireEvent.keyUp(button, { key: 'Enter' });
    expect(screen.getByText('Pressed 0')).toBeInTheDocument();
  });

  it('does not bring the wall back when a phone-sized window is made wide again', async () => {
    const phone = { matches: false, listeners: new Set<(event: { matches: boolean }) => void>() };
    vi.stubGlobal('matchMedia', (query: string) => ({
      get matches() {
        return phone.matches;
      },
      media: query,
      addEventListener: (_: string, listener: (event: { matches: boolean }) => void) =>
        phone.listeners.add(listener),
      removeEventListener: (_: string, listener: (event: { matches: boolean }) => void) =>
        phone.listeners.delete(listener),
    }));
    serve();
    renderUi(<Wall />);
    await goIdle();
    expect(idle()).not.toBeNull();
    const resize = async (isPhone: boolean) => {
      phone.matches = isPhone;
      await act(async () => {
        for (const listener of phone.listeners) listener({ matches: isPhone });
        await Promise.resolve();
      });
    };
    await resize(true);
    expect(idle()).toBeNull();
    await resize(false);
    expect(idle()).toBeNull();
  });
});

describe('the photos', () => {
  it('fill eight fixed slots, each with a photo of its own shape', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const slots = [...document.querySelectorAll<HTMLElement>('[data-slot]')];
    expect(slots).toHaveLength(8);
    for (const slot of slots) {
      const image = slot.querySelector('img');
      expect(image?.getAttribute('src')).toContain(`/idle/photos/${slot.dataset['shape'] ?? ''}`);
    }
  });

  it('change one slot every ten seconds', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const before = sources();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(10 * SECOND);
    });
    const after = sources();
    expect(after.filter((source, index) => source !== before[index])).toHaveLength(1);
  });
});

describe('a picture that fails to load', () => {
  it('keeps the slot filled by moving on to the next photo', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const big = document.querySelector('[data-slot="big"]');
    const first = big?.querySelector('img');
    const before = first?.getAttribute('src');
    expect(first).not.toBeNull();
    if (first) fireEvent.error(first);
    // The next photo is decoded before it is drawn.
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    const after = [...(big?.querySelectorAll('img') ?? [])].at(-1)?.getAttribute('src');
    expect(after).not.toBe(before);
    expect(after).toContain('/idle/photos/wide');
  });
});

describe('when every picture fails', () => {
  it("shows each slot's color, with no picture, and stops", async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    for (let round = 0; round < 100; round += 1) {
      const images = [...document.querySelectorAll('img')];
      if (images.length === 0) break;
      for (const image of images) fireEvent.error(image);
      await act(async () => {
        await vi.advanceTimersByTimeAsync(0);
      });
    }
    expect(document.querySelectorAll('img')).toHaveLength(0);
    expect(document.querySelectorAll('[data-slot]')).toHaveLength(8);
  });
});

describe('with no photos to show', () => {
  it.each([
    [
      'no album, for someone who is not a parent',
      { kind: 'none' },
      false,
      'No photo album yet',
      false,
    ],
    ['no album, for a parent', { kind: 'none' }, true, 'No photo album yet', true],
    [
      'an empty album',
      { kind: 'empty', album: 'Dashboard' },
      true,
      'The photo album is empty',
      false,
    ],
  ] satisfies [string, IdleAlbum, boolean, string, boolean][])(
    '%s',
    async (_name, state, isParent, heading, connects) => {
      album.current = state;
      serve({ canAdmin: isParent });
      renderUi(<Wall />);
      await goIdle();
      expect(screen.getByRole('heading', { name: heading })).toBeInTheDocument();
      expect(screen.getByText('Touch anywhere to open the wall')).toBeInTheDocument();
      expect(screen.queryByRole('button', { name: 'Connect an album' }) !== null).toBe(connects);
    },
  );

  it('says the album by its name when it is empty', async () => {
    album.current = { kind: 'empty', album: 'Dashboard' };
    serve();
    renderUi(<Wall />);
    await goIdle();
    expect(screen.getByText(/Add photos to the “Dashboard” album/)).toBeInTheDocument();
  });
});

describe('a change of photo', () => {
  it('does not come while the tab is hidden, and comes again when it is shown', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const before = sources();
    try {
      setShown(false);
      await wait(60 * SECOND);
      expect(sources()).toEqual(before);
    } finally {
      setShown(true);
      Reflect.deleteProperty(document, 'visibilityState');
    }
    await wait(10 * SECOND);
    expect(sources().filter((source, index) => source !== before[index])).toHaveLength(1);
  });

  it.each([
    ['plays a flip, a slide or a zoom, and drifts', [], /^(flip|slide|zoom)$/, true],
    [
      'only fades, and holds still, on a screen that asks for less motion',
      ['(prefers-reduced-motion: reduce)'],
      /^fade$/,
      false,
    ],
  ])('%s', async (_name, yes, kind, drifts) => {
    prefer(...yes);
    serve();
    renderUi(<Wall />);
    await goIdle();
    for (let turn = 0; turn < 3; turn += 1) {
      const before = sources();
      await wait(10 * SECOND);
      expect(changedSlot(before)?.dataset['move']).toMatch(kind);
    }
    const image = bigSlot().querySelector('img');
    expect(image?.style.getPropertyValue('--drift-ms') !== '').toBe(drifts);
  });

  it('turns a wave of cards every two minutes, one after another', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    await wait(110 * SECOND);
    const before = sources();
    await wait(10 * SECOND);
    const after = sources();
    const cards = [...document.querySelectorAll<HTMLElement>('[data-slot]')].filter(
      (_, index) => after[index] !== before[index],
    );
    expect(cards.length).toBeGreaterThanOrEqual(3);
    const delays = cards
      .map(
        (card) =>
          card
            .querySelector<HTMLElement>('[data-layer="in"]')
            ?.style.getPropertyValue('--move-delay') ?? '',
      )
      .map((delay) => Number(delay.replace('ms', '')))
      .toSorted((a, b) => a - b);
    expect(delays.slice(0, 3)).toEqual([0, 150, 300]);
    for (const card of cards) expect(card.dataset['move']).toBe('flip');
  });
});

describe('the first pictures', () => {
  it.each<{ name: string; arrival: Arrival; hidden: number; shows: number }>([
    { name: 'ready at once', arrival: 'ready', hidden: 0, shows: 0 },
    // goIdle runs a second past the idle seconds: the checks keep clear of it.
    { name: 'slow', arrival: 'slow', hidden: SLOW - 1100, shows: SLOW },
    {
      name: 'never ready',
      arrival: 'never',
      hidden: motion.readyLimitMs - 1100,
      shows: motion.readyLimitMs,
    },
  ])('come before the collage shows: $name', async ({ arrival, hidden, shows }) => {
    stubPictures(() => arrival);
    serve();
    renderUi(<Wall />);
    await goIdle();
    if (hidden > 0) {
      await wait(hidden);
      expect(idle()).toBeNull();
    }
    await wait(shows - hidden);
    expect(idle()).not.toBeNull();
  });

  it('let a touch through to the wall while they load, and the collage does not come', async () => {
    stubPictures(() => 'slow');
    serve();
    renderUi(<Wall />);
    await goIdle();
    fireEvent.pointerDown(document.body);
    fireEvent.click(screen.getByRole('button', { name: 'Under the idle screen' }));
    expect(screen.getByText('Pressed 1')).toBeInTheDocument();
    await wait(SLOW);
    expect(idle()).toBeNull();
  });

  it.each<{
    name: string;
    rule: (source: string, nth: number) => Arrival;
    own: number;
    standIns: number;
  }>([
    { name: 'all ready', rule: () => 'ready', own: 8, standIns: 0 },
    {
      name: 'the big one never ready',
      rule: (source) => (source.endsWith('size=large') ? 'never' : 'ready'),
      own: 7,
      standIns: 1,
    },
    {
      name: 'only the big one ready',
      rule: (source) => (source.endsWith('size=large') ? 'ready' : 'never'),
      own: 1,
      standIns: 7,
    },
    {
      name: 'every first one failing',
      rule: (_, nth) => (nth < 8 ? 'fails' : 'ready'),
      own: 8,
      standIns: 0,
    },
  ])('leave no slot empty: $name', async ({ rule, own, standIns }) => {
    stubPictures(rule);
    serve();
    renderUi(<Wall />);
    await goIdle();
    await wait(motion.readyLimitMs);
    const slots = [...document.querySelectorAll<HTMLElement>('[data-slot]')].map((slot) =>
      filling(slot),
    );
    expect(slots.filter((each) => each === 'own')).toHaveLength(own);
    expect(slots.filter((each) => each === 'stand-in')).toHaveLength(standIns);
    expect(slots).not.toContain('nothing');
  });

  it('fill a stand-in slot with its own picture when it comes', async () => {
    let isLate = true;
    stubPictures((source) => {
      if (!source.endsWith('size=large')) return 'ready';
      return isLate ? 'never' : 'ready';
    });
    serve();
    renderUi(<Wall />);
    await goIdle();
    await wait(motion.readyLimitMs);
    expect(filling(bigSlot())).toBe('stand-in');
    isLate = false;
    // The big slot's next photo comes ready, and takes its place.
    await wait(everyPace.bigSlotMinutes * 60 * SECOND);
    expect(filling(bigSlot())).toBe('own');
  });
});

describe('the limit', () => {
  it.each([
    { name: 'stops when the screen shows', arrival: 'ready' as const, end: 'nothing' },
    { name: 'stops on a touch while it waits', arrival: 'never' as const, end: 'touch' },
    { name: 'stops when the wall goes away', arrival: 'never' as const, end: 'unmount' },
  ])('$name', async ({ arrival, end }) => {
    stubPictures(() => arrival);
    const set = vi.spyOn(globalThis, 'setTimeout');
    const clear = vi.spyOn(globalThis, 'clearTimeout');
    serve();
    const { unmount } = renderUi(<Wall />);
    await goIdle();
    const call = set.mock.calls.findIndex(([, ms]) => ms === motion.readyLimitMs);
    const limit = set.mock.results[call]?.value as unknown;
    expect(limit).toBeDefined();
    if (end === 'touch') fireEvent.pointerDown(document.body);
    else if (end === 'unmount') unmount();
    await wait(0);
    expect(clear).toHaveBeenCalledWith(limit);
    set.mockRestore();
    clear.mockRestore();
  });
});

describe('a photo that comes round again', () => {
  it('is decoded afresh, not drawn from an old decode', async () => {
    const counts = stubPictures(() => 'ready');
    serve();
    renderUi(<Wall />);
    await goIdle();
    // A turn at a time, so each change is drawn and its picture asked for.
    for (let turn = 0; turn < 60; turn += 1) await wait(everyPace.slotSeconds * SECOND);
    expect(Math.max(...counts.values())).toBeGreaterThan(1);
  });
});

describe('the next picture', () => {
  it.each<{ name: string; arrival: Arrival; changes: boolean }>([
    { name: 'ready', arrival: 'ready', changes: true },
    { name: 'slow: the old one stays until it is ready', arrival: 'slow', changes: true },
    { name: 'never ready: the old one stays', arrival: 'never', changes: false },
    { name: 'failing: it is skipped and the old one stays', arrival: 'fails', changes: false },
  ])('$name', async ({ arrival, changes }) => {
    stubPictures((_, nth) => (nth < 8 ? 'ready' : arrival));
    serve();
    renderUi(<Wall />);
    await goIdle();
    const before = sources();
    await wait(everyPace.slotSeconds * SECOND);
    if (arrival === 'slow') {
      expect(sources()).toEqual(before);
      expect(document.querySelector('[data-move]')).toBeNull();
      await wait(SLOW);
    }
    const changed = sources().filter((source, index) => source !== before[index]);
    expect(changed).toHaveLength(changes ? 1 : 0);
    expect(document.querySelectorAll('[data-slot] img').length).toBeGreaterThanOrEqual(8);
  });
});

describe('dimming', () => {
  it.each([
    [100, null],
    [40, '0.6'],
    [10, '0.9'],
  ])('at %i percent the layer over the photos is %s dark', async (dimPercent, dark) => {
    album.current = { kind: 'photos', photos: photos(), pace: everyPace, dimPercent };
    serve();
    renderUi(<Wall />);
    await goIdle();
    const layer = idle()?.querySelector<HTMLElement>('[data-dim]');
    expect(layer?.style.opacity ?? null).toBe(dark);
  });

  it('keeps a notice above the dark layer, at full brightness', async () => {
    album.current = { kind: 'photos', photos: photos(), pace: everyPace, dimPercent: 20 };
    serve({}, [
      {
        id: 5,
        type: 'house.doorbell',
        module: 'house',
        subject: '',
        kind: 'event',
        level: 'attention',
        title: 'Someone is at the door',
        detail: '',
        count: 1,
        createdAt: '2026-12-14T16:05:00Z',
      },
    ]);
    renderUi(<Wall />);
    await goIdle();
    const alert = screen.getByRole('region', { name: 'Alerts' });
    const layer = idle()?.querySelector('[data-dim]');
    if (!layer) throw new Error('no dark layer');
    // The wake hint is drawn above the dark layer too, at full brightness.
    const hint = screen.getByText('Touch anywhere to open the wall');
    expect(depth(hint)).toBeGreaterThan(depth(layer));
    expect(layer.contains(alert)).toBe(false);
    expect(depth(alert)).toBeGreaterThan(depth(layer));
  });
});

describe('the wake', () => {
  it('lifts the collage away in a fifth of a second while the wall already works', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await user.click(screen.getByRole('button', { name: 'Open the wall' }));
    expect(idle()).toBeNull();
    expect(document.querySelector('section[aria-hidden="true"]')).not.toBeNull();
    await user.click(screen.getByRole('button', { name: 'Under the idle screen' }));
    expect(screen.getByText('Pressed 1')).toBeInTheDocument();
    await wait(250);
    expect(document.querySelector('[data-slot]')).toBeNull();
  });

  it('holds the screen awake while the collage shows, and lets go on a touch', async () => {
    const release = vi.fn(() => Promise.resolve());
    const request = vi.fn(() => Promise.resolve({ release }));
    Object.defineProperty(navigator, 'wakeLock', { configurable: true, value: { request } });
    try {
      serve();
      renderUi(<Wall />);
      await goIdle();
      expect(request).toHaveBeenCalledWith('screen');
      // The browser lets go when the tab is hidden: it is asked for again when shown.
      setShown(false);
      setShown(true);
      await wait(0);
      expect(request).toHaveBeenCalledTimes(2);
      fireEvent.keyDown(document.body, { key: 'a' });
      await wait(0);
      expect(release).toHaveBeenCalled();
      setShown(false);
      setShown(true);
      await wait(0);
      expect(request).toHaveBeenCalledTimes(2);
    } finally {
      Reflect.deleteProperty(navigator, 'wakeLock');
      Reflect.deleteProperty(document, 'visibilityState');
    }
  });

  it('shows the collage still when the browser refuses a wake lock', async () => {
    const request = vi.fn(() => Promise.reject(new Error('not allowed')));
    Object.defineProperty(navigator, 'wakeLock', { configurable: true, value: { request } });
    try {
      serve();
      renderUi(<Wall />);
      await goIdle();
      expect(request).toHaveBeenCalled();
      expect(document.querySelectorAll('[data-slot]')).toHaveLength(8);
    } finally {
      Reflect.deleteProperty(navigator, 'wakeLock');
    }
  });
});
