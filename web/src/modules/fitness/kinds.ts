import { IconActivity, IconBarbell, IconRun } from '@tabler/icons-react';
import type { FitnessDay } from '@/lib/wire';

/**
The picture of a kind of session: a runner, a barbell, or a pulse line for
anything else.
*/
export function kindIcon(kind: string) {
  if (kind === 'run') return IconRun;
  return kind === 'lift' ? IconBarbell : IconActivity;
}

/**
A kind as a word: "Run", "Lift", "Other".
*/
export function kindWord(kind: string): string {
  if (kind === 'run') return 'Run';
  return kind === 'lift' ? 'Lift' : 'Other';
}

/**
How a day of the week stands: something done, something still planned, or nothing planned.
*/
export type DayState = 'done' | 'planned' | 'rest';

export function dayState(day: FitnessDay): DayState {
  if (day.workouts.length > 0) return 'done';
  return day.planned.length > 0 ? 'planned' : 'rest';
}

/**
What a day says to a screen reader: "Tuesday, today: run planned".
*/
export function dayWords(day: FitnessDay, weekday: string): string {
  const when = day.isToday ? `${weekday}, today` : weekday;
  const state = dayState(day);
  if (state === 'done') {
    const kinds = day.workouts.map((workout) => kindWord(workout.kind).toLowerCase());
    return `${when}: ${kinds.join(' and ')} done`;
  }
  const planned = day.planned.map((kind) => kindWord(kind).toLowerCase()).join(' and ');
  return state === 'planned' ? `${when}: ${planned} planned` : `${when}: rest`;
}
