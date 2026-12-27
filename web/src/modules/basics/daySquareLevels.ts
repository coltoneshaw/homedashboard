import { addDays, daysBetween } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { MetricDay } from '@/shared/board';

const SCALE_TOP = 4;

/**
The month of a day: its 1st and how many days it has.
*/
export function monthOf(day: Day): { first: Day; length: number } {
  const first = `${day.slice(0, 8)}01`;
  return { first, length: daysBetween(first, `${addDays(first, 31).slice(0, 8)}01`) };
}

/**
One level for each of `length` days from `first`, by date: none for a day
with nothing, then quarters of the span's busiest day.
*/
export function levelsOf(days: readonly MetricDay[], first: Day, length: number): number[] {
  const top = Math.max(0, ...days.map((day) => day.value));
  const levels = Array.from({ length }, () => 0);
  for (const day of days) {
    const index = daysBetween(first, day.on);
    if (index < 0 || index >= length || day.value <= 0 || top <= 0) continue;
    levels[index] = Math.max(1, Math.ceil((day.value / top) * SCALE_TOP));
  }
  return levels;
}
