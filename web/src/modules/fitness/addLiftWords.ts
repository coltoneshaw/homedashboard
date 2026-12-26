import type { FitnessExercise, FitnessSessionLiftInput } from '@/lib/wire';

/**
What the Add exercise form holds: counts and a weight in tenths of a pound, as words.
*/
export interface LiftAddDraft {
  name: string;
  isTimed: boolean;
  sets: string;
  reps: string;
  seconds: string;
  weight: string;
}

/**
A new exercise before the person picks one.
*/
export const BLANK_ADD: LiftAddDraft = {
  name: '',
  isTimed: false,
  sets: '3',
  reps: '5',
  seconds: '',
  weight: '',
};

/**
The draft after a change. Picking a known exercise fills its sets, count and next weight.
*/
export function addDraftAfter(
  before: LiftAddDraft,
  next: LiftAddDraft,
  known: readonly FitnessExercise[],
): LiftAddDraft {
  if (next.name === before.name) {
    return next;
  }
  const wanted = next.name.trim().toLowerCase();
  const found = known.find((each) => each.name.toLowerCase() === wanted);
  if (found === undefined) {
    return next;
  }
  const isTimed = found.seconds !== undefined;
  return {
    name: next.name,
    isTimed,
    sets: String(found.sets),
    reps: isTimed ? '' : String(found.reps ?? 0),
    seconds: isTimed ? String(found.seconds) : '',
    weight: String(found.tenths),
  };
}

/**
The exercise the form sends.
*/
export function addInputOf(draft: LiftAddDraft): FitnessSessionLiftInput {
  const tenths = Number(draft.weight) || 0;
  const sets = Number(draft.sets) || 0;
  return draft.isTimed
    ? { name: draft.name.trim(), sets, seconds: Number(draft.seconds) || 0, tenths }
    : { name: draft.name.trim(), sets, reps: Number(draft.reps) || 0, tenths };
}
