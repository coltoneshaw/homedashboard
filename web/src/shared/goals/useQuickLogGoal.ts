import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { GoalSlice } from '@/lib/wire';

/**
Logs one more toward a goal from wherever its slice is shown ("I finished a
book"). The answer is the updated slice. A goal with no quick action answers
409.
*/
export function useQuickLogGoal() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (goalId: number) => apiJson<GoalSlice>('POST', `/goals/${goalId}/quick-log`),
    onSuccess: () => {
      for (const root of [qk.goals, qk.today, qk.dashboard, qk.reset]) {
        void client.invalidateQueries({ queryKey: root.all() });
      }
    },
  });
}
