import type { RewardInput } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Adds a reward to the shop. The server says no in words: a title that is too long, a price out of range.
*/
export function useAddReward() {
  return useChange('POST /rewards', (body: RewardInput) => ({ body }));
}
