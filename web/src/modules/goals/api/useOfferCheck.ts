import { useQuery } from '@tanstack/react-query';
import { call } from '@/lib/api';
import type { GoalPicked } from '@/lib/wire';
import { goalKeys } from './goalKeys';

/**
What the module that offered a goal type says of a pick, asked once for each pick while the form is open:
whether it can be read, and a target it suggests. Nothing is asked until `picked` is whole. Nobody asked
for this, so a locked screen or a refusal gets no answer and no PIN pad; Save asks again and says why.
*/
export function useOfferCheck(typeKey: string, picked: GoalPicked | undefined) {
  return useQuery({
    queryKey: goalKeys.sub('offer-check', { key: typeKey, picked: JSON.stringify(picked ?? {}) }),
    queryFn: () =>
      call(
        'POST /goal-types/{key}/check',
        { path: { key: typeKey }, body: { picked: picked ?? {} } },
        { willAsk: false },
      ),
    enabled: picked !== undefined,
    retry: false,
    staleTime: 60_000,
  });
}
