import { useChange } from '@/lib/useChange';

/**
What a buy is given: the reward and, at the bare wall, who is buying.
*/
export interface RewardBuy {
  rewardId: number;
  personId?: number;
}

/**
Buys a reward from the shop. The server says no in words: "Not enough stars yet."
*/
export function useBuyReward() {
  return useChange('POST /rewards/{id}/buy', ({ rewardId, personId }: RewardBuy) => ({
    path: { id: rewardId },
    body: personId === undefined ? {} : { personId },
  }));
}
