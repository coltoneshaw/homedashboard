import { act, fireEvent, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { resetActivity } from '@/lib/activity';
import type { Session } from '@/lib/wire';
import { useReadAloud } from '@/shared/read/useReadAloud';
import { renderUi, stubApi } from '@/test/renderUi';
import { useIdleReturn } from './useIdleReturn';

function WallScreen() {
  useIdleReturn();
  const readAloud = useReadAloud();
  return (
    <>
      <p>Still here</p>
      <button type="button" data-read-toggle="" onClick={readAloud.toggle}>
        {readAloud.on ? 'Reading' : 'Read to me'}
      </button>
    </>
  );
}

function AdminScreen() {
  useIdleReturn();
  return <p>Still here</p>;
}

const PARENT_PIN: Partial<Session> = { kind: 'pin', personId: 1, role: 'parent', canAdmin: true };

/**
Stubs the API and counts how many times the PIN session was ended.
*/
function countPinEnds(): () => number {
  let ended = 0;
  stubApi({
    'DELETE /api/v1/session/pin': () => {
      ended += 1;
      return new Response(null, { status: 204 });
    },
  });
  return () => ended;
}

async function wait(seconds: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(seconds * 1000);
  });
}

beforeEach(() => {
  vi.useFakeTimers();
  resetActivity();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('useIdleReturn', () => {
  it('flips a personal dashboard on the wall back to the family view at the short time', async () => {
    const pinEnds = countPinEnds();
    renderUi(<WallScreen />, { route: '/me/1', path: '/me/:personId', session: PARENT_PIN });
    fireEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    expect(screen.getByRole('button', { name: 'Reading' })).toBeInTheDocument();

    await wait(89);
    expect(screen.getByText('Still here')).toBeInTheDocument();
    expect(pinEnds()).toBe(0);

    await wait(2);
    expect(screen.getByText('Went to /')).toBeInTheDocument();
    expect(pinEnds()).toBe(1);
  });

  it('does not end a PIN session there is not', async () => {
    const pinEnds = countPinEnds();
    renderUi(<WallScreen />, { route: '/me/3', path: '/me/:personId' });
    await wait(91);
    expect(screen.getByText('Went to /')).toBeInTheDocument();
    expect(pinEnds()).toBe(0);
  });

  it('on /goals only ends the PIN session and turns reading off, then leaves at 15 minutes', async () => {
    const pinEnds = countPinEnds();
    renderUi(<WallScreen />, { route: '/goals', path: '/goals', session: PARENT_PIN });
    fireEvent.click(screen.getByRole('button', { name: 'Read to me' }));

    await wait(91);
    expect(screen.getByText('Still here')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read to me' })).toBeInTheDocument();
    expect(pinEnds()).toBe(1);

    await wait(800);
    expect(screen.getByText('Still here')).toBeInTheDocument();

    await wait(10);
    expect(screen.getByText('Went to /')).toBeInTheDocument();
    expect(pinEnds()).toBe(1);
  });

  it.each([
    ['/goals/reset', '/goals/reset'],
    ['/meals/recipes/7', '/meals/recipes/:recipeId'],
  ])('never leaves %s, however long nobody touches it', async (route, path) => {
    const pinEnds = countPinEnds();
    renderUi(<WallScreen />, { route, path, session: PARENT_PIN });
    await wait(3 * 60 * 60);
    expect(screen.getByText('Still here')).toBeInTheDocument();
    expect(pinEnds()).toBe(1);
  });

  it.each([
    ['/me/1', '/me/:personId'],
    ['/goals', '/goals'],
    ['/', '/'],
  ])('never navigates or ends the PIN session on a browser device at %s', async (route, path) => {
    const pinEnds = countPinEnds();
    renderUi(<WallScreen />, {
      route,
      path,
      session: { ...PARENT_PIN, deviceKind: 'browser' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Read to me' }));

    await wait(3 * 60 * 60);
    expect(screen.getByText('Still here')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read to me' })).toBeInTheDocument();
    expect(pinEnds()).toBe(0);
  });

  it('starts every clock again on input', async () => {
    const pinEnds = countPinEnds();
    renderUi(<WallScreen />, { route: '/me/1', path: '/me/:personId', session: PARENT_PIN });

    await wait(60);
    fireEvent.pointerDown(document.body);
    await wait(60);
    expect(screen.getByText('Still here')).toBeInTheDocument();
    expect(pinEnds()).toBe(0);

    await wait(31);
    expect(screen.getByText('Went to /')).toBeInTheDocument();
  });

  it('ends the PIN session again after input and another idle stretch', async () => {
    const pinEnds = countPinEnds();
    renderUi(<WallScreen />, { route: '/goals', path: '/goals', session: PARENT_PIN });
    await wait(91);
    expect(pinEnds()).toBe(1);

    fireEvent.keyDown(document.body, { key: 'a' });
    await wait(91);
    expect(pinEnds()).toBe(2);
  });

  it('in Admin on the wall, ends the PIN session at the PIN time and goes home', async () => {
    const pinEnds = countPinEnds();
    renderUi(<AdminScreen />, {
      route: '/admin/people',
      path: '/admin/people',
      theme: 'admin',
      session: PARENT_PIN,
    });
    await wait(299);
    expect(screen.getByText('Still here')).toBeInTheDocument();
    expect(pinEnds()).toBe(0);

    await wait(2);
    expect(screen.getByText('Went to /')).toBeInTheDocument();
    expect(pinEnds()).toBe(1);
  });

  it('in Admin in a browser, ends the PIN session at the PIN time and stays', async () => {
    const pinEnds = countPinEnds();
    renderUi(<AdminScreen />, {
      route: '/admin/people',
      path: '/admin/people',
      theme: 'admin',
      session: { ...PARENT_PIN, deviceKind: 'browser' },
    });
    await wait(301);
    expect(pinEnds()).toBe(1);

    await wait(3 * 60 * 60);
    expect(screen.getByText('Still here')).toBeInTheDocument();
    expect(pinEnds()).toBe(1);
  });

  it('leaves an SSO parent in Admin alone: there is no PIN session to end', async () => {
    const pinEnds = countPinEnds();
    renderUi(<AdminScreen />, {
      route: '/admin/people',
      path: '/admin/people',
      theme: 'admin',
      session: { kind: 'sso', personId: 1, role: 'parent', canAdmin: true },
    });
    await wait(3 * 60 * 60);
    expect(screen.getByText('Still here')).toBeInTheDocument();
    expect(pinEnds()).toBe(0);
  });
});
