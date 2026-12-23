import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';

const keys = keysFor('system');

const SECOND = 1000;

/**
Asks for a code this browser can show. The server keeps the secret in a
cookie; the answer is only the code, when it runs out and how often to ask
whether a parent has typed it.
*/
export function useStartClaim() {
  return useChange('POST /session/claim');
}

/**
Whether a parent has typed the code yet, asked every `pollSeconds` while the
tab is showing, and not at all once `isOn` is false. It never starts a claim
of its own. It is kept per code, so a new code never starts from what the
last one read.
*/
export function useClaimState({
  code,
  isOn,
  pollSeconds,
}: {
  code: string;
  isOn: boolean;
  pollSeconds: number;
}) {
  return useQuery({
    queryKey: keys.sub('claim', { code }),
    queryFn: () => api('GET /session/claim'),
    enabled: isOn,
    retry: false,
    // Never fresh: a claim moves on another device.
    staleTime: 0,
    refetchInterval: isOn ? pollSeconds * SECOND : false,
    refetchIntervalInBackground: false,
    gcTime: 0,
  });
}
