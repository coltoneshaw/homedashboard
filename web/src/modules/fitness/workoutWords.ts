import type { FitnessLift, FitnessSet, FitnessWorkoutDetail, FitnessWorkoutEdit } from '@/lib/wire';
import type { WeightUnit } from './fitnessSettings';
import { tenthsText } from './fitnessWords';

/**
What the edit form holds: a session's name and note.
*/
export interface EditDraft {
  title: string;
  note: string;
}

/**
A set as words: "5 reps at 245 lb", "60 s, body weight", "0 reps".
*/
export function setWords(set: FitnessSet, unit: WeightUnit): string {
  const done =
    set.seconds === undefined ? `${String(set.reps ?? 0)} reps` : `${String(set.seconds)} s`;
  return set.tenths === 0 ? `${done}, body weight` : `${done} at ${tenthsText(set.tenths)} ${unit}`;
}

/**
A lift in one line when every set was the same: "5 x 5 at 245 lb".
*/
export function liftSummary(lift: FitnessLift, unit: WeightUnit): string | undefined {
  const [first, ...rest] = lift.sets;
  if (!first) return undefined;
  const isSame = rest.every(
    (set) =>
      set.reps === first.reps && set.seconds === first.seconds && set.tenths === first.tenths,
  );
  if (!isSame) return undefined;
  const each = first.seconds === undefined ? String(first.reps ?? 0) : `${String(first.seconds)} s`;
  const weight = first.tenths === 0 ? ', body weight' : ` at ${tenthsText(first.tenths)} ${unit}`;
  return `${String(lift.sets.length)} x ${each}${weight}`;
}

/**
The whole session as the edit sends it: the name and note typed here, and
everything else as the sheet was sent it, so nothing is taken away.
*/
export function editOf(detail: FitnessWorkoutDetail, draft: EditDraft): FitnessWorkoutEdit {
  const { workout } = detail;
  return {
    day: workout.day,
    // Strava keeps the name of a workout it read: it goes back as it came.
    title: workout.isFromStrava ? workout.title : draft.title.trim(),
    note: draft.note.trim(),
    ...(workout.minutes !== undefined && { minutes: workout.minutes }),
    // The edit replaces the whole session: left out, it would be off.
    countsTowardPlan: workout.countsTowardPlan,
    ...(workout.hundredthMiles !== undefined && { hundredthMiles: workout.hundredthMiles }),
    ...(workout.seconds !== undefined && { seconds: workout.seconds }),
    ...(detail.splits.length > 0 && { splits: detail.splits }),
    ...(detail.lifts.length > 0 && { lifts: detail.lifts }),
    // Left out, the edit would take the regular workout away.
    ...(workout.regularId !== undefined && { regularId: workout.regularId }),
  };
}
