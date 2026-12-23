import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { useFrame, useSession } from '@/shared/board';
import { moneyKeys } from './useBudget';

/**
What the server sends for a kid's Money tiles: their own goal, their own
spending money and the family's goals, as shares, counts and words. Every kid
tile reads this one answer, so it is fetched once. What the server sent is
drawn as it came: the screen never hides or filters any of it.

A kid signed in is read as themselves. A parent names whose board this is,
so a parent on a kid's page reads that kid; the server says who may.
*/
export function useKidMoney() {
  const owner = useFrame()?.personId;
  const session = useSession();
  const personId = session.data?.role === 'parent' ? owner : undefined;
  return useQuery({
    // Who reads decides what is asked: nothing is asked while the session is on its way. A session that failed is no parent.
    enabled: !session.isPending,
    queryKey: moneyKeys.sub('kid', personId === undefined ? {} : { personId }),
    queryFn: () => api('GET /money/kid', personId === undefined ? {} : { query: { personId } }),
    staleTime: 30_000,
  });
}
