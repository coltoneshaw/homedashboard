import type { FormField } from '@/shared/ds';
import type { GoalNew, GoalType } from '@/lib/wire';

/**
What a new goal asks beyond its title and who it is for: how long it runs, how
it is paced, and the number it adds up to. Both goal forms hold these.
*/
export interface NewGoalDraft {
  /**
  True while a goal is being made; these fields are only asked then.
  */
  isNew: boolean;
  kind: string;
  frame: string;
  period: string;
  pace: string;
  /**
  What it adds up to, as typed.
  */
  target: string;
  /**
  Where a reading starts, as typed; optional.
  */
  start: string;
  unit: string;
  /**
  One step on each line, for a list.
  */
  steps: string;
  due: string;
}

/**
The empty answers: a new goal starts here.
*/
export const blankNewGoal: NewGoalDraft = {
  isNew: true,
  kind: '',
  frame: '',
  period: '',
  pace: '',
  target: '',
  start: '',
  unit: '',
  steps: '',
  due: '',
};

const frameLabels: Record<string, string> = {
  by_date: 'By a day',
  year: 'This year',
  repeating: 'Repeats',
  open: 'No end',
};

const periodLabels: Record<string, string> = {
  day: 'Each day',
  week: 'Each week',
  month: 'Each month',
  year: 'Each year',
};

const paceLabels: Record<string, string> = {
  each: 'Each time',
  day: 'Each day',
  week: 'Each week',
  month: 'Each month',
  quarter: 'Each quarter',
  year: 'Each year',
  whole: 'All at once',
};

const calendarOrder = ['day', 'week', 'month', 'quarter', 'year'];

/**
A goal type that is a number to reach: it needs a target.
*/
export function isNumberGoal(type: GoalType | undefined): boolean {
  return type?.shape === 'total' || type?.shape === 'level';
}

/**
A target or a reading typed in the form's words, 10 miles, as the server
keeps it, 10000. The one place the two meet.
*/
export function milliOf(typed: string): number {
  return Math.round(Number(typed) * 1000);
}

/**
The paces a goal may keep, by the server's rule: an open goal by each or all
at once; a repeating one by each or nothing longer than its period; any other
by any.
*/
export function pacesFor(type: GoalType | undefined, frame: string, period: string): string[] {
  const offered = type?.rhythms ?? [];
  return offered.filter((rhythm) => {
    if (frame === 'open') return rhythm === 'each' || rhythm === 'whole';
    if (frame === 'repeating') {
      if (rhythm === 'each') return true;
      const at = calendarOrder.indexOf(rhythm);
      return at !== -1 && at <= calendarOrder.indexOf(period);
    }
    return true;
  });
}

function defaultPace(allowed: readonly string[], frame: string, period: string): string {
  const byFrame: Record<string, string> = { repeating: period, open: 'whole' };
  const wanted = byFrame[frame] ?? 'month';
  return allowed.find((each) => each === wanted) ?? allowed[0] ?? '';
}

function periodFor(type: GoalType, wanted: string): string {
  return type.periods.includes(wanted)
    ? wanted
    : (type.periods.find((each) => each === 'week') ?? type.periods[0] ?? '');
}

/**
Brings a draft's choices back inside what its kind allows after any change:
a frame the kind offers, a period only when repeating, a pace that fits.
*/
export function settle<Draft extends NewGoalDraft>(
  draft: Draft,
  types: readonly GoalType[],
): Draft {
  const type = types.find((each) => each.key === draft.kind);
  if (!type) return draft;
  const frame = type.frames.includes(draft.frame)
    ? draft.frame
    : (type.frames.find((each) => each === 'year') ?? type.frames[0] ?? '');
  const period = frame === 'repeating' ? periodFor(type, draft.period) : '';
  const allowed = pacesFor(type, frame, period);
  const pace = allowed.includes(draft.pace) ? draft.pace : defaultPace(allowed, frame, period);
  const isSame = frame === draft.frame && period === draft.period && pace === draft.pace;
  return isSame ? draft : { ...draft, frame, period, pace };
}

/**
The fields a new goal asks for its kind: a time frame, what it repeats over,
the pace, the number, the unit and the steps. Each shows only for the kinds
that take it, so a kind never asks what the server would refuse.
*/
export function newGoalFields<Draft extends NewGoalDraft>(
  types: readonly GoalType[],
): FormField<Draft>[] {
  // The fields name only keys every draft has; a larger draft is read the same way.
  return fieldsOf(types) as FormField<Draft>[];
}

