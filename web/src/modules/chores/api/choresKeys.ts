import { keysFor } from '@/lib/queryKeys';

/**
The Chores module's query keys. The root is the module id, so a write that tells `chores` makes every one of these stale. The star bank is the platform's `qk.stars`.
*/
export const choresKeys = keysFor('chores');
