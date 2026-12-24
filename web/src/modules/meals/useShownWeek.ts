import { useSearchParams } from 'react-router';
import { isDay, weekOf } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { useNow } from '@/shared/board';

/**
The week the Meals page shows, by its Monday. It is in the address (`?week=`)
so a reload or a link keeps it. Nothing there, or something that is not a day,
is this week; any day is taken as the Monday of its week.
*/
export function useShownWeek() {
  const { today } = useNow();
  const [parameters, setParameters] = useSearchParams();
  const thisMonday = weekOf(today)[0] ?? today;
  const asked = parameters.get('week');
  const monday = (asked !== null && isDay(asked) ? weekOf(asked)[0] : undefined) ?? thisMonday;
  return {
    monday,
    thisMonday,
    isThisWeek: monday === thisMonday,
    /*
    Shows the week of `day`. This week leaves the address bare.
    */
    show: (day: Day) => {
      const next = weekOf(day)[0] ?? thisMonday;
      setParameters(
        (was) => {
          const kept = new URLSearchParams(was);
          if (next === thisMonday) kept.delete('week');
          else kept.set('week', next);
          return kept;
        },
        { replace: false },
      );
    },
  };
}
