import { useChange } from '@/lib/useChange';

/**
Spins the wheel. The server picks the prize: the answer's `redemption.rewardId` is where the wheel lands. `personId` is who is spinning at the bare wall.
*/
export function useSpin() {
  return useChange('POST /rewards/spin', (personId?: number) => ({
    body: personId === undefined ? {} : { personId },
  }));
}
