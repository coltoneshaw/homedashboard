import type { FormField } from '@/shared/ds';
import type { GoalChange, GoalContainer, GoalDetail, GoalNew, GoalType } from '@/lib/wire';

/**
What the goal form holds while it is being filled in. Numbers are typed as
words and read when it is sent.
*/
export interface GoalDraft {
  title: string;
  /**
  A goal type's key. Chosen when the goal is made; a goal's kind never changes.
  */
  kind: string;
  /**
  The pillar's container id, as the select holds it.
  */
  container: string;
  /**
  What it adds up to, for a count or a level.
  */
  target: string;
  due: string;
  why: string;
  owners: readonly number[];
  supporters: readonly number[];
  /**
  `shared` is one number for the goal, `each` one per owner.
  */
  tracking: GoalNew['tracking'];
}

/**
A person the form may offer.
*/
export interface Offered {
  id: number;
  name: string;
  color: string;
}

type Frame = GoalNew['frame'];

/**
The pillar a goal sits in, by the way down to it: "Keep moving", "Home / Read more".
*/
function containerWay(container: GoalContainer): string {
  const names = container.path.slice(1).map((part) => part.name);
  return names.length === 0 ? container.name : names.join(' / ');
}

/**
A goal type that is a number to reach: it needs a target.
*/
function isNumberGoal(type: GoalType | undefined): boolean {
  return type?.shape === 'total' || type?.shape === 'level';
}

/**
The goal types this form can make: a list needs steps, which it has no field for.
*/
function makeableTypes(types: readonly GoalType[]): GoalType[] {
  return types.filter((type) => type.shape !== 'steps');
}

/**
A draft for a new goal, owned by whoever is given.
*/
export function blankDraft(
  types: readonly GoalType[],
  containers: readonly GoalContainer[],
  owners: readonly number[],
): GoalDraft {
  return {
    title: '',
    kind: makeableTypes(types)[0]?.key ?? '',
    container: String(
      (containers.find((each) => each.parentId !== undefined) ?? containers[0])?.id ?? '',
    ),
    target: '',
    due: '',
    why: '',
    owners,
    supporters: [],
    tracking: 'shared',
  };
}

/**
A draft for a goal that is there: what the form may change, as it stands.
*/
export function draftOf(goal: GoalDetail): GoalDraft {
  return {
    title: goal.title,
    kind: goal.typeKey,
    container: String(goal.containerId),
    target: '',
    due: goal.dueOn ?? '',
    why: goal.why,
    owners: goal.ownerIds,
    supporters: goal.supportIds,
    tracking: goal.tracking,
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
}

/**
The fields of the goal form. Making a goal asks its kind, target and who it is
for; changing one asks only what the server lets change.
*/
export function goalFields({ goal, types, containers, people }: FieldsFor): FormField<GoalDraft>[] {
  const isNew = goal === undefined;
  const typeOf = (draft: GoalDraft) => types.find((each) => each.key === draft.kind);
  const isForPeople = () => isNew || goal.audience === 'people';
  return [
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
      options: makeableTypes(types).map((type) => ({ value: type.key, label: type.label })),
      isShown: () => isNew,
    },
    {
      kind: 'text',
      key: 'target',
      label: 'Target',
      description: 'A number, like 12',
      isRequired: true,
      pattern: /^\d+(\.\d+)?$/,
      patternError: 'Write a number, like 12',
      isShown: (draft) => isNew && isNumberGoal(typeOf(draft)),
    },
    {
      kind: 'select',
      key: 'container',
      label: 'Pillar',
      options: containers.map((each) => ({ value: String(each.id), label: containerWay(each) })),
    },
    {
      kind: 'date',
      key: 'due',
      label: 'By when',
      // A change cannot clear a date, so a goal that has one keeps one.
      isRequired: goal?.dueOn !== undefined,
    },
    {
      kind: 'people',
      key: 'owners',
      label: 'Whose',
      description: isNew ? 'Leave empty for the whole family.' : 'Who it is for.',
      people,
      isShown: isForPeople,
    },
    {
      kind: 'people',
      key: 'supporters',
      label: 'Helping',
      description: 'Who cheers it on.',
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
The frame a new goal takes: a date when it has one and the type allows it,
else the year, else the first the type offers.
*/
function frameFor(type: GoalType | undefined, hasDue: boolean): Frame {
  const frames = type?.frames ?? [];
  const order: Frame[] = [hasDue ? 'by_date' : 'year', 'year', 'repeating', 'open', 'by_date'];
  return order.find((each) => frames.includes(each)) ?? 'open';
}

/**
What making a goal says.
*/
export function newGoalOf(draft: GoalDraft, types: readonly GoalType[], today: string): GoalNew {
  const type = types.find((each) => each.key === draft.kind);
  const due = draft.due.trim();
  const why = draft.why.trim();
  const isForPeople = draft.owners.length > 0;
  return {
    containerId: Number(draft.container),
    title: draft.title.trim(),
    typeKey: draft.kind,
    frame: frameFor(type, due !== ''),
    startOn: today,
    audience: isForPeople ? 'people' : 'household',
    tracking: isForPeople && draft.owners.length > 1 ? draft.tracking : 'shared',
    ownerIds: [...draft.owners],
    supportIds: [...draft.supporters],
    ...(isNumberGoal(type) && { targetMilli: Math.round(Number(draft.target) * 1000) }),
    ...(due !== '' && { dueOn: due }),
    ...(why !== '' && { why }),
  };
}

/**
The reason a change of owners and supporters cannot be sent, or nothing when it can:
a goal for people keeps an owner, and nobody is both owner and supporter.
*/
export function whoProblem(
  owners: readonly number[],
  supporters: readonly number[],
  isForPeople: boolean,
): string | undefined {
  if (!isForPeople) return undefined;
  if (owners.length === 0) return 'A goal for people needs an owner.';
  if (owners.some((id) => supporters.includes(id))) {
    return 'Someone cannot own a goal and help with it.';
  }
  return undefined;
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
  return {
    ...(title !== goal.title && { title }),
    ...(Number(draft.container) !== goal.containerId && { containerId: Number(draft.container) }),
    ...(due !== '' && due !== goal.dueOn && { dueOn: due }),
    ...(why !== goal.why && { why }),
    ...(isForPeople && !isSameList(draft.owners, goal.ownerIds) && { ownerIds: [...draft.owners] }),
    ...(isForPeople &&
      !isSameList(draft.supporters, goal.supportIds) && { supportIds: [...draft.supporters] }),
  };
}
