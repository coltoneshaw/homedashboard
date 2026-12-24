import type { GoalSourcePick } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Asks the module that offered a goal type whether what was picked can be read, before the goal is made.
The server says no in its own words: a pick with a field missing, or a choice that is gone.
*/
export function useCheckOffer() {
  return useChange(
    'POST /goal-types/{key}/check',
    (input: { key: string; body: GoalSourcePick }) => ({
      path: { key: input.key },
      body: input.body,
    }),
  );
}
