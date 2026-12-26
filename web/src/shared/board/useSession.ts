import { hashKey, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import type { QueryClient } from '@tanstack/react-query';
import { api, ApiError, call } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Session, StartFaceSession, StartPinSession } from '@/lib/wire';
import { isLeaving } from '@/lib/leaving';
import { dropWhatTheyWereSent, holdFor } from './forget';
import { asLeft, endLeaving, useIsLeaving } from './leaving';

/**
How long a screen waits to hear who it is. A read that has not answered by
then is called off and fails, so the shell says so and asks again, rather
than staying blank.
*/
const SESSION_WAIT_MS = 15_000;

/**
GET /session, called off and failed once it has waited `ms` (or when the
query itself is called off). The next ask is a request of its own.
*/
async function askWithin(ms: number, outer: AbortSignal) {
  const controller = new AbortController();
  const stop = () => {
    controller.abort();
  };
  outer.addEventListener('abort', stop);
  let timer: ReturnType<typeof setTimeout> | undefined;
  const late = new Promise<never>((_resolve, reject) => {
    timer = setTimeout(() => {
      controller.abort();
      reject(new ApiError(0, 'The server did not answer.'));
    }, ms);
  });
  try {
    return await Promise.race([
      call('GET /session', undefined, { signal: controller.signal }),
      late,
    ]);
  } finally {
    clearTimeout(timer);
    outer.removeEventListener('abort', stop);
  }
}

/**
Who this screen is, as the server sees it: an enrolled wall, a parent who
has tapped their PIN (or a kid has tapped theirs), or nobody.
*/
export function useSession() {
  const isLeaving = useIsLeaving();
  return useQuery({
    queryKey: qk.session.all(),
    queryFn: ({ signal }) => askWithin(SESSION_WAIT_MS, signal),
    // A screen with no server behind it is nobody, at once.
    retry: false,
    // Who is here, a PIN, kid lock and the server's clock change with no event,
    // so a screen that opens asks again. But the parts of one screen mount over a
    // second or two, and each asked: fresh for a moment, so they share one answer.
    staleTime: SESSION_SHARED_MS,
    // While a PIN, a parent's or a kid's, is on the screen, ask again: it runs out on the
    // server's clock, and nothing else tells the screen (see useSessionEnds).
    refetchInterval: (query) => askAgainIn(query.state.data),
    // A sign-out on its way: the screen acts as nobody until the server agrees.
    ...(isLeaving && { select: asLeft }),
  });
}

const ASK_WHILE_PIN = 15_000;

/**
How often an away wall asks whether it is still away, besides the event: a missed event never
leaves the house shut for long.
*/
const ASK_WHILE_AWAY = 30_000;

export function askAgainIn(session: Session | undefined) {
  if (isPinAtScreen(session)) return ASK_WHILE_PIN;
  return session?.away ? ASK_WHILE_AWAY : false;
}

/**
How long one answer to "who is here" serves every part that mounts: the parts of one screen
arriving together, not a screen opened later.
*/
const SESSION_SHARED_MS = 2000;

/**
Drops what was sent to whoever was signed in here, now that the screen is
someone else (`dropWhatTheyWereSent`): every answer but who the screen is and
those the server marked as the same for every reader. What is on the screen
is fetched again as whoever is here now.
*/
export function forgetWhatTheyWereSent(client: QueryClient) {
  dropWhatTheyWereSent(client, readerNow(client), { refetch: true });
}

function isPinAtScreen(session: Session | undefined) {
  return session?.kind === 'pin';
}

/**
Who the screen reads as: the person signed in and their role, null for
nobody, or undefined while the session is not answered yet. Everything that
asks whether the reader changed asks this.
*/
export function readerOf(session: Session | undefined): string | null | undefined {
  if (session === undefined) return undefined;
  // A person and their role: a parent made a kid while signed in is someone
  // else to the screen.
  return session.personId === undefined
    ? null
    : `${String(session.personId)}:${session.role ?? ''}`;
}

/**
The person the screen acts as now: nobody while a sign-out is on its way,
whatever the server still says.
*/
function readerNow(client: QueryClient): string | null {
  return isLeaving() ? null : (readerOf(client.getQueryData<Session>(qk.session.all())) ?? null);
}

/**
Drops what was sent to the person signed in here the moment the session
says someone else is: a PIN, a parent's or a kid's, runs out on the server's
clock, a sign-out lands, or someone signs in, over nobody or over someone
else. It reads every answer the session is given, before the screen is drawn
with it, so not one frame shows the old reader's answers to the new one.
Mounted once in each shell, by `HereHost`.
*/
export function useSessionEnds() {
  const client = useQueryClient();
  useEffect(() => {
    const now = client.getQueryData<Session>(qk.session.all());
    if (now) holdFor(client, readerNow(client));
    return client.getQueryCache().subscribe((event) => {
      if (
        event.query.queryHash !== sessionHash ||
        event.type !== 'updated' ||
        event.action.type !== 'success'
      ) {
        return;
      }
      const reader = readerNow(client);
      holdFor(client, reader);
      dropWhatTheyWereSent(client, reader, { refetch: !isLeaving() });
    });
  }, [client]);
}

