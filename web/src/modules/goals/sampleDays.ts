import { addDays, daysBetween, longDay, weekdayOf } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { Goal } from './goalsFixtures';

interface Mark {
  label: string;
  state: 'done' | 'missed' | 'now' | 'open';
}

/**
Marks written for one day moved to another: those before it are as they were
(one still open is missed, a stale `now` is done), it is `now`, those after are open.
*/
function around(marks: readonly Mark[], at: number): readonly Mark[] {
  return marks.map((mark, index) => {
    if (index === at) return { ...mark, state: 'now' };
    if (index > at) return { ...mark, state: 'open' };
    if (mark.state === 'open') return { ...mark, state: 'missed' };
    return mark.state === 'now' ? { ...mark, state: 'done' } : mark;
  });
}

/**
Four of one weekday of the month, the third being the next one: "4, 11, 18, 25".
*/
function weekdays(marks: readonly Mark[], weekday: number, today: Day): readonly Mark[] {
  const next = addDays(today, (weekday - weekdayOf(today) + 7) % 7);
  return marks.map((mark, index) => ({
    ...mark,
    label: String(Number(addDays(next, (index - 2) * 7).slice(8))),
  }));
}

/**
The next Christmas Day on or after `today`.
*/
function christmasAfter(today: Day): Day {
  const year = Number(today.slice(0, 4));
  const this_ = `${year}-12-25`;
  return today <= this_ ? this_ : `${year + 1}-12-25`;
}

/**
The sample goals as they stand today: the Christmas countdown, the month
and week marks and the weekday dates all follow the clock, never the day
the sample was written.
*/
export function goalsOn(goals: readonly Goal[], today: Day): readonly Goal[] {
  const month = Number(today.slice(5, 7)) - 1;
  const weekday = weekdayOf(today) - 1;
  return goals.map((goal) => {
    const { progress } = goal;
    if (progress.kind === 'countdown' && goal.id === 'g-christmas') {
      const christmas = christmasAfter(today);
      return {
        ...goal,
        progress: { ...progress, count: daysBetween(today, christmas) },
        due: longDay(christmas),
      };
    }
    if (progress.kind === 'time' && progress.marks.length === 12) {
      return { ...goal, progress: { ...progress, marks: around(progress.marks, month) } };
    }
    if (progress.kind === 'rhythm' && progress.marks.length === 7) {
      return { ...goal, progress: { ...progress, marks: around(progress.marks, weekday) } };
    }
    if (progress.kind === 'rhythm' && progress.marks.length === 4) {
      const day = goal.id === 'g-outdoors' ? 6 : 5;
      return { ...goal, progress: { ...progress, marks: weekdays(progress.marks, day, today) } };
    }
    return goal;
  });
}