function fieldsOf(types: readonly GoalType[]): FormField<NewGoalDraft>[] {
  const typeOf = (draft: NewGoalDraft) => types.find((each) => each.key === draft.kind);
  const isPaced = (draft: NewGoalDraft) => draft.isNew && isNumberGoal(typeOf(draft));
  return [
    {
      kind: 'select',
      key: 'frame',
      label: 'Time frame',
      options: (draft) => choicesOf(frameLabels, typeOf(draft)?.frames),
      isShown: (draft) => draft.isNew && (typeOf(draft)?.frames.length ?? 0) > 1,
    },
    {
      kind: 'select',
      key: 'period',
      label: 'Repeats',
      options: (draft) => choicesOf(periodLabels, typeOf(draft)?.periods),
      isShown: (draft) => draft.isNew && draft.frame === 'repeating',
    },
    {
      kind: 'date',
      key: 'due',
      label: 'By when',
      isRequired: true,
      isShown: (draft) => draft.isNew && draft.frame === 'by_date',
    },
    {
      kind: 'select',
      key: 'pace',
      label: 'Keep pace',
      options: (draft) => {
        const type = typeOf(draft);
        return choicesOf(paceLabels, pacesFor(type, draft.frame, draft.period));
      },
      isShown: isPaced,
    },
    {
      kind: 'text',
      key: 'target',
      label: 'Target',
      description: 'A number, like 12',
      isRequired: true,
      pattern: /^\d+(\.\d+)?$/,
      patternError: 'Write a number, like 12',
      isShown: isPaced,
    },
    {
      kind: 'text',
      key: 'start',
      label: 'Starts at',
      description: 'Where you are now. Leave empty to start from nothing.',
      pattern: /^(\d+(\.\d+)?)?$/,
      patternError: 'Write a number, like 12',
      isShown: (draft) => draft.isNew && typeOf(draft)?.shape === 'level',
    },
    {
      kind: 'text',
      key: 'unit',
      label: 'Unit',
      description: 'Like miles or books',
      isShown: (draft) => isPaced(draft) && typeOf(draft)?.unit.label === '',
    },
    {
      kind: 'textarea',
      key: 'steps',
      label: 'Steps',
      description: 'One on each line',
      isRequired: true,
      isShown: (draft) => draft.isNew && typeOf(draft)?.shape === 'steps',
    },
  ];
}

function choicesOf(labels: Record<string, string>, allowed: readonly string[] | undefined) {
  return Object.entries(labels)
    .filter(([value]) => allowed?.includes(value) ?? false)
    .map(([value, label]) => ({ value, label }));
}

/**
The part of a new goal's body these fields decide: frame, pace, period,
numbers, unit, end day and steps. Milli-units are made here and nowhere else.
*/
export function newGoalBody(
  draft: NewGoalDraft,
  types: readonly GoalType[],
): Pick<
  GoalNew,
  'frame' | 'rhythm' | 'period' | 'targetMilli' | 'startMilli' | 'unitLabel' | 'dueOn' | 'steps'
> {
  const type = types.find((each) => each.key === draft.kind);
  const settled = settle(draft, types);
  const isNumber = isNumberGoal(type);
  const unit = settled.unit.trim();
  const start = settled.start.trim();
  const due = settled.due.trim();
  return {
    frame: (settled.frame || 'open') as GoalNew['frame'],
    ...(isNumber &&
      settled.pace !== '' && { rhythm: settled.pace as NonNullable<GoalNew['rhythm']> }),
    ...(settled.frame === 'repeating' && {
      period: settled.period as NonNullable<GoalNew['period']>,
    }),
    ...(isNumber && { targetMilli: milliOf(settled.target) }),
    ...(type?.shape === 'level' && start !== '' && { startMilli: milliOf(start) }),
    ...(isNumber && unit !== '' && type?.unit.label === '' && { unitLabel: unit }),
    ...(settled.frame === 'by_date' && due !== '' && { dueOn: due }),
    ...(type?.shape === 'steps' && {
      steps: settled.steps
        .split('\n')
        .map((line) => line.trim())
        .filter((line) => line !== '')
        .map((title) => ({ title, isGate: false })),
    }),
  };
}
