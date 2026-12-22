import { keysFor } from '@/lib/queryKeys';

/**
The Goals module's query keys. The root is the module id, so a write that tells `goals` makes every one of these stale.
*/
export const goalKeys = keysFor('goals');
