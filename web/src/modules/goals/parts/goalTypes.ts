import type { GoalProgress } from './goalProgress';

/**
The types of goal the family can set. One table: the form, the opened goal
and the settings all read it, so a new type is one new row here plus how it
is counted.
*/
export const goalTypes = [
  {
    id: 'money',
    label: 'Money',
    hint: 'Save up or pay down. Shown as how far, never an amount.',
    about: 'A money goal: how far, never how much',
  },
  {
    id: 'limit',
    label: 'Stay under',
    hint: 'A limit not to go over. Shown as a bar, never an amount.',
    about: 'Stay under a limit',
  },
  {
    id: 'number',
    label: 'Reach a number',
    hint: 'Read 20 books. Counted up one at a time.',
    about: 'Reach a number',
    amount: 'How many',
    unit: { label: 'Of what', hint: 'books' },
  },
  {
    id: 'rhythm',
    label: 'Keep a rhythm',
    hint: 'Every week or every month, ticked when it happens.',
    about: 'Keep a rhythm',
    hasPer: true,
  },
  {
    id: 'time',
    label: 'Make time',
    hint: 'Time together, once a month. Ticked when it happens.',
    about: 'Make time together',
  },
  {
    id: 'plan',
    label: 'Follow a plan',
    hint: 'Steps that build to a finish, one a week.',
    about: 'Follow a plan',
    amount: 'How many steps',
    unit: { label: 'Measured in', hint: 'miles' },
  },
  {
    id: 'countdown',
    label: 'Look forward',
    hint: 'Count the days to something.',
    about: 'Look forward to something',
    amount: 'How many days away',
    unit: { label: 'Until what', hint: 'the beach trip' },
  },
  {
    id: 'group',
    label: 'A group',
    hint: 'An overarching goal that other goals sit under.',
    about: 'An overarching goal',
  },
] as const satisfies readonly {
  id: string;
  label: string;
  hint: string;
  about: string;
  amount?: string;
  unit?: { label: string; hint: string };
  hasPer?: boolean;
}[];

/**
The name of a type of goal.
*/
export type GoalTypeId = (typeof goalTypes)[number]['id'];

/**
The type a goal is, from how it is counted.
*/
export function goalTypeOf(progress: GoalProgress): GoalTypeId {
  return progress.kind === 'number' && progress.isPercentOnly ? 'money' : progress.kind;
}

/**
Something else on the dashboard a goal can follow, so nobody keeps the goal
up by hand: a savings pot or a budget category in Money. The goal takes its
number, its pace and its history from there.
*/
export interface GoalLinkOption {
  id: string;
  /**
  What it is called where it lives: "Summer camp savings".
  */
  name: string;
  /**
  The screen it lives on: "Money".
  */
  place: string;
  /**
  The type of goal that can follow it.
  */
  type: GoalTypeId;
}
