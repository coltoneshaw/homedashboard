import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';
import type { QueryClient } from '@tanstack/react-query';
import { api, ApiError } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Session, StartFaceSession, StartPinSession } from '@/lib/wire';
import { asLeft, endLeaving, useIsLeaving } from './leaving';

/**
Who this screen is, as the server sees it: an enrolled wall, a parent who
has tapped their PIN (or a kid has tapped theirs), or nobody.
*/
export function useSession() {
  const isLeaving = useIsLeaving();
  return useQuery({
    queryKey: qk.session.all(),
    queryFn: () => api('GET /session'),
    // A screen with no server behind it is nobody, at once.
    retry: false,
    // Never fresh: who is here, a PIN, kid lock and the server's clock change
    // with no event, so any screen that mounts asks again.
    staleTime: 0,
    // While a PIN, a parent's or a kid's, is on the screen, ask again: it runs out on the
    // server's clock, and nothing else tells the screen (see useSessionEnds).
    refetchInterval: (query) => (isPinAtScreen(query.state.data) ? ASK_WHILE_PIN : false),
    // A sign-out on its way: the screen acts as nobody until the server agrees.
    ...(isLeaving && { select: asLeft }),
  });
}

const ASK_WHILE_PIN = 15_000;

/**
Drops everything fetched while a parent was here, and fetches what is on the
screen again. Marking it stale is not enough: stale data is still drawn, first
when a screen opens again and for good if the fetch fails, and a parent's
amounts must not outlast the parent. Who the screen is stays, as it was just
asked.
*/
export async function forgetWhatAParentWasSent(client: QueryClient) {
  await client.resetQueries({ predicate: (query) => query.queryKey[0] !== qk.session.all()[0] });
}

function isPinAtScreen(session: Session | undefined) {
  return session?.kind === 'pin';
}

function isParentAtScreen(session: Session | undefined) {
  return session?.canAdmin === true && session.kind === 'pin';
}

/**
Fetches everything again when a parent's PIN ends without anyone tapping
Sign out: it runs out when nobody touches the screen. What a parent was sent
(the amounts in Money) is only theirs, so the screen must not keep it: the
next fetch is what everyone at the wall is sent. Signing in and out already
fetch again; this is the third way a parent stops being there. Mounted once,
by the button that says a parent is.
*/
export function useSessionEnds() {
  const client = useQueryClient();
  const session = useSession();
  const hadParent = useRef(false);
  const isParent = isParentAtScreen(session.data);
  useEffect(() => {
    if (!isParent && hadParent.current) void forgetWhatAParentWasSent(client);
    hadParent.current = isParent;
  }, [client, isParent]);
}

/**
Signs in with a PIN on this screen: the person in `personId` if the input
names one (only their own PIN opens it), otherwise whoever the PIN belongs to. Everything this screen
holds was fetched as someone else, so all of it is fetched again.
*/
export function useStartPin() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: StartPinSession) => api('POST /session/pin', { body: input }),
    onSuccess: (session) => {
      // A new sign-in: no sign-out is on its way any more.
      endLeaving(client);
      client.setQueryData(qk.session.all(), session);
      void client.invalidateQueries();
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
      // A new sign-in: no sign-out is on its way any more.
      endLeaving(client);
      client.setQueryData(qk.session.all(), session);
      void client.invalidateQueries();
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
      client.setQueryData(qk.session.all(), await api('GET /session'));
      await client.invalidateQueries({
        predicate: (query) => query.queryKey[0] !== qk.session.all()[0],
      });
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
      client.setQueryData(qk.session.all(), await api('GET /session'));
      await client.invalidateQueries({
        predicate: (query) => query.queryKey[0] !== qk.session.all()[0],
      });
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
    client.setQueryData(qk.session.all(), adopted);
    await client.invalidateQueries({
      predicate: (query) => query.queryKey[0] !== qk.session.all()[0],
    });
  };
}
