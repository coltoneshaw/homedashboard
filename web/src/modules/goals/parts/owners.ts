import type { Goal, GoalTrack } from '@/lib/wire';

/**
Who a goal is for: its owners, or nobody when it is the whole household's.
*/
export function ownersOf<P extends { id: number }>(
  goal: Pick<Goal, 'audience' | 'ownerIds'>,
  people: readonly P[],
): P[] {
  return goal.audience === 'household'
    ? []
    : people.filter((person) => goal.ownerIds.includes(person.id));
}

/**
Who helps with a goal without owning it.
*/
export function helpersOf<P extends { id: number }>(
  goal: Pick<Goal, 'supportIds'>,
  people: readonly P[],
): P[] {
  return people.filter((person) => goal.supportIds.includes(person.id));
}

/**
Whose a number is: the person it is for, else the goal's owners; nobody for a goal of the whole household.
*/
export function ownersOfTrack<P extends { id: number }>(
  goal: Pick<Goal, 'audience' | 'ownerIds'>,
  track: Pick<GoalTrack, 'personId'>,
  people: readonly P[],
): P[] {
  const own = people.filter((person) => person.id === track.personId);
  return own.length > 0 ? own : ownersOf(goal, people);
}
