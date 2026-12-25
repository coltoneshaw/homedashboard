import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import type { DeviceClaim, DeviceClaimState } from '@/lib/wire';
import { holdWrites } from '@/test/holdWrites';
import { ClaimScreen } from './ClaimScreen';

const NOW = '2026-12-22T18:00:00Z';
// eslint-disable-next-line no-restricted-syntax -- the screen's own clock is what is under test
const clockAt = (serverTime: string) => ({ serverTime, readAt: Date.now() });
const FAR = '2099-01-01T00:00:00Z';
const PAST = '2000-01-01T00:00:00Z';

const claim = (over: Partial<DeviceClaim> = {}): DeviceClaim => ({
  code: 'K7QM-3XPD',
  expiresAt: FAR,
  pollSeconds: 1,
  ...over,
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('the screen of a browser that is not enrolled', () => {
  it.each([
    {
      case: 'a code to type in Admin',
      start: () => claim(),
      shows: [
        'Add this screen',
        'On a screen that is already signed in, open Admin, then Devices.',
        'Tap Add a device.',
        'Type this code.',
        'First time?',
      ],
      hidden: ['Code ran out'],
    },
    {
      case: 'a code already past its time',
      start: () => claim({ expiresAt: PAST }),
      shows: ['Code ran out', 'New code'],
      hidden: ['Add this screen'],
    },
    {
      case: 'too many codes, with the wait from Retry-After',
      start: () =>
        Response.json(
          { detail: 'Too many codes.' },
          { status: 429, headers: { 'Retry-After': '240' } },
        ),
      shows: ['Too many codes', 'Try again in 4 min'],
      hidden: ['Add this screen'],
    },
  ])('shows $case', async ({ start, shows, hidden }) => {
    stubApi({
      'POST /session/claim': start,
      'GET /session/claim': () => ({ state: 'waiting', expiresAt: FAR }),
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    for (const text of shows) expect(await screen.findByText(text)).toBeVisible();
    for (const text of hidden) expect(screen.queryByText(text)).not.toBeInTheDocument();
  });

  it('reads the code as two groups and counts the minutes', async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(Date.parse('2026-12-22T18:01:00Z'));
    stubApi({
      'POST /session/claim': () => claim({ expiresAt: '2026-12-22T18:10:00Z' }),
      'GET /session/claim': () => ({ state: 'waiting', expiresAt: '2026-12-22T18:10:00Z' }),
    });
    renderUi(<ClaimScreen serverClock={clockAt('2026-12-22T18:01:00Z')} />, { surface: 'admin' });
    expect(await screen.findByRole('group', { name: 'Code K7QM 3XPD' })).toBeVisible();
    expect(screen.getByText('9 min left')).toBeVisible();
  });

  it('asks for one code on opening and a new one only on New code', async () => {
    let asked = 0;
    stubApi({
      'POST /session/claim': () => {
        asked += 1;
        return claim({
          expiresAt: asked === 1 ? PAST : FAR,
          code: asked === 1 ? 'AAAA-BBBB' : 'CCCC-DDDD',
        });
      },
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'New code' }));
    expect(await screen.findByRole('group', { name: 'Code CCCC DDDD' })).toBeVisible();
    expect(asked).toBe(2);
  });

  it.each([{ case: 'the code is gone', state: { state: 'gone' } satisfies DeviceClaimState }])(
    'says the code ran out when $case',
    async ({ state }) => {
      stubApi({
        'POST /session/claim': () => claim(),
        'GET /session/claim': () => state,
      });
      renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
      expect(await screen.findByText('Code ran out', {}, { timeout: 4000 })).toBeVisible();
    },
  );

  it('finishes the claim when a parent has typed the code', async () => {
    let finished = 0;
    stubApi({
      'POST /session/claim': () => claim(),
      'GET /session/claim': () => ({ state: 'claimed', expiresAt: FAR }),
      'POST /session/claim/finish': () => {
        finished += 1;
        return undefined;
      },
      'GET /session': () => session({ kind: 'device' }),
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    expect(await screen.findByText('Added', {}, { timeout: 4000 })).toBeVisible();
    await waitFor(() => {
      expect(finished).toBe(1);
    });
  });

  it('opens the setup code for First time?, then goes back', async () => {
    stubApi({
      'POST /session/claim': () => claim(),
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'First time?' }));
    expect(screen.getByRole('textbox', { name: /Setup code/ })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Back' }));
    expect(screen.getByText('Add this screen')).toBeVisible();
  });

  it('stays on the setup code after a reload, and not after Back', async () => {
    stubApi({ 'POST /session/claim': () => claim() });
    sessionStorage.clear();
    const first = renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'First time?' }));
    first.unmount();
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    expect(await screen.findByRole('textbox', { name: /Setup code/ })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Back' }));
    expect(sessionStorage.getItem('claim.firstTime')).toBeNull();
  });

  it('still opens setup when storage throws', async () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('off');
    });
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('off');
    });
    stubApi({ 'POST /session/claim': () => claim() });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    expect(await screen.findByText('Add this screen')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'First time?' }));
    expect(screen.getByRole('textbox', { name: /Setup code/ })).toBeVisible();
  });

  it('says why there is no code when the server fails', async () => {
    stubApi({
      'POST /session/claim': () => refuse(500, 'Something went wrong.'),
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    expect(await screen.findByText('No code')).toBeVisible();
  });

  it('says the code ran out when a shown code reaches its time', async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(Date.parse('2026-12-22T18:09:30Z'));
    stubApi({
      'POST /session/claim': () => claim({ expiresAt: '2026-12-22T18:10:00Z' }),
      'GET /session/claim': () => ({ state: 'waiting', expiresAt: '2026-12-22T18:10:00Z' }),
    });
    renderUi(<ClaimScreen serverClock={clockAt('2026-12-22T18:09:30Z')} />, { surface: 'admin' });
    expect(await screen.findByText('Less than a minute left')).toBeVisible();
    vi.setSystemTime(Date.parse('2026-12-22T18:10:01Z'));
    expect(await screen.findByText('Code ran out', {}, { timeout: 3000 })).toBeVisible();
  });

  it('shows the ran-out state when finishing fails, and New code starts clean', async () => {
    let asked = 0;
    let finished = 0;
    stubApi({
      'POST /session/claim': () => {
        asked += 1;
        return claim({ code: asked === 1 ? 'AAAA-BBBB' : 'CCCC-DDDD' });
      },
      'GET /session/claim': () => ({ state: asked === 1 ? 'claimed' : 'waiting', expiresAt: FAR }),
      'POST /session/claim/finish': () => {
        finished += 1;
        return refuse(401, 'This code ran out. Ask for a new one.');
      },
      'GET /session': () => session({ kind: 'device' }),
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    expect(await screen.findByText('Code ran out', {}, { timeout: 4000 })).toBeVisible();
    expect(screen.queryByText('Added')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'New code' }));
    expect(await screen.findByRole('group', { name: 'Code CCCC DDDD' })).toBeVisible();
    expect(screen.queryByText('Code ran out')).not.toBeInTheDocument();
    expect(finished).toBe(1);
  });

  it('counts on the server clock when this screen clock is wrong', async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(Date.parse('2031-05-05T09:00:00Z'));
    stubApi({
      'POST /session/claim': () => claim({ expiresAt: '2026-12-22T18:10:00Z' }),
      'GET /session/claim': () => ({ state: 'waiting', expiresAt: '2026-12-22T18:10:00Z' }),
    });
    renderUi(<ClaimScreen serverClock={clockAt('2026-12-22T18:00:00Z')} />, { surface: 'admin' });
    expect(await screen.findByText('Add this screen')).toBeVisible();
    expect(screen.getByText('10 min left')).toBeVisible();
  });

  it('copies the code and says Copied', async () => {
    const user = userEvent.setup();
    stubApi({
      'POST /session/claim': () => claim(),
      'GET /session/claim': () => ({ state: 'waiting', expiresAt: FAR }),
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    await user.click(await screen.findByRole('button', { name: 'Copy code' }));
    expect(await screen.findByText('Copied')).toBeVisible();
    expect(await navigator.clipboard.readText()).toBe('K7QM-3XPD');
  });

  it('copies with the old command when the clipboard API refuses', async () => {
    const user = userEvent.setup();
    const isCopyRun = vi.fn(() => true);
    Object.defineProperty(document, 'execCommand', { value: isCopyRun, configurable: true });
    stubApi({
      'POST /session/claim': () => claim(),
      'GET /session/claim': () => ({ state: 'waiting', expiresAt: FAR }),
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    const button = await screen.findByRole('button', { name: 'Copy code' });
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('no'));
    await user.click(button);
    expect(await screen.findByText('Copied')).toBeVisible();
    expect(isCopyRun).toHaveBeenCalledWith('copy');
  });

  it('offers New code beside a live code, and shows the wait when refused', async () => {
    let asked = 0;
    stubApi({
      'POST /session/claim': () => {
        asked += 1;
        return asked === 1
          ? claim()
          : Response.json(
              { detail: 'Too many codes.' },
              { status: 429, headers: { 'Retry-After': '40' } },
            );
      },
      'GET /session/claim': () => ({ state: 'waiting', expiresAt: FAR }),
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'New code' }));
    expect(await screen.findByText('Try again in 40 sec')).toBeVisible();
    expect(asked).toBe(2);
  });

  it('two quick taps on New code mint one code', async () => {
    let asked = 0;
    stubApi({
      'POST /session/claim': () => {
        asked += 1;
        return claim({ expiresAt: asked === 1 ? PAST : FAR, code: 'CCCC-DDDD' });
      },
    });
    renderUi(<ClaimScreen serverClock={clockAt(NOW)} />, { surface: 'admin' });
    const fresh = await screen.findByRole('button', { name: 'New code' });
    const { release } = holdWrites();
    await userEvent.click(fresh);
    await userEvent.click(fresh);
    release();
    expect(await screen.findByRole('group', { name: 'Code CCCC DDDD' })).toBeVisible();
    expect(asked).toBe(2);
  });
});
