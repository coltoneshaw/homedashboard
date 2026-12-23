import type { RewardInput } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
A reward and what it should now be.
*/
export interface RewardChange {
  id: number;
  input: RewardInput;
}

/**
Changes a reward's words, price or place on the wheel.
*/
export function useChangeReward() {
  return useChange('PUT /rewards/{id}', ({ id, input }: RewardChange) => ({
    path: { id },
    body: input,
  }));
}
