import { daysBetween, monthName } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { GoalPoint } from '@/lib/wire';

/**
One day of the running total of a year.
*/
export interface Running {
  on: Day;
  /**
  Everything counted so far this year.
  */
  doneMilli: number;
  /**
  Everything that had come due so far; left out when the goal has no pace.
  */
  dueMilli?: number;
}

/**
What a year of a total says about itself, worked out from its days.
*/
export interface Year {
  running: Running[];
  /**
  What was counted in all.
  */
  totalMilli: number;
  /**
  The months the year has days in, each with whether it ended ahead of what had come due.
  */
  months: { month: string; isAhead: boolean }[];
  /**
  The month with the most counted; left out when nothing was.
  */
  best?: { name: string; gainMilli: number };
  /**
  The most days in a row with nothing counted between two entries, and the month it ended in.
  */
  gap?: { days: number; name: string };
  /**
  How far ahead of what had come due the year stands; left out with no pace.
  */
  aheadMilli?: number;
}

/**
What a point adds to a running total. A point's value counts everything in its window up to its day, so a rise adds the difference and a fall is a new window that starts over.
*/
function added(value: number, before: number): number {
  return value >= before ? value - before : value;
}

/**
Reads a year's points, which are the days something was entered, into a running total.
*/
export function readYear(points: readonly GoalPoint[]): Year {
  const running: Running[] = [];
  const gains = new Map<string, number>();
  const standing = new Map<string, boolean>();
  let done = 0;
  let due = 0;
  let before = 0;
  let dueBefore = 0;
  let hasDue = false;
  let gap: { days: number; name: string } | undefined;
  let last: Day | undefined;
  for (const point of points) {
    const rise = added(point.valueMilli, before);
    before = point.valueMilli;
    done += rise;
    if (point.dueMilli !== undefined) {
      hasDue = true;
      due += added(point.dueMilli, dueBefore);
      dueBefore = point.dueMilli;
    }
    const month = point.on.slice(0, 7);
    gains.set(month, (gains.get(month) ?? 0) + rise);
    standing.set(month, done >= due);
    if (rise > 0) {
      const days = last === undefined ? 0 : daysBetween(last, point.on) - 1;
      if (days > (gap?.days ?? 0)) gap = { days, name: monthName(point.on) };
      last = point.on;
    }
    running.push({ on: point.on, doneMilli: done, ...(hasDue && { dueMilli: due }) });
  }
  const top = [...gains].toSorted((a, b) => b[1] - a[1])[0];
  return {
    running,
    totalMilli: done,
    months: [...standing].map(([month, isAhead]) => ({ month, isAhead })),
    ...(top && top[1] > 0 && { best: { name: monthName(`${top[0]}-01`), gainMilli: top[1] } }),
    ...(gap && gap.days > 1 && { gap }),
    ...(hasDue && { aheadMilli: done - due }),
  };
}
