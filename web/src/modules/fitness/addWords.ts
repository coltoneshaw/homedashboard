import type { FitnessLift, FitnessNext, FitnessWorkoutInput } from '@/lib/wire';
import { clockOfSeconds } from './fitnessWords';

/**
One set as the form holds it: reps and a weight in tenths of a pound, as words.
*/
export type SetDraft = Record<'reps' | 'weight', string>;

/**
One lift as the form holds it: the same sets each time, or each set on its own.
*/
export type LiftDraft = Record<'name' | 'sets' | 'reps' | 'seconds' | 'weight', string> & {
  each: SetDraft[];
};

/**
A kind of session the Add form takes.
*/
export type AddKind = 'lift' | 'run' | 'other';

/**
What the Add form holds. Distance is in hundredths of a mile, time in seconds
and minutes in minutes, all as words, empty when nothing is typed. counts is
whether an other session stands in for the day's planned one.
*/
export interface AddDraft {
  day: string;
  title: string;
  lifts: LiftDraft[];
  distance: string;
  time: string;
  minutes: string;
  counts: boolean;
  note: string;
  /**
  The regular workout it was filled from, sent back with it.
  */
  regularId?: number;
}

export const BLANK_LIFT: LiftDraft = {
  name: '',
  sets: '',
  reps: '',
  seconds: '',
  weight: '',
  each: [],
};

export function blankDraft(today: string): AddDraft {
  return {
    day: today,
    title: '',
    lifts: [{ ...BLANK_LIFT, each: [] }],
    distance: '',
    time: '',
    minutes: '',
    counts: false,
    note: '',
  };
}

/**
The form filled from the next session the server worked out: its name, its
regular workout, a run's planned distance and each lift's sets, reps or
seconds and the weight to lift. Blank when it is not planned.
*/
export function filledDraft(today: string, next: FitnessNext): AddDraft {
  const blank = blankDraft(today);
  if (!next.isPlanned) return blank;
  return {
    ...blank,
    title: next.name ?? '',
    ...(next.regularId !== undefined && { regularId: next.regularId }),
    ...(next.plannedHundredthMiles !== undefined && {
      distance: String(next.plannedHundredthMiles),
    }),
    ...(next.lifts.length > 0 && {
      lifts: next.lifts.map((lift) => ({
        ...BLANK_LIFT,
        name: lift.exercise,
        sets: String(lift.sets),
        reps: lift.reps === undefined ? '' : String(lift.reps),
        seconds: lift.seconds === undefined ? '' : String(lift.seconds),
        weight: String(lift.tenthPounds),
        each: [],
      })),
    }),
  };
}

const whole = (words: string) => (words === '' ? 0 : Number(words));

/**
A lift's sets: each set as typed, or the same set as many times as it says.
*/
function liftOf(row: LiftDraft): FitnessLift {
  const sets =
    row.each.length > 0
      ? row.each.map((set) => ({ reps: whole(set.reps), tenthPounds: whole(set.weight) }))
      : Array.from({ length: Math.max(1, whole(row.sets)) }, () =>
          row.seconds === ''
            ? { reps: whole(row.reps), tenthPounds: whole(row.weight) }
            : { seconds: whole(row.seconds), tenthPounds: whole(row.weight) },
        );
  return { name: row.name.trim(), sets };
}

/**
The session as POST /fitness/workouts takes it. A lift row with no name is
left out; a number left empty is not sent.
*/
export function inputOf(
  draft: AddDraft,
  personId: number,
  kind: AddKind,
): FitnessWorkoutInput {
  const title = draft.title.trim();
  const note = draft.note.trim();
  const input: FitnessWorkoutInput = {
    personId,
    day: draft.day,
    kind,
    ...(title !== '' && { title }),
    ...(note !== '' && { note }),
    ...(draft.regularId !== undefined && kind !== 'other' && { regularId: draft.regularId }),
  };
  if (kind === 'other') {
    return {
      ...input,
      ...(draft.minutes !== '' && { minutes: whole(draft.minutes) }),
      countsTowardPlan: draft.counts,
    };
  }
  if (kind === 'lift') {
    return {
      ...input,
      lifts: draft.lifts.filter((row) => row.name.trim() !== '').map((row) => liftOf(row)),
    };
  }
  return {
    ...input,
    ...(draft.distance !== '' && { hundredthMiles: whole(draft.distance) }),
    ...(draft.time !== '' && { seconds: whole(draft.time) }),
  };
}

/**
Minutes and seconds a mile, from what is typed: "9:03 /mi". Nothing until both
a distance and a time are typed.
*/
export function paceOf(draft: AddDraft): string | undefined {
  const hundredths = whole(draft.distance);
  const seconds = whole(draft.time);
  return hundredths <= 0 || seconds <= 0
    ? undefined
    : `${clockOfSeconds(Math.round((seconds * 100) / hundredths))} /mi`;
}
