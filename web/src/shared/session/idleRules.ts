/**
What an idle screen does, as a pure function of where it is, what kind of
device it is and how long nobody has touched it.

Three clocks, all restarted by input: short (the device's idle time, 90 s by
default), PIN (the PIN session's idle time, 5 minutes) and long (15 minutes).

| Route                               | wall device                              | browser device, or SSO |
|-------------------------------------|------------------------------------------|------------------------|
| /me/:personId                       | short: read off, end PIN, go to /        | short: read off        |
| /goals/reset, /meals/recipes/:id    | short: read off, end PIN; never leaves   | short: read off        |
| every other wall route              | short: read off, end PIN; long: go to /  | short: read off        |
| /admin/*                            | PIN: end PIN, go to /                    | PIN: end PIN           |

Only a personal dashboard flips back quickly. The Sunday reset is a sit-down
that is mostly talking and a recipe is read with messy hands, so neither ever
leaves by itself. A phone or laptop never navigates on its own.
*/
import type { Session } from '@/lib/wire';

export const LONG_IDLE_SECONDS = 15 * 60;

type IdleDevice = 'wall' | 'browser';

interface IdleInput {
  pathname: string;
  device: IdleDevice;
  /**
  The short clock: `Session.idleSeconds`.
  */
  idleSeconds: number;
  /**
  The PIN clock: `Session.pinIdleSeconds`.
  */
  pinIdleSeconds: number;
  /**
  Seconds since the last pointer or key input on this page.
  */
  elapsedSeconds: number;
}

/**
What is due by now. Each flag turns on at its moment and stays on until the
next input, so the caller acts on the change from off to on.
*/
export interface IdleActions {
  readAloudOff: boolean;
  endPin: boolean;
  goHome: boolean;
}

type RouteKind = 'admin' | 'personal' | 'stays' | 'wall';

function routeKind(pathname: string): RouteKind {
  if (pathname === '/admin' || pathname.startsWith('/admin/')) return 'admin';
  if (/^\/me\/[^/]+\/?$/.test(pathname)) return 'personal';
  if (/^\/goals\/reset\/?$/.test(pathname) || /^\/meals\/recipes\/[^/]+\/?$/.test(pathname)) {
    return 'stays';
  }
  return 'wall';
}

export function idleActions({
  pathname,
  device,
  idleSeconds,
  pinIdleSeconds,
  elapsedSeconds,
}: IdleInput): IdleActions {
  const isOnWall = device === 'wall';
  const isShortDue = elapsedSeconds >= idleSeconds;
  const isPinDue = elapsedSeconds >= pinIdleSeconds;
  const isLongDue = elapsedSeconds >= LONG_IDLE_SECONDS;

  switch (routeKind(pathname)) {
    case 'admin': {
      return { readAloudOff: false, endPin: isPinDue, goHome: isPinDue && isOnWall };
    }
    case 'personal': {
      return {
        readAloudOff: isShortDue,
        endPin: isShortDue && isOnWall,
        goHome: isShortDue && isOnWall,
      };
    }
    case 'stays': {
      return { readAloudOff: isShortDue, endPin: isShortDue && isOnWall, goHome: false };
    }
    case 'wall': {
      return {
        readAloudOff: isShortDue,
        endPin: isShortDue && isOnWall,
        goHome: isLongDue && isOnWall,
      };
    }
  }
}

/**
Which column of the table a session is in. Someone signed in through SSO is on
their own phone or laptop whatever the device row says.
*/
export function idleDevice(session: Pick<Session, 'kind' | 'deviceKind'>): IdleDevice {
  return session.kind !== 'sso' && session.deviceKind === 'wall' ? 'wall' : 'browser';
}
