import type { QueryClient } from '@tanstack/react-query';
import { api, ApiError } from '@/lib/api';
import { isLeaving, setLeaving } from '@/lib/leaving';
import { qk } from '@/lib/queryKeys';
import type { Session } from '@/lib/wire';
import { dropWhatTheyWereSent } from './forget';

export { useIsLeaving } from '@/lib/leaving';

/**
How long after a sign-out that did not get through it is asked again: soon,
then every half minute for as long as it takes. It never gives up; the
server's own PIN idle time ends the session in the end, and the next
`GET /session` then says nobody.
*/
export const leaveAgainMs: readonly number[] = [2000, 5000, 15_000, 30_000];

/**
How long a touch waits for the sign-out it asks for before it takes the
server as away.
*/
export const touchLeaveMs = 5000;

/**
What one try came to: signed out (or nobody was signed in any more), the
server answered and still has the session, or the server was not reached.
*/
export type Leave = 'gone' | 'refused' | 'away';

const sessionKey = qk.session.all();
/**
The one sign-out under way on this screen: its next try, how many it has
had, and the try in flight.
*/
const run: {
  timer?: ReturnType<typeof setTimeout> | undefined;
  tries: number;
  trying?: Promise<Leave> | undefined;
} = { tries: 0 };

/**
The session as the screen should act on it: nobody signed in while a sign-out
is on its way, whatever the server still says.
*/
export function asLeft(session: Session): Session {
  if (session.kind !== 'pin') return session;
  const { personId: _person, role: _role, pinExpiresAt: _expires, ...device } = session;
  return { ...device, kind: 'device', canAdmin: false };
}

/**
Ends a sign-out on its way: the server confirmed it, or says nobody is signed
in. The screen fetches again as itself.
*/
export function endLeaving(client: QueryClient) {
  clearTimeout(run.timer);
  run.timer = undefined;
  run.tries = 0;
  if (!isLeaving()) return;
  setLeaving(false);
  // Everything was dropped when the sign-out began. What answered since (the
  // idle photos, a late write) answered as the parent: it goes too, and what
  // is on the screen is asked for now, as the bare wall.
  dropWhatTheyWereSent(client, null, { refetch: true, again: true });
}

async function tryOnce(client: QueryClient): Promise<Leave> {
  try {
    await api('DELETE /session/pin');
  } catch (error) {
    let now: Session;
    try {
      now = await api('GET /session');
    } catch {
      return 'away';
    }
    client.setQueryData(sessionKey, now);
    if (now.kind !== 'pin') {
      endLeaving(client);
      return 'gone';
    }
    return error instanceof ApiError && error.status > 0 ? 'refused' : 'away';
  }
  try {
    client.setQueryData(sessionKey, await api('GET /session'));
  } catch {
    // Signed out all the same; the screen asks who it is again soon.
  }
  endLeaving(client);
  return 'gone';
}

function again(client: QueryClient) {
  clearTimeout(run.timer);
  const wait = leaveAgainMs[Math.min(run.tries, leaveAgainMs.length - 1)] ?? 30_000;
  run.tries += 1;
  run.timer = setTimeout(() => {
    void leaveNow(client);
  }, wait);
}

/**
Tries the sign-out now (once at a time), and if it did not go through, again
later.
*/
function leaveNow(client: QueryClient): Promise<Leave> {
  if (run.trying) return run.trying;
  clearTimeout(run.timer);
  run.trying = (async () => {
    try {
      const outcome = await tryOnce(client);
      if (outcome !== 'gone' && isLeaving()) again(client);
      return outcome;
    } finally {
      run.trying = undefined;
    }
  })();
  return run.trying;
}

/**
Signs whoever is on the screen out, for sure. From this moment the screen is
a bare wall (`lib/leaving`): the session reads as nobody, every answer is
dropped (but what is the same for everyone), and nothing else is asked until the server confirms the sign-out or
says nobody is signed in. It does not stop when the page that asked goes
away.
*/
export async function startLeaving(client: QueryClient): Promise<Leave> {
  if (!isLeaving()) {
    setLeaving(true);
    run.tries = 0;
    // The screen is nobody from now: what the person was sent goes at once,
    // and nothing is asked until the server agrees.
    dropWhatTheyWereSent(client, null, { refetch: false });
  }
  return leaveNow(client);
}

/**
A touch on a wall while a sign-out is on its way: tries it again at once,
and waits at most `touchLeaveMs` for the answer.
*/
export function leaveOnTouch(client: QueryClient): Promise<Leave> {
  return Promise.race([
    leaveNow(client),
    new Promise<Leave>((resolve) => {
      setTimeout(() => {
        resolve('away');
      }, touchLeaveMs);
    }),
  ]);
}

/**
Forgets a sign-out on its way. For tests, which share one module between
them.
*/
export function resetLeaving() {
  clearTimeout(run.timer);
  run.timer = undefined;
  run.tries = 0;
  run.trying = undefined;
  setLeaving(false);
}
