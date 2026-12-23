/**
Whether a request is the person at the screen using it: sent within
`activeWindowMs` of a tap or key. The server counts such a request toward a
PIN session's idle time (`X-HD-Active`, docs/plan.md: only taps and typing
count). A write counts on the server whatever this says.
*/

import { isLeaving } from './leaving';

/**
How long after a tap or key a request still counts as the person's doing.
*/
export const activeWindowMs = 3000;

/**
Routes a timer asks again and again (a query with `refetchInterval`), and
the idle wall's own photos. They never count, even just after a tap: one
stray touch every so often would otherwise keep a session alive through
them. A route a poll asks is listed even where a page also reads it. `activity.test.ts` reads every query with `refetchInterval` and fails
when its route is missing here.
*/
export const neverActive: ReadonlySet<string> = new Set([
  'GET /session',
  'GET /session/claim',
  'GET /health',
  'GET /idle/photos',
  'GET /calendar/sounds',
  'GET /calendar/events',
  'GET /logs',
  'GET /stocks/quotes',
  'GET /today/leave-times',
  'GET /people',
  'GET /today/tomorrow',
]);

const seen: { at: number | undefined; isWatching: boolean } = {
  at: undefined,
  isWatching: false,
};

function touched() {
  seen.at = Date.now();
}

/**
Starts listening for taps and keys on this page, once.
*/
export function watchActivity() {
  if (typeof window === 'undefined' || seen.isWatching) return;
  seen.isWatching = true;
  addEventListener('pointerdown', touched, { capture: true, passive: true });
  addEventListener('keydown', touched, { capture: true, passive: true });
}

/**
Whether a request to `route` sent now is the person's doing. Nothing is
while a sign-out is on its way: a touch then must not keep the session.
*/
export function isActive(route: string): boolean {
  watchActivity();
  const at = seen.at ?? -Infinity;
  return !isLeaving() && !neverActive.has(route) && Date.now() - at < activeWindowMs;
}

/**
Forgets the last tap. For tests, which share one module between them.
*/
export function resetActivity() {
  seen.at = undefined;
}