const sessionHash = hashKey(qk.session.all());

/**
Takes a session the server just gave this screen as who it is: the one way
any shell code changes who the screen is. When the reader is someone else
now, or the browser has just become a screen (`isNewScreen`), what was
fetched before is dropped at once and fetched again, but for what the server
marked as the same for every reader (`dropWhatTheyWereSent`). The same
person again (their PIN tapped twice) only marks the answers stale.
*/
export function seenAs(client: QueryClient, session: Session, { isNewScreen = false } = {}) {
  const before = readerNow(client);
  const reader = readerOf(session) ?? null;
  // A poll sent before this can land after it and say who was here then.
  void client.cancelQueries({ queryKey: qk.session.all() });
  // The session first: what is fetched again is fetched, and kept, as them.
  // The session's own rule (`useSessionEnds`) may drop on this already;
  // dropping again for the same reader does nothing.
  client.setQueryData(qk.session.all(), session);
  if (isNewScreen || before !== reader) {
    dropWhatTheyWereSent(client, reader, { refetch: true, again: isNewScreen });
  } else {
    void client.invalidateQueries();
  }
}

/**
After a sign-in: no sign-out is on its way any more, and the screen is
whoever signed in.
*/
function afterSignIn(client: QueryClient, session: Session) {
  endLeaving(client);
  seenAs(client, session);
}

/**
Signs in with a PIN on this screen: the person in `personId` if the input
names one (only their own PIN opens it), otherwise whoever the PIN belongs to. Everything this screen
holds was fetched as someone else, so all of it is fetched again. The PIN
rides in the request only: with a gcTime of 0 the finished sign-in leaves the
mutation cache once nobody holds it, and `PinAsk` lets go as soon as it settles.
*/
export function useStartPin() {
  const client = useQueryClient();
  return useMutation({
    gcTime: 0,
    mutationFn: (input: StartPinSession) => api('POST /session/pin', { body: input }),
    onSuccess: (session) => {
      afterSignIn(client, session);
    },
  });
}

/**
Signs in the kid whose face was tapped, on a wall, when they have no PIN.
Like a PIN, it changes who the screen is, so everything is fetched again.
*/
export function useStartFace() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: StartFaceSession) => api('POST /session/face', { body: input }),
    onSuccess: (session) => {
      afterSignIn(client, session);
    },
  });
}

const FORBIDDEN = 403;

/**
Asks the server who this screen is again whenever it refuses something as
not a parent's to do: a parent's PIN runs out when nobody touches the
screen, and the first the app hears of it is that refusal.
*/
export function useSessionFollowsRefusals() {
  const client = useQueryClient();
  useEffect(() => {
    const check = (error: unknown) => {
      if (error instanceof ApiError && error.status === FORBIDDEN) {
        void client.invalidateQueries({ queryKey: qk.session.all() });
      }
    };
    const stopQueries = client.getQueryCache().subscribe((event) => {
      if (event.type === 'updated' && event.action.type === 'error') check(event.action.error);
    });
    const stopChanges = client.getMutationCache().subscribe((event) => {
      if (event.type === 'updated' && event.action.type === 'error') check(event.action.error);
    });
    return () => {
      stopQueries();
      stopChanges();
    };
  }, [client]);
}

/**
Enrolls this browser as the device an enroll link names, then asks the server
who the screen is now: everything fetched before was fetched as nobody, so
all of it is fetched again. The token is a credential: it goes in the body
and nowhere else.
*/
export function useEnrollDevice() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (token: string) => {
      await api('POST /session/device', { body: { token } });
      seenAs(client, await api('GET /session'), { isNewScreen: true });
    },
  });
}

/**
Finishes a claim: the code this browser showed was typed by a parent, so the
server gives this browser its device token. Then it asks who the screen is
now, as `useEnrollDevice` does, and everything fetched as nobody is fetched
again. The claim's secret is a cookie; nothing is sent.
*/
export function useFinishClaim() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      await api('POST /session/claim/finish');
      seenAs(client, await api('GET /session'), { isNewScreen: true });
    },
  });
}

/**
Takes the session an answer gave this browser (a setup, say) as who the
screen is, and fetches everything again: all of it was fetched as nobody.
Returns the function that does it, so a screen can show a last word first.
*/
export function useAdoptSession() {
  const client = useQueryClient();
  return async (adopted: Session) => {
    seenAs(client, adopted, { isNewScreen: true });
    await Promise.resolve();
  };
}
