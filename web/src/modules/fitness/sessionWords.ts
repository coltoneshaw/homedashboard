import type { FitnessSessionLift, FitnessSessionSet, FitnessSessionSetInput } from '@/lib/wire';
import { clockOfSeconds, tenthsText } from './fitnessWords';

/**
Which sets a lift's card shows: the work sets or the warmup.
*/
export type Round = 'workout' | 'warmup';

/**
The sets of a lift in one round, in their order.
*/
export function setsOf(lift: FitnessSessionLift, round: Round): FitnessSessionSet[] {
  return lift.sets.filter((set) => set.isWarmup === (round === 'warmup'));
}

/**
The set to do next: the first not done, or none when all are.
*/
export function nextSet(sets: readonly FitnessSessionSet[]): FitnessSessionSet | undefined {
  return sets.find((set) => !set.done);
}

/**
The set a tap leaves: one not done is done as planned; one done gives a rep
back each tap; at one rep the next tap makes it not done again, with the
round's planned reps back. A timed set is done or not.
*/
export function tapped(
  set: FitnessSessionSet,
  sets: readonly FitnessSessionSet[],
): FitnessSessionSetInput {
  const kept = { tenths: set.tenths, isWarmup: set.isWarmup };
  if (set.seconds) return { ...kept, seconds: set.seconds, done: !set.done };
  const reps = set.reps ?? 1;
  if (!set.done) return { ...kept, reps, done: true };
  if (reps > 1) return { ...kept, reps: reps - 1, done: true };
  return { ...kept, reps: plannedReps(sets), done: false };
}

function plannedReps(sets: readonly FitnessSessionSet[]): number {
  return Math.max(1, ...sets.map((set) => set.reps ?? 0));
}

/**
A round as people say it: "5 × 5", or "3 × 0:45" for timed sets.
*/
export function roundText(sets: readonly FitnessSessionSet[]): string {
  const timed = sets.find((set) => set.seconds);
  const each = timed?.seconds ? clockOfSeconds(timed.seconds) : String(plannedReps(sets));
  return `${String(sets.length)} × ${each}`;
}

/**
The weight of the set to do next, or of the last set once all are done:
"Next 240 lb", "Done at 240 lb". Bodyweight sets say nothing.
*/
export function nextText(sets: readonly FitnessSessionSet[], unit: string): string | undefined {
  const next = nextSet(sets);
  const set = next ?? sets.at(-1);
  if (!set || set.tenths === 0) return undefined;
  return `${next ? 'Next' : 'Done at'} ${tenthsText(set.tenths)} ${unit}`;
}

/**
What a set's button says it is, for a screen reader: "Set 2, 5 reps at 240, done".
*/
export function setLabel(set: FitnessSessionSet, place: number, unit: string): string {
  const what = set.seconds ? clockOfSeconds(set.seconds) : `${String(set.reps ?? 0)} reps`;
  const weight = set.tenths > 0 ? ` at ${tenthsText(set.tenths)} ${unit}` : '';
  return `Set ${String(place)}, ${what}${weight}${set.done ? ', done' : ''}`;
}
