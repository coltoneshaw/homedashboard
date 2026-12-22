import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import { api, ApiError } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { StartFaceSession, StartPinSession } from '@/lib/wire';

/**
Who this screen is, as the server sees it: an enrolled wall, a parent who
has tapped their PIN, or nobody.
*/
export function useSession() {
  return useQuery({
    queryKey: qk.session.all(),
    queryFn: () => api('GET /session'),
    // A screen with no server behind it is nobody, at once.
    retry: false,
    staleTime: 30_000,
  });
}

/**
Signs in whoever the PIN belongs to on this screen. Everything this screen
holds was fetched as someone else, so all of it is fetched again.
*/
export function useStartPin() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: StartPinSession) => api('POST /session/pin', { body: input }),
    onSuccess: (session) => {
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
