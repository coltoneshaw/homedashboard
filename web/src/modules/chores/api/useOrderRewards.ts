import { useChange } from '@/lib/useChange';

/**
Puts the rewards in a new order: every reward's id once, in the order wanted.
*/
export function useOrderRewards() {
  return useChange('PUT /rewards/order', (ids: number[]) => ({ body: { ids } }));
}
