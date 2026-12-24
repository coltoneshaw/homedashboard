import { useChange } from '@/lib/useChange';
import type { SetupInput } from '@/lib/wire';

/**
Looks at the setup code the server printed: which form comes next. It spends
nothing, and every wrong code counts against this address. The code rides
in the request only: with a gcTime of 0 it leaves the mutation cache.
*/
export function useCheckSetup() {
  return useChange('POST /session/setup/check', (setupCode: string) => ({ body: { setupCode } }), {
    gcTime: 0,
  });
}

/**
Sets this browser up as its household's first screen. The answer is the
session the browser now has; the caller keeps it until the person moves on.
The code and the PIN ride in the request only: with a gcTime of 0 they leave
the mutation cache.
*/
export function useFinishSetup() {
  return useChange('POST /session/setup', (given: SetupInput) => ({ body: given }), {
    gcTime: 0,
  });
}
