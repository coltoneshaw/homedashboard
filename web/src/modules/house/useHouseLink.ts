import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { HouseLinkStatus } from '@/lib/wire';

/**
Where the Home Assistant link stands, drawn on the Link panel.
*/
export type LinkState = 'none' | 'made' | 'linked' | 'down' | 'refused' | 'turned-away';

/**
Which of the six states the server's status is. A refusal counts only when
it came after the link last stood: an older one is history.
*/
export function linkStateOf(status: HouseLinkStatus, hasSecret: boolean): LinkState {
  if (!status.hasToken) return 'none';
  if (hasSecret) return 'made';
  const refusal = status.refusal;
  const since = status.linked ? status.connectedSince : status.downSince;
  const isFresh = refusal !== undefined && (since === undefined || refusal.at >= since);
  if (status.linked) {
    return isFresh && refusal.code === 'already_linked' ? 'turned-away' : 'linked';
  }
  if (isFresh && refusal.code !== 'revoked') return 'refused';
  if (status.downSince !== undefined) return 'down';
  return 'made';
}

/**
The link's status, a parent only.
*/
export function useHouseLinkStatus() {
  return useQuery({
    queryKey: qk.tokens.sub('house-link-status'),
    queryFn: () => api('GET /house/link/status'),
  });
}

/**
Makes the link token, or a new one that ends the old. The secret is kept
here, in this screen's memory only, until the parent leaves or hides it.
*/
export function useMakeLinkToken() {
  const [secret, setSecret] = useState<string>();
  const make = useChange('POST /house/link/token', undefined, {
    gcTime: 0,
    after: (made) => {
      setSecret(made.secret);
    },
  });
  return {
    make,
    secret,
    hide: () => {
      setSecret(undefined);
    },
  };
}

/**
Ends the link at once and takes the token away.
*/
export function useRevokeLinkToken() {
  return useChange('DELETE /house/link/token', undefined, { gcTime: 0 });
}
