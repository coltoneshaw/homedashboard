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
them. A route a poll asks is listed even where a page also reads it.
`GET /health` stays listed even if its poll goes: `askServerVersion` asks
it whenever the page wakes. `activity.test.ts` reads every query with `refetchInterval` and fails
when its route is missing here.
*/
export const neverActive: ReadonlySet<string> = new Set([
  'GET /session',
  'GET /session/claim',
  // A camera's picture, asked again every 10 seconds while it is on screen: a screen left looking at it is not someone using it.
  'GET /house/cameras/{id}/snapshot',
  'GET /house/vacuums/{id}/map',
  'GET /health',
  'GET /idle/photos',
  'GET /calendar/sounds',
  'GET /calendar/events',
  'GET /logs',
  'GET /stocks/quotes',
  'GET /today/leave-times',
  'GET /people',
  'GET /today/tomorrow',
  // A board with a tile that shows only when asks again every 5 minutes for the server's answer.
  'GET /boards/{key}',
]);

const seen: { at: number | undefined; isWatching: boolean } = {
  at: undefined,
  isWatching: false,
};

/**
What sets the touch time: a tap or a key, and nothing else (not focus, a
wheel or a page coming back into view).
*/
const touches: ReadonlySet<string> = new Set(['pointerdown', 'keydown']);

/**
The time now on a clock that never steps back: a kiosk whose wall clock is
corrected must not stretch the window.
*/
const clock = () => performance.now();

/**
Notes a tap or key by a person. An event a script made (`isTrusted` false)
is not a person, and is ignored.
*/
export function touchedBy(event: Pick<Event, 'type' | 'isTrusted'>) {
  if (event.isTrusted && touches.has(event.type)) seen.at = clock();
}

/**
Starts listening for taps and keys on this page, once.
*/
function watchActivity() {
  if (typeof window === 'undefined' || seen.isWatching) return;
  seen.isWatching = true;
  for (const type of touches) addEventListener(type, touchedBy, { capture: true, passive: true });
}

/**
Whether a request to `route` sent now is the person's doing. Nothing is
while a sign-out is on its way: a touch then must not keep the session.
*/
export function isActive(route: string): boolean {
  watchActivity();
  const at = seen.at ?? -Infinity;
  return !isLeaving() && !neverActive.has(route) && clock() - at < activeWindowMs;
}

/**
Forgets the last tap. For tests, which share one module between them.
*/
export function resetActivity() {
  seen.at = undefined;
}
