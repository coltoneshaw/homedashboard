import { daysBetween, shortDay, weekdayName } from '@/lib/dates';
import type { ChoreItem } from '@/lib/wire';

/**
When a grab is due, in words, from what the server sent: "Due yesterday", "Due today", "By Thursday", "Due Dec 12" for an older late one.
*/
export function dueWords(job: ChoreItem, today: string): string | undefined {
  const on = job.dueOn;
  switch (job.due) {
    case 'late': {
      if (on === undefined) return 'Late';
      return daysBetween(on, today) === 1 ? 'Due yesterday' : `Due ${shortDay(on)}`;
    }
    case 'today': {
      return 'Due today';
    }
    case 'later': {
      return on === undefined ? 'This week' : `By ${weekdayName(on)}`;
    }
    case 'month': {
      return 'This month';
    }
  }
}
