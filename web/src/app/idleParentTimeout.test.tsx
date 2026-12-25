import { act, fireEvent, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { board, idlePhotos, moduleList, personList, session } from '@/test/wireFixtures';
import { App } from './App';

const PIN_IDLE = 60;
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
      'DELETE /session/pin': () => {
        server.coveredWhenSignedOut = screen.queryByRole('region', { name: 'Idle wall' }) !== null;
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

  it('signs the parent out on a touch before the photos cover the screen, and then it wakes bare', async () => {
    const server = { isParent: true, signedOut: false };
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
      'DELETE /session/pin': () => {
        server.signedOut = true;
        server.isParent = false;
        return new Response(null, { status: 204 });
      },
      'GET /people': () => personList(),
      'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
      'GET /notices': () => ({ notices: [] }),
      'GET /boards/{key}': () => board(),
      // Never ready: nobody sees the photos before the touch.
      'GET /idle/photos': () => new Promise<never>(() => undefined),
      'GET /modules': () =>
        moduleList({
          modules: [listing('today', 'Today', ['/today']), listing('money', 'Money', ['/money'])],
        }),
    });
    renderUi(<App />, { route: '/money' });
    const headings = await screen.findAllByRole('heading', { name: /^Money/ });
    expect(headings.length).toBeGreaterThan(0);
    await act(async () => {
      await vi.advanceTimersByTimeAsync((PIN_IDLE + 1) * SECOND);
    });
    expect(server.signedOut).toBe(false);
    // The timeout is due and waits for the photos; a touch does not take it back.
    fireEvent.pointerDown(document.body);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(STEP);
    });
    expect(server.signedOut).toBe(true);
  });
});
