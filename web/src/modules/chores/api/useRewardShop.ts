import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { choresKeys } from './choresKeys';

/**
The shop: the balance, the spin cost, the rewards in order (with which are on the wheel) and the last thing got.
*/
export function useRewardShop() {
  return useQuery({
    queryKey: choresKeys.sub('shop'),
    queryFn: () => api('GET /rewards'),
  });
}
