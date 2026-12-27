import { addDays, daysBetween } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { MetricDay } from '@/shared/board';

const SCALE_TOP = 4;

/**
One level per day of the month, index 0 the 1st: none for a day with
nothing, then quarters of the span's busiest day.
*/
export function levelsOf(days: readonly MetricDay[], month: Day): number[] {
  const first = `${month.slice(0, 8)}01`;
  const length = daysBetween(first, addDays(`${addDays(first, 31).slice(0, 8)}01`, -1)) + 1;
  const top = Math.max(0, ...days.map((day) => day.value));
  const levels = Array.from({ length }, () => 0);
  for (const day of days) {
    const index = daysBetween(first, day.on);
    if (index < 0 || index >= length || day.value <= 0 || top <= 0) continue;
    levels[index] = Math.max(1, Math.ceil((day.value / top) * SCALE_TOP));
  }
  return levels;
}
