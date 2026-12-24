import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { lockAudio, timerActions, unlockAudio } from '@/shared/sounds';
import { renderUi, stubApi } from '@/test/renderUi';
import { calendarEvent, sounds } from '@/test/wireFixtures';
import type { Sounds } from '@/lib/wire';
import { SoundChip, SoundHost } from './SoundHost';

const played = { count: 0 };

class FakeAudio {
  currentTime = 0;
  destination = {};
  resume = () => Promise.resolve();
  addEventListener = vi.fn();
  createOscillator = () => {
    played.count += 1;
    const node = {
      connect: () => node,
      start: vi.fn(),
      stop: vi.fn(),
      frequency: { value: 0 },
      type: '',
    };
    return node;
  };
  createGain = () => {
    const node = {
      connect: () => node,
      gain: { setValueAtTime: vi.fn(), exponentialRampToValueAtTime: vi.fn() },
    };
    return node;
  };
}

function serve(over: Partial<Sounds> = {}) {
  const start = new Date(Date.now() + 4 * 60_000).toISOString();
  stubApi({
    'GET /calendar/sounds': () => sounds(over),
    'GET /calendar/events': () => ({
      events: [calendarEvent({ id: 'e1', title: 'Piano with Wren', start, timeLabel: '3:30' })],
    }),
  });
}

beforeEach(() => {
  played.count = 0;
  localStorage.clear();
  lockAudio();
  vi.stubGlobal('AudioContext', FakeAudio);
});
afterEach(() => {
  lockAudio();
});

function ui() {
  return renderUi(
    <>
      <SoundChip />
      <SoundHost />
    </>,
  );
}

describe('SoundHost', () => {
  it('before any touch says a tap turns sound on and shows the chime as a picture only', async () => {
    serve();
    ui();
    expect(
      await screen.findByRole('status', { name: 'Tap anywhere to turn on sound' }),
    ).toBeVisible();
    expect(await screen.findByRole('status', { name: 'Coming up: Piano with Wren' })).toBeVisible();
    expect(screen.getByText(/Shown without a sound/)).toBeVisible();
    expect(screen.getByRole('status', { name: 'Tap anywhere to turn on sound' })).toBeVisible();
    expect(played.count).toBe(0);
  });

  it('after a touch the pill says sound is on and the chime sounds once', async () => {
    serve();
    ui();
    await screen.findByText('Tap anywhere to turn on sound');
    await userEvent.click(document.body);
    expect(await screen.findByText('Sound on')).toBeVisible();
    expect(screen.queryByText('Tap anywhere to turn on sound')).toBeNull();
    expect(await screen.findByRole('status', { name: 'Coming up: Piano with Wren' })).toBeVisible();
    await vi.waitFor(() => {
      expect(played.count).toBeGreaterThan(0);
    });
    const once = played.count;
    await new Promise((r) => setTimeout(r, 50));
    expect(played.count).toBe(once);
  });

  it('Got it takes the card down', async () => {
    serve();
    ui();
    await userEvent.click(await screen.findByRole('button', { name: 'Got it: Piano with Wren' }));
    expect(screen.queryByRole('status', { name: 'Coming up: Piano with Wren' })).toBeNull();
  });

  it.each([
    ['muted', { muted: true }],
    ['inside quiet hours', { quietNow: true }],
  ] as const)('%s: the card still shows and nothing sounds', async (_name, over) => {
    serve(over);
    unlockAudio();
    ui();
    expect(await screen.findByRole('status', { name: 'Coming up: Piano with Wren' })).toBeVisible();
    expect(screen.getByText(/Shown without a sound/)).toBeVisible();
    await new Promise((r) => setTimeout(r, 50));
    expect(played.count).toBe(0);
  });

  it('the card stays until the click, so a tap on a tile is not moved out from under it', async () => {
    serve();
    ui();
    await screen.findByText('Tap anywhere to turn on sound');
    act(() => {
      document.body.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }));
    });
    expect(screen.getByRole('status', { name: 'Tap anywhere to turn on sound' })).toBeVisible();
    await userEvent.click(document.body);
    expect(await screen.findByText('Sound on')).toBeVisible();
  });

  it('Got it is remembered across a reload', async () => {
    serve();
    const first = ui();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Got it: Piano with Wren' }, { timeout: 5000 }),
    );
    first.unmount();
    lockAudio();
    ui();
    await screen.findByText('Tap anywhere to turn on sound');
    await new Promise((r) => setTimeout(r, 50));
    expect(screen.queryByRole('status', { name: 'Coming up: Piano with Wren' })).toBeNull();
  });

  it('muted: no Tap anywhere card', async () => {
    serve({ muted: true });
    ui();
    await screen.findByRole('status', { name: 'Coming up: Piano with Wren' }, { timeout: 5000 });
    expect(screen.queryByText('Tap anywhere to turn on sound')).toBeNull();
  });

  it('muted says so in the header', async () => {
    serve({ muted: true });
    ui();
    expect(await screen.findByText('Muted')).toBeVisible();
  });

  it('a ringing timer draws the frame even when muted and silent', async () => {
    serve({ muted: true });
    unlockAudio();
    timerActions.start('Pasta', 1, 0);
    ui();
    expect(await screen.findByTestId('alarm-frame')).toBeInTheDocument();
    await act(() => new Promise((r) => setTimeout(r, 50)));
    expect(played.count).toBe(0);
  });

  it('a ringing timer sounds when sound is allowed', async () => {
    serve();
    unlockAudio();
    timerActions.start('Pasta', 1, 0);
    ui();
    await screen.findByTestId('alarm-frame');
    await vi.waitFor(() => {
      expect(played.count).toBeGreaterThan(0);
    });
  });

  it("the ringing frame and the Coming up card take the theme's attention color, not a fixed red or yellow", async () => {
    serve();
    unlockAudio();
    timerActions.start('Pasta', 1, 0);
    ui();
    const frame = await screen.findByTestId('alarm-frame');
    const card = await screen.findByRole(
      'status',
      { name: 'Coming up: Piano with Wren' },
      { timeout: 5000 },
    );
    for (const drawn of [frame, card]) {
      const style = drawn.getAttribute('style') ?? '';
      expect(style).toContain('var(--wall-attention)');
      expect(style).not.toMatch(/mantine-color-(red|yellow)/);
    }
  });
});
