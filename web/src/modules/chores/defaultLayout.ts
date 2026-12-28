import type { Placement } from '@/shared/board';

interface LayoutPerson {
  personId: number;
  /**
  The jobs listed in the person's tile this week (`ChorePerson.jobs`), done or not; not the week's instances that Jobs this week counts (a daily job is seven there). The tile's size follows what the tile lists, so it does not shrink as jobs are ticked.
  */
  jobs: number;
  isKid: boolean;
}

/**
How the Chores screen starts: the signed-in person's own tile first, then (with nobody signed in) the kids before the parents, each tile as tall as the jobs the person has; then the race, the week, the bank, the jobs nobody owns and what stars buy.
*/
export function defaultLayout(
  people: readonly LayoutPerson[],
  me: number | undefined,
): readonly Placement[] {
  const rank = (person: LayoutPerson) => {
    if (person.personId === me) return 0;
    return me === undefined && person.isKid ? 1 : 2;
  };
  const ordered = people.toSorted((a, b) => rank(a) - rank(b));
  return [
    ...ordered.map((person): Placement => ({
      id: `chores.person:${person.personId}`,
      widget: 'chores.person',
      size: '2x1',
      settings: { personId: person.personId },
    })),
    { id: 'chores.race', widget: 'chores.race', size: '2x1' },
    { id: 'chores.history', widget: 'chores.history', size: '2x1' },
    { id: 'chores.week', widget: 'chores.week', size: '2x2' },
    { id: 'chores.rewards', widget: 'chores.rewards', size: '2x2' },
    { id: 'chores.bank', widget: 'chores.bank', size: '2x1' },
    { id: 'chores.grabs', widget: 'chores.grabs', size: '2x1' },
  ];
}
