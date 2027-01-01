import { pickedOf, settlePicks } from '@/shared/board';
import type { Picks } from '@/shared/board';
import type { FormField } from '@/shared/ds';
import type { GoalChange, GoalContainer, GoalDetail, GoalNew, GoalType } from '@/lib/wire';
import { pillarOptions } from './pillars';
import {
  blankNewGoal,
  milliOf,
  newGoalBody,
  newGoalFields,
  paceChoices,
  rhythmsOf,
  settle,
} from './newGoal';
import { fieldsOf, typesInOrder } from './offered';
import type { NewGoalDraft } from './newGoal';
import type { GoalTemplate } from './templates';

/**
What the goal form holds while it is being filled in. Numbers are typed as
words and read when it is sent.
*/
export interface GoalDraft extends NewGoalDraft, Picks {
  title: string;
  /**
  The pillar's container id, as the select holds it.
  */
  container: string;
  why: string;
  owners: readonly number[];
  supporters: readonly number[];
  /**
  `shared` is one number for the goal, `each` one per owner.
  */
  tracking: GoalNew['tracking'];
  /**
  The ready-made goal the form was started from; empty for a blank one.
  */
  template: string;
  /**
  How often the goal is checked, as it is now and as the form has it; empty
  for a goal that is not paced.
  */
  howOften: string;
  /**
  What to do with the streak when how often changes: keep it, or start again today.
  */
  streak: 'keep' | 'again';
  /**
  The words on the goal's Log button; empty says Log.
  */
  logLabel: string;
  /**
  The goal's button is first under the dock's +.
  */
  isUnderPlus: boolean;
}

/**
A person the form may offer.
*/
export interface Offered {
  id: number;
  name: string;
  color: string;
}

/**
A draft for a new goal, owned by whoever is given.
*/
export function blankDraft(
  types: readonly GoalType[],
  containers: readonly GoalContainer[],
  owners: readonly number[],
): GoalDraft {
  const first = typesInOrder(types)[0];
  const firstContainer = containers.find((each) => each.parentId !== undefined) ?? containers[0];
  return settlePicks(
    settle(
      {
        ...blankNewGoal,
        title: '',
        kind: first?.key ?? '',
        container: String(firstContainer?.id ?? ''),
        why: '',
        owners,
        supporters: [],
        tracking: 'shared',
        template: '',
        howOften: '',
        streak: 'keep',
        logLabel: '',
        isUnderPlus: false,
      },
      types,
    ),
    fieldsOf(first),
  );
}

/**
The target a goal has now as the form types it, or nothing when it has none.
*/
function targetOf(goal: GoalDetail): string {
  const milli = goal.tracks[0]?.amounts?.targetMilli;
  return milli === undefined ? '' : String(milli / 1000);
}

/**
When a changed target starts to count, as it reads after "from": the goal's
next window, or today for a goal with no window.
*/
function startsWith(goal: GoalDetail): string {
  const window = goal.frame === 'repeating' ? goal.period : goal.rhythm;
  if (window === 'day') return 'tomorrow';
  const isWindowed =
    window === 'week' || window === 'month' || window === 'quarter' || window === 'year';
  return isWindowed ? `next ${window}` : 'today';
}

/**
A goal whose button counts in one tap, so it may be listed under +: a total logged by hand,
not one a module feeds. The server refuses the tick on any other.
*/
function isOneTap(goal: GoalDetail | undefined): boolean {
  return (
    goal !== undefined &&
    goal.shape === 'total' &&
    goal.can.canLogByHand &&
    goal.source === undefined
  );
}

/**
A draft for a goal that is there: what the form may change, as it stands.
*/
export function draftOf(goal: GoalDetail): GoalDraft {
  return {
    ...blankNewGoal,
    isNew: false,
    title: goal.title,
    kind: goal.typeKey,
    // A reader who may not see the goal's pillar is sent none: the form keeps it as it is.
    container: goal.containerId === undefined ? '' : String(goal.containerId),
    due: goal.dueOn ?? '',
    why: goal.why,
    owners: goal.ownerIds,
    supporters: goal.supportIds,
    tracking: goal.tracking,
    template: '',
    howOften: goal.rhythm ?? '',
    streak: 'keep',
    logLabel: goal.logLabel ?? '',
    isUnderPlus: goal.isUnderPlus,
    target: targetOf(goal),
    hasTarget: targetOf(goal) !== '',
  };
}

