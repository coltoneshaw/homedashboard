import type { Placement } from '@/shared/board';

interface LayoutPerson {
  personId: number;
  isKid: boolean;
}

/**
How the Chores screen starts: the signed-in person's own tile first, then (with nobody signed in) the kids before the parents, every person a 2x1; then the race, the last four weeks, the week, what stars buy, the bank and the jobs nobody owns, packed with no hole.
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
    { id: 'chores.fourWeeks', widget: 'chores.fourWeeks', size: '2x1' },
    { id: 'chores.week', widget: 'chores.week', size: '2x2' },
    { id: 'chores.rewards', widget: 'chores.rewards', size: '2x2' },
    { id: 'chores.bank', widget: 'chores.bank', size: '2x1' },
    { id: 'chores.grabs', widget: 'chores.grabs', size: '2x1' },
  ];
}
