import { IconTarget } from '@tabler/icons-react';
import { useFamily } from '@/shared/board';
import type { DockAdd } from '@/shared/ds';
import { useGoalPlus } from './api/useGoalPlus';
import { useLogEntry } from './api/useLogEntry';
import { setLastLogged } from './lastLogged';
import { logWords } from './logWords';

/**
The goals marked "Show under +", first in the dock's Add list: one tap counts
one for today, and Undo shows on the goal's tile right after. A goal with
several numbers (a parent sees each kid's) names whose each one is.
*/
export function usePlusTaps(): readonly DockAdd[] {
  const plus = useGoalPlus();
  const log = useLogEntry();
  const family = useFamily();
  const items = plus.data?.items ?? [];
  return items.map((item) => {
    const isOneOfSeveral = items.filter((other) => other.goalId === item.goalId).length > 1;
    const person = family.people.find((one) => one.id === item.personId);
    // Under + a goal with no words of its own is named by its title.
    const words = logWords(item, item.title);
    return {
      id: `goals.tap.${String(item.goalId)}.${String(item.trackId)}`,
      label: isOneOfSeveral && person ? `${words}, ${person.name}` : words,
      icon: IconTarget,
      onPick: () => {
        setLastLogged(item.goalId, item.trackId, undefined);
        log.mutate(
          { id: item.goalId, entry: { trackId: item.trackId, valueMilli: item.valueMilli } },
          {
            onSuccess: (entry) => {
              setLastLogged(item.goalId, item.trackId, entry.id);
            },
          },
        );
      },
    };
  });
}
