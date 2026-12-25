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
  Whether a goal that is there has a target to change. A new goal always may.
  */
  hasTarget: boolean;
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
  hasTarget: true,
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

/**
A goal type that is a number to reach: it needs a target.
*/
function isNumberGoal(type: GoalType | undefined): boolean {
  return type?.shape === 'total' || type?.shape === 'level';
}

/**
A target or a reading typed in the form's words, 10 miles, as the server
keeps it, 10000. The one place the two meet, and one direction only: the form
never shows milli-units and the edit form has no target. A number with more
places than a thousandth is rounded to the nearest thousandth, silently.
*/
export function milliOf(typed: string): number {
  return Math.round(Number(typed) * 1000);
}

/**
The paces a goal is held to, by the server's rule. A repeating goal is paced
by how often it repeats, so the parent is asked once. An open goal is paced
all at once. Any other is checked each week or each month.
*/
function pacesFor(type: GoalType | undefined, frame: string, period: string): string[] {
  if (frame === 'repeating') return [period];
  const offered = type?.rhythms ?? [];
  if (frame === 'open') return offered.filter((rhythm) => rhythm === 'whole' || rhythm === 'each');
  const checks = offered.filter((rhythm) => rhythm === 'week' || rhythm === 'month');
  return checks.length > 0 ? checks : offered;
}

function defaultPace(allowed: readonly string[], frame: string): string {
  if (frame === 'repeating') return allowed[0] ?? '';
  const wanted = frame === 'open' ? 'whole' : 'month';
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
  const pace = allowed.includes(draft.pace) ? draft.pace : defaultPace(allowed, frame);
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

interface TextField {
  kind: 'text';
  key: 'target' | 'start';
  isRequired?: boolean;
  description?: string;
  pattern: RegExp;
  patternError: string;
  isShown: (draft: NewGoalDraft) => boolean;
}

/**
A number's field named with the unit its type counts in ("Target (miles)", "Target ($)"): one
field for each unit the types send, each shown only for its own, and the bare name where the type
leaves the unit to the parent. Only one of them is ever shown, and they all write the same key.
*/
function inItsUnit(
  types: readonly GoalType[],
  label: string,
  field: (isShown: (draft: NewGoalDraft) => boolean) => TextField,
): FormField<NewGoalDraft>[] {
  const unitOf = (draft: NewGoalDraft) =>
    types.find((each) => each.key === draft.kind)?.unit.label ?? '';
  const units = [...new Set(types.map((type) => type.unit.label).filter((unit) => unit !== ''))];
  return [
    ...units.map((unit) => ({
      ...field((draft) => unitOf(draft) === unit),
      label: `${label} (${unit})`,
    })),
    { ...field((draft) => unitOf(draft) === ''), label },
  ];
}

function fieldsOf(types: readonly GoalType[]): FormField<NewGoalDraft>[] {
  const typeOf = (draft: NewGoalDraft) => types.find((each) => each.key === draft.kind);
  const isPaced = (draft: NewGoalDraft) => draft.isNew && isNumberGoal(typeOf(draft));
  const hasTarget = (draft: NewGoalDraft) => isNumberGoal(typeOf(draft)) && draft.hasTarget;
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
      label: 'How often',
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
      label: 'Check pace',
      options: (draft) => {
        const type = typeOf(draft);
        return choicesOf(paceLabels, pacesFor(type, draft.frame, draft.period));
      },
      isShown: (draft) => isPaced(draft) && (draft.frame === 'by_date' || draft.frame === 'year'),
    },
    ...inItsUnit(types, 'Target', (isShown) => ({
      kind: 'text',
      key: 'target',
      isRequired: true,
      pattern: /^\d+(\.\d+)?$/,
      patternError: 'Write a number, like 12',
      isShown: (draft) => hasTarget(draft) && isShown(draft),
    })),
    ...inItsUnit(types, 'Starts at', (isShown) => ({
      kind: 'text',
      key: 'start',
      description: 'Where you are now. Leave empty to start from nothing.',
      pattern: /^(\d+(\.\d+)?)?$/,
      patternError: 'Write a number, like 12',
      isShown: (draft) => draft.isNew && typeOf(draft)?.shape === 'level' && isShown(draft),
    })),
    {
      kind: 'text',
      key: 'unit',
      label: 'Unit',
      isShown: (draft) => isPaced(draft) && typeOf(draft)?.unit.label === '',
    },
    {
      kind: 'textarea',
      key: 'steps',
      label: 'Steps',
      isRequired: true,
      isShown: (draft) => draft.isNew && typeOf(draft)?.shape === 'steps',
    },
  ];
}

/**
The paces a goal already made may be changed to: the kind's own rhythms, narrowed
as the server narrows them. A repeating goal takes each time or any rhythm no longer
than its period; an open one, each time or all at once. The server still decides.
*/
export function rhythmsOf(type: GoalType | undefined, frame: string, period: string): string[] {
  const own = type?.rhythms ?? [];
  if (frame === 'open') return own.filter((rhythm) => rhythm === 'each' || rhythm === 'whole');
  if (frame !== 'repeating') return own;
  const order = ['day', 'week', 'month', 'quarter', 'year'];
  return own.filter(
    (rhythm) =>
      rhythm === 'each' ||
      (order.includes(rhythm) && order.indexOf(rhythm) <= order.indexOf(period)),
  );
}

/**
A pace as the choices of a select: each in the words the add form uses.
*/
export function paceChoices(allowed: readonly string[]) {
  return choicesOf(paceLabels, allowed);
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
