import { act, fireEvent, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { board, idlePhotos, moduleList, personList, session } from '@/test/wireFixtures';
import { App } from './App';

const PIN_IDLE = 10;
const SECOND = 1000;
const STEP = 100;
const ALEX = 1;

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
});
afterEach(() => {
  vi.useRealTimers();
});

const listing = (id: string, name: string, pages: string[]) => ({
  id,
  name,
  about: '',
  isEnabled: true,
  isCore: false,
  pages,
});

describe('a signed-in parent timing out on a page closed to the wall', () => {
  it('never shows the shell failing, a blank page or the idle screen going away, and the idle count is not restarted', async () => {
    const server: { isParent: boolean; coveredWhenSignedOut: boolean | undefined } = {
      isParent: true,
      coveredWhenSignedOut: undefined,
    };
    stubApi({
      'GET /session': () =>
        session({
          deviceKind: 'wall',
          idleSeconds: PIN_IDLE,
          pinIdleSeconds: PIN_IDLE,
          ...(server.isParent && {
            kind: 'pin' as const,
            canAdmin: true,
            personId: ALEX,
            role: 'parent' as const,
          }),
        }),
      // The server takes a second to answer: the sign-out is on its way that long, and the
      // screen asks for nothing but a few routes meanwhile (the list of pages among the refused).
      'DELETE /session/pin': async () => {
        server.coveredWhenSignedOut = screen.queryByRole('region', { name: 'Idle wall' }) !== null;
        await new Promise((resolve) => {
          setTimeout(resolve, SECOND);
        });
        server.isParent = false;
        return new Response(null, { status: 204 });
      },
      'GET /people': () => personList(),
      'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
      'GET /notices': () => ({ notices: [] }),
      'GET /boards/{key}': () => board(),
      // The album takes a while: the page has to stay as it was until the photos are up.
      'GET /idle/photos': () =>
        new Promise<ReturnType<typeof idlePhotos>>((resolve) => {
          setTimeout(() => {
            resolve(idlePhotos({ state: 'notFound', photos: [] }));
          }, SECOND);
        }),
      // Money is a parent's page: the wall without a parent is not offered it.
      'GET /modules': () =>
        moduleList({
          modules: [
            listing('today', 'Today', ['/today']),
            listing('money', 'Money', server.isParent ? ['/money'] : []),
          ],
        }),
    });
    renderUi(<App />, { route: '/money' });
    const headings = await screen.findAllByRole('heading', { name: /^Money/ });
    expect(headings.length).toBeGreaterThan(0);
    const seen: string[] = [];
    let shown: Element | null = null;
    const look = () => {
      if (screen.queryByText('Could not load the screens')) seen.push('the shell failed');
      const idle = screen.queryByRole('region', { name: 'Idle wall' });
      if (shown && idle !== shown) seen.push('the photos went away or were drawn again');
      // Before the photos cover it, the page is the page it was: not a failure, a blank or an empty board.
      if (!idle && !shown && screen.queryAllByRole('heading', { name: /^Money/ }).length === 0)
        seen.push('the page went before the photos came');
      shown ??= idle;
    };
    const wait = async (seconds: number) => {
      for (let at = 0; at < seconds * SECOND; at += STEP) {
        await act(async () => {
          await vi.advanceTimersByTimeAsync(STEP);
        });
        look();
      }
    };
    await wait(PIN_IDLE + 10);
    expect(shown).not.toBeNull();
    // Today under them once the sign-out and the move are done.
    await wait(5);
    expect(server.isParent).toBe(false);
    expect(server.coveredWhenSignedOut).toBe(true);
    expect(seen).toEqual([]);
    expect(screen.queryByRole('region', { name: 'Idle wall' })).toBe(shown);
  });

  it.each([0, 150, 300])(
    'draws the clock, never the parent album, and a touch %i ms after it comes up wakes the wall signed out',
    async (after) => {
      const server = { isParent: true, signedOut: false, askedAsParent: false };
      stubApi({
        'GET /session': () =>
          session({
            deviceKind: 'wall',
            idleSeconds: PIN_IDLE,
            pinIdleSeconds: PIN_IDLE,
            ...(server.isParent && {
              kind: 'pin' as const,
              canAdmin: true,
              personId: ALEX,
              role: 'parent' as const,
            }),
          }),
        // Slow: the sign-out is on its way for a second, refusing reads meanwhile.
        'DELETE /session/pin': async () => {
          server.signedOut = true;
          await new Promise((resolve) => {
            setTimeout(resolve, SECOND);
          });
          server.isParent = false;
          return new Response(null, { status: 204 });
        },
        'GET /people': () => personList(),
        'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
        'GET /notices': () => ({ notices: [] }),
        'GET /boards/{key}': () => board(),
        // The parent's album is never asked for; the wall's own comes after the sign-out.
        'GET /idle/photos': () => {
          if (server.isParent) server.askedAsParent = true;
          return new Promise<ReturnType<typeof idlePhotos>>((resolve) => {
            setTimeout(() => {
              resolve(idlePhotos({ state: 'notFound', photos: [] }));
            }, STEP);
          });
        },
        'GET /modules': () =>
          moduleList({
            modules: [
              listing('today', 'Today', ['/today']),
              listing('money', 'Money', server.isParent ? ['/money'] : []),
            ],
          }),
      });
      renderUi(<App />, { route: '/money' });
      const headings = await screen.findAllByRole('heading', { name: /^Money/ });
      expect(headings.length).toBeGreaterThan(0);
      await act(async () => {
        await vi.advanceTimersByTimeAsync((PIN_IDLE + 1) * SECOND);
      });
      // The clock on the idle screen's dark ground covers the page, and the sign-out runs under it.
      const idle = screen.getByRole('region', { name: 'Idle wall' });
      expect(server.signedOut).toBe(true);
      await act(async () => {
        await vi.advanceTimersByTimeAsync(after);
      });
      fireEvent.click(screen.getByRole('button', { name: 'Open the wall' }));
      // The screen is a bare wall while it signs out; the list of pages waits for that, and the shell
      // never says it is failing meanwhile. The same idle screen stays until the wall is nobody's.
      for (let at = 0; at < 4 * SECOND; at += STEP) {
        await act(async () => {
          await vi.advanceTimersByTimeAsync(STEP);
        });
        expect(screen.queryByText('Could not load the screens')).toBeNull();
        expect(screen.queryByText('The server cannot be reached.')).toBeNull();
        const now = screen.queryByRole('region', { name: 'Idle wall' });
        if (now !== null) expect(now).toBe(idle);
        if (now === null) expect(server.isParent).toBe(false);
      }
      expect(server.isParent).toBe(false);
      expect(server.askedAsParent).toBe(false);
      expect(screen.queryByRole('region', { name: 'Idle wall' })).toBeNull();
    },
  );
});

