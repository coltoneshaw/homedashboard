import { useChange } from '@/lib/useChange';
import type { SetupInput } from '@/lib/wire';

/**
Looks at the setup code the server printed: which form comes next. It spends
nothing, and every wrong code counts against this address.
*/
export function useCheckSetup() {
  return useChange('POST /session/setup/check', (setupCode: string) => ({ body: { setupCode } }));
}

/**
Sets this browser up as its household's first screen. The answer is the
session the browser now has; the caller keeps it until the person moves on.
*/
export function useFinishSetup() {
  return useChange('POST /session/setup', (given: SetupInput) => ({ body: given }));
}
