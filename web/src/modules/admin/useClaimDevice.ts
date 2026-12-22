import { useChange } from '@/lib/useChange';

/**
Looks at the code a parent typed: which browser asked and how long ago. It
changes nothing, and every wrong code counts against the parent.
*/
export function useCheckClaim() {
  return useChange('POST /devices/claims/check', (code: string) => ({ body: { code } }));
}

/**
Adds the screen that is showing the code: it is named and made a wall or a
browser, and the screen finishes on its own.
*/
export function useClaimDevice() {
  return useChange(
    'POST /devices/claims',
    (given: { code: string; name: string; kind: 'wall' | 'browser' }) => ({ body: given }),
  );
}