interface FieldsFor {
  /**
  The goal being changed; left out to make a new one.
  */
  goal?: GoalDetail;
  types: readonly GoalType[];
  containers: readonly GoalContainer[];
  people: readonly Offered[];
  /**
  The fields of the offered type now chosen, with what each may be picked from.
  */
  offered?: readonly FormField<GoalDraft>[];
  /**
  The ready-made goals a new goal may start from; none to ask nothing.
  */
  templates?: readonly GoalTemplate[];
}

/**
The fields of the goal form. Making a goal asks its kind, target and who it is
for; changing one asks only what the server lets change.
*/
export function goalFields({
  goal,
  types,
  containers,
  people,
  offered = [],
  templates = [],
}: FieldsFor): FormField<GoalDraft>[] {
  const isNew = goal === undefined;
  const isForPeople = () => isNew || goal.audience === 'people';
  const rhythmNow = isNew ? undefined : goal.rhythm;
  // A goal that is paced may be paced another way, when its kind offers one. A goal on set days is paced by each of them only.
  const hasHowOften =
    !isNew &&
    rhythmNow !== undefined &&
    (goal.weekdays ?? 0) === 0 &&
    rhythmsOf(
      types.find((type) => type.key === goal.typeKey),
      goal.frame,
      goal.period ?? '',
    ).length > 1;
  return [
    {
      kind: 'select',
      key: 'template',
      label: 'Start from',
      options: [
        { value: '', label: 'A blank goal' },
        ...templates.map((template) => ({ value: template.id, label: template.name })),
      ],
      isShown: () => isNew && templates.length > 0,
    },
    {
      kind: 'figure',
      key: 'template-blurb',
      label: 'About it',
      value: (draft) => templates.find((template) => template.id === draft.template)?.blurb,
    },
    {
      kind: 'text',
      key: 'title',
      label: 'Goal',
      isRequired: true,
      pattern: /^[\s\S]{1,80}$/,
      patternError: 'Use 80 characters or fewer',
    },
    {
      kind: 'select',
      key: 'kind',
      label: 'Kind',
      options: typesInOrder(types).map((type) => ({ value: type.key, label: type.label })),
      isShown: () => isNew,
    },
    ...(isNew ? offered : []),
    ...newGoalFields<GoalDraft>(types).map((field) =>
      // A goal that is there counts in its own unit, which its kind may leave to the parent.
      goal && field.key === 'target' && field.label === 'Target' && goal.unit.label !== ''
        ? { ...field, label: `Target (${goal.unit.label})` }
        : field,
    ),
    {
      kind: 'figure',
      key: 'target-from',
      label: '',
      value: (draft) =>
        goal &&
        draft.hasTarget &&
        draft.target.trim() !== '' &&
        draft.target.trim() !== targetOf(goal)
          ? `Counts from ${startsWith(goal)}`
          : undefined,
    },
    {
      kind: 'select',
      key: 'howOften',
      label: 'How often',
      options: paceChoices(
        rhythmsOf(
          types.find((type) => type.key === goal?.typeKey),
          goal?.frame ?? '',
          goal?.period ?? '',
        ),
      ),
      isShown: () => hasHowOften,
    },
    {
      kind: 'select',
      key: 'streak',
      label: 'The streak',
      options: [
        { value: 'keep', label: 'Keep the streak' },
        { value: 'again', label: 'Start again from today' },
      ],
      isShown: (draft) => hasHowOften && draft.howOften !== rhythmNow,
    },
    {
      kind: 'text',
      key: 'logLabel',
      label: 'Button',
      placeholder: 'Log',
      maxLength: 24,
      isShown: () => !isNew,
    },
    {
      kind: 'switch',
      key: 'isUnderPlus',
      label: 'Show under +',
      isShown: () => !isNew && isOneTap(goal),
    },
    {
      kind: 'select',
      key: 'container',
      label: 'Pillar',
      // The server moves the whole series: a goal that continues one, or that one continues, takes the others with it.
      ...((goal?.continuesGoalId !== undefined || goal?.continuedByGoalId !== undefined) && {
        description: 'Moves every repeat',
      }),
      options: pillarOptions(containers),
    },
    {
      kind: 'date',
      key: 'due',
      label: 'By when',
      // A change cannot clear a date, so a goal that has one keeps one.
      isRequired: goal?.dueOn !== undefined,
      isShown: () => !isNew,
    },
    {
      kind: 'people',
      key: 'owners',
      label: 'Whose',
      isRequired: () => !isNew,
      takesFrom: 'supporters',
      ...(isNew && { description: 'Leave empty for the whole family.' }),
      people,
      isShown: isForPeople,
    },
    {
      kind: 'people',
      key: 'supporters',
      label: 'Helping',
      takesFrom: 'owners',
      people,
      isShown: isForPeople,
    },
    {
      kind: 'select',
      key: 'tracking',
      label: 'Counted',
      options: [
        { value: 'shared', label: 'Together' },
        { value: 'each', label: 'Each on their own' },
      ],
      isShown: (draft) => isNew && draft.owners.length > 1,
    },
    {
      kind: 'textarea',
      key: 'why',
      label: 'Why it matters',
      pattern: /^[\s\S]{1,300}$/,
      patternError: 'Use 300 characters or fewer',
    },
  ];
}