describe('a signed-in parent signing out on a page closed to the wall', () => {
  it('never shows the shell failing or the server away, and lands on Today once signed out', async () => {
    const server = { isParent: true };
    stubApi({
      'GET /session': () =>
        session({
          deviceKind: 'wall',
          idleSeconds: 600,
          pinIdleSeconds: 600,
          ...(server.isParent && {
            kind: 'pin' as const,
            canAdmin: true,
            personId: ALEX,
            role: 'parent' as const,
          }),
        }),
      // Slow: the sign-out is on its way for a second, and the list of pages is refused meanwhile.
      'DELETE /session/pin': async () => {
        await new Promise((resolve) => {
          setTimeout(resolve, SECOND);
        });
        server.isParent = false;
        return new Response(null, { status: 204 });
      },
      'GET /people': () => personList(),
      'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
      'GET /notices': () => ({ notices: [] }),
      'GET /boards/{key}': () => board(),
      'GET /idle/photos': () => idlePhotos({ state: 'notFound', photos: [] }),
      'GET /modules': () =>
        moduleList({
          modules: [
            listing('today', 'Today', ['/today']),
            listing('money', 'Money', server.isParent ? ['/money'] : []),
          ],
        }),
    });
    renderUi(<App />, { route: '/money' });
    const headings = await screen.findAllByRole('heading', { name: /^Money/ });
    expect(headings.length).toBeGreaterThan(0);
    fireEvent.click(screen.getByRole('button', { name: 'Done' }));
    for (let at = 0; at < 3 * SECOND; at += STEP) {
      await act(async () => {
        await vi.advanceTimersByTimeAsync(STEP);
      });
      expect(screen.queryByText('Could not load the screens')).toBeNull();
      expect(screen.queryByText('The server cannot be reached.')).toBeNull();
    }
    expect(server.isParent).toBe(false);
    expect(screen.queryAllByRole('heading', { name: /^Money/ })).toHaveLength(0);
  });
});
