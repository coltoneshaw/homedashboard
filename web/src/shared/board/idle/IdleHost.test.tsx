import { act, fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Notice } from '@/lib/wire';
import { Button } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { AlertHost } from '../AlertHost';
import { IdleHost } from './IdleHost';
import type { IdleAlbum } from './IdleScreen';
import { everyPace } from './collage';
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

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  album.current = { kind: 'photos', photos: photos(), pace: everyPace };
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

describe('waking', () => {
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