/**
What making a goal says.
*/
export function newGoalOf(draft: GoalDraft, types: readonly GoalType[], today: string): GoalNew {
  const why = draft.why.trim();
  const isForPeople = draft.owners.length > 0;
  const picked = pickedOf(draft, fieldsOf(types.find((type) => type.key === draft.kind)));
  return {
    containerId: Number(draft.container),
    title: draft.title.trim(),
    typeKey: draft.kind,
    startOn: today,
    audience: isForPeople ? 'people' : 'household',
    tracking: isForPeople && draft.owners.length > 1 ? draft.tracking : 'shared',
    ownerIds: [...draft.owners],
    supportIds: [...draft.supporters],
    ...newGoalBody(draft, types),
    ...(picked && { picked }),
    ...(why !== '' && { why }),
  };
}

export function isSameList(left: readonly number[], right: readonly number[]): boolean {
  return left.length === right.length && left.every((id) => right.includes(id));
}

/**
What changing a goal says: only what is different, so nothing else is touched.
*/
export function changeOf(draft: GoalDraft, goal: GoalDetail): GoalChange {
  const title = draft.title.trim();
  const due = draft.due.trim();
  const why = draft.why.trim();
  const isForPeople = goal.audience === 'people';
  const target = draft.target.trim();
  return {
    ...(title !== goal.title && { title }),
    ...(target !== '' && target !== targetOf(goal) && { targetMilli: milliOf(target) }),
    ...(draft.container !== '' &&
      Number(draft.container) !== goal.containerId && { containerId: Number(draft.container) }),
    ...(due !== '' && due !== goal.dueOn && { dueOn: due }),
    ...(why !== goal.why && { why }),
    ...(draft.logLabel.trim() !== (goal.logLabel ?? '') && { logLabel: draft.logLabel.trim() }),
    ...(draft.isUnderPlus !== goal.isUnderPlus && { isUnderPlus: draft.isUnderPlus }),
    ...(draft.howOften !== '' &&
      draft.howOften !== goal.rhythm && {
        rhythm: draft.howOften as NonNullable<GoalChange['rhythm']>,
        isStreakKept: draft.streak === 'keep',
      }),
    ...(isForPeople && !isSameList(draft.owners, goal.ownerIds) && { ownerIds: [...draft.owners] }),
    ...(isForPeople &&
      !isSameList(draft.supporters, goal.supportIds) && { supportIds: [...draft.supporters] }),
  };
}
