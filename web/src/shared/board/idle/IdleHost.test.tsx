import { act, fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { Route, Routes } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Notice } from '@/lib/wire';
import { Button } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { AlertHost } from '../AlertHost';
import { IdleHost } from './IdleHost';
import type { IdleAlbum } from './IdleScreen';
import { everyPace } from './collage';
import { motion } from './motion';
import type { Photo, Shape } from './collage';

const album = vi.hoisted((): { current: IdleAlbum } => ({ current: { kind: 'loading' } }));
vi.mock('./useIdleAlbum', () => ({ useIdleAlbum: () => album.current }));

// A test about time: fake timers, moved by hand.
const SECOND = 1000;
const IDLE = 90;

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

function Wall() {
  const [pressed, setPressed] = useState(0);
  return (
    <>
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

function slotOf(id: string) {
  const slot = document.querySelector<HTMLElement>(`[data-slot="${CSS.escape(id)}"]`);
  if (!slot) throw new Error(`no slot ${id}`);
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
});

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

  it('wakes on a key and does not type into the screen under it', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    fireEvent.keyDown(document.body, { key: 'a' });
    expect(idle()).toBeNull();
  });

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
    // The alert comes after the photos, so it is drawn over them.
    expect(idle()?.compareDocumentPosition(alert)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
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
    const { unmount } = renderUi(<Wall />);
    await goIdle();
    const timers = vi.getTimerCount();
    expect(timers).toBeGreaterThan(0);
    unmount();
    // The query cache keeps its own timers; the wall's are gone.
    expect(vi.getTimerCount()).toBeLessThan(timers);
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
        <Route path="/" element={<Today />} />
        <Route path="/elsewhere" element={<p>Elsewhere</p>} />
      </Routes>
      <Wall />
    </>
  );
}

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

  it('swallows the key coming up too, so Enter does not press what is under the wall', async () => {
    serve();
    renderUi(<Wall />);
    await goIdle();
    const button = screen.getByRole('button', { name: 'Under the idle screen' });
    button.focus();
    fireEvent.keyDown(button, { key: 'Enter' });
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

  it('waits for the next picture to be decoded before it plays', async () => {
    const pending: (() => void)[] = [];
    const decode = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          pending.push(resolve);
        }),
    );
    Object.defineProperty(HTMLImageElement.prototype, 'decode', {
      configurable: true,
      value: decode,
    });
    try {
      serve();
      renderUi(<Wall />);
      await goIdle();
      const before = sources();
      await wait(10 * SECOND);
      expect(decode).toHaveBeenCalledTimes(1);
      expect(sources()).toEqual(before);
      expect(document.querySelector('[data-move]')).toBeNull();
      await act(async () => {
        for (const resolve of pending) resolve();
        await Promise.resolve();
      });
      const slot = changedSlot(before);
      expect(slot?.dataset['move']).toMatch(/^(flip|slide)$/);
      expect(slot?.querySelectorAll('[data-layer]')).toHaveLength(2);
      // Behind a change the backdrop is the wall's dark, not a photo's color.
      expect(slot?.style.background).toBe('');
      // When the change is done only the new photo is left.
      await wait(1500);
      expect(slot?.querySelectorAll('[data-layer]')).toHaveLength(1);
      expect(slot?.style.background).not.toBe('');
    } finally {
      Reflect.deleteProperty(HTMLImageElement.prototype, 'decode');
    }
  });

  it('moves on when the next picture cannot be decoded', async () => {
    Object.defineProperty(HTMLImageElement.prototype, 'decode', {
      configurable: true,
      value: () => Promise.reject(new Error('broken')),
    });
    try {
      serve();
      renderUi(<Wall />);
      await goIdle();
      const before = sources();
      await wait(10 * SECOND);
      // The broken one is passed over; the slot keeps its photo and plays on.
      expect(sources()).toEqual(before);
      await wait(10 * SECOND);
      expect(sources()).toEqual(before);
    } finally {
      Reflect.deleteProperty(HTMLImageElement.prototype, 'decode');
    }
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
    const image = slotOf('big').querySelector('img');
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
    expect(layer.compareDocumentPosition(alert)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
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
