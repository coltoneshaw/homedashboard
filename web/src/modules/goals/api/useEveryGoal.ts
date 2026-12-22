import type { Goal } from '@/lib/wire';
import { useGoalList } from './useGoalList';

/**
Every goal a parent may open, the closed ones too, for a list that can open one again.
*/
export function useEveryGoal() {
  const live = useGoalList();
  const closed = useGoalList({ state: 'closed' });
  const goals: Goal[] =
    live.data === undefined
      ? []
      : [
          ...live.data.goals,
          ...(closed.data?.goals ?? []).filter((goal) =>
            live.data.goals.every((each) => each.id !== goal.id),
          ),
        ];
  return { live, goals };
}
