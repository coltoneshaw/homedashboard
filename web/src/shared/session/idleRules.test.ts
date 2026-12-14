import { describe, expect, it } from 'vitest';
import { session } from '@/test/wireFixtures';
import { LONG_IDLE_SECONDS, idleActions, idleDevice } from './idleRules';

const SHORT = 90;
const PIN = 300;

function at(pathname: string, device: 'wall' | 'browser', elapsedSeconds: number) {
  return idleActions({
    pathname,
    device,
    idleSeconds: SHORT,
    pinIdleSeconds: PIN,
    elapsedSeconds,
  });
}

const NOTHING = { readAloudOff: false, endPin: false, goHome: false };

describe('idleActions', () => {
  it('waits 15 minutes for the long clock', () => {
    expect(LONG_IDLE_SECONDS).toBe(900);
  });

  it.each(['/', '/me/3', '/goals', '/goals/reset', '/meals/recipes/7', '/admin/people'])(
    'does nothing at %s before the short time, on either kind of device',
    (pathname) => {
      expect(at(pathname, 'wall', SHORT - 1)).toEqual(NOTHING);
      expect(at(pathname, 'browser', SHORT - 1)).toEqual(NOTHING);
    },
  );

  describe('a personal dashboard, /me/:personId', () => {
    it('on the wall: at the short time, Read to me off, PIN ended, back to the family view', () => {
      expect(at('/me/3', 'wall', SHORT)).toEqual({
        readAloudOff: true,
        endPin: true,
        goHome: true,
      });
    });

    it('in a browser: at the short time, Read to me off and nothing else, ever', () => {
      expect(at('/me/3', 'browser', SHORT)).toEqual({ ...NOTHING, readAloudOff: true });
      expect(at('/me/3', 'browser', LONG_IDLE_SECONDS * 10)).toEqual({
        ...NOTHING,
        readAloudOff: true,
      });
    });
  });

  describe.each(['/goals/reset', '/meals/recipes/7'])('a screen that stays, %s', (pathname) => {
    it('on the wall: Read to me off and PIN ended at the short time; never leaves', () => {
      expect(at(pathname, 'wall', SHORT)).toEqual({
        readAloudOff: true,
        endPin: true,
        goHome: false,
      });
      expect(at(pathname, 'wall', LONG_IDLE_SECONDS * 10).goHome).toBe(false);
    });

    it('in a browser: Read to me off at the short time and nothing else, ever', () => {
      expect(at(pathname, 'browser', LONG_IDLE_SECONDS * 10)).toEqual({
        ...NOTHING,
        readAloudOff: true,
      });
    });
  });

  describe.each(['/', '/goals', '/goals/12', '/calendar', '/chores', '/meals', '/house'])(
    'every other wall route, %s',
    (pathname) => {
      it('on the wall: Read to me off and PIN ended at the short time, still there', () => {
        expect(at(pathname, 'wall', SHORT)).toEqual({
          readAloudOff: true,
          endPin: true,
          goHome: false,
        });
        expect(at(pathname, 'wall', LONG_IDLE_SECONDS - 1).goHome).toBe(false);
      });

      it('on the wall: back to the family view at 15 minutes', () => {
        expect(at(pathname, 'wall', LONG_IDLE_SECONDS)).toEqual({
          readAloudOff: true,
          endPin: true,
          goHome: true,
        });
      });

      it('in a browser: Read to me off at the short time and nothing else, ever', () => {
        expect(at(pathname, 'browser', SHORT)).toEqual({ ...NOTHING, readAloudOff: true });
        expect(at(pathname, 'browser', LONG_IDLE_SECONDS * 10)).toEqual({
          ...NOTHING,
          readAloudOff: true,
        });
      });
    },
  );

  describe.each(['/admin', '/admin/people', '/admin/goals'])('Admin, %s', (pathname) => {
    it('does nothing at the short time', () => {
      expect(at(pathname, 'wall', SHORT)).toEqual(NOTHING);
      expect(at(pathname, 'browser', PIN - 1)).toEqual(NOTHING);
    });

    it('on the wall: at the PIN time, PIN ended and back to the family view', () => {
      expect(at(pathname, 'wall', PIN)).toEqual({
        readAloudOff: false,
        endPin: true,
        goHome: true,
      });
    });

    it('in a browser: at the PIN time, PIN ended, and it stays where it is', () => {
      expect(at(pathname, 'browser', PIN)).toEqual({
        readAloudOff: false,
        endPin: true,
        goHome: false,
      });
      expect(at(pathname, 'browser', LONG_IDLE_SECONDS * 10).goHome).toBe(false);
    });
  });

  it("uses the device's own idle time", () => {
    const input = { pathname: '/me/3', device: 'wall', pinIdleSeconds: PIN } as const;
    expect(idleActions({ ...input, idleSeconds: 30, elapsedSeconds: 30 }).goHome).toBe(true);
    expect(idleActions({ ...input, idleSeconds: 600, elapsedSeconds: 599 }).goHome).toBe(false);
  });

  it('does not take a route that only starts like /admin for Admin', () => {
    expect(at('/administer', 'wall', SHORT).readAloudOff).toBe(true);
  });
});

describe('idleDevice', () => {
  it('is the wall for a wall device, with or without a PIN session on it', () => {
    expect(idleDevice(session())).toBe('wall');
    expect(idleDevice(session({ kind: 'pin', personId: 1, role: 'parent' }))).toBe('wall');
  });

  it('is a browser for a browser device', () => {
    expect(idleDevice(session({ deviceKind: 'browser' }))).toBe('browser');
  });

  it('is a browser for anyone signed in through SSO', () => {
    expect(idleDevice(session({ kind: 'sso', deviceKind: 'wall' }))).toBe('browser');
    const { deviceKind: _none, ...noDevice } = session({ kind: 'sso' });
    expect(idleDevice(noDevice)).toBe('browser');
  });
});
