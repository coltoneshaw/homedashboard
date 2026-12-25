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
The jobs a 2x1 person tile lists whole. Measured on the wall: a 2x1 is 210 px tall at 1920x1080 and 200 px at 1280x800 (a page of five rows), and lists two jobs whole; with three it lists one and "+2 more". Only a short window with fewer rows (1024x768: 290 px) lists three. A person with more jobs than this gets a 2x2.
*/
const ROWS_IN_SMALL = 2;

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
      size: person.jobs > ROWS_IN_SMALL ? '2x2' : '2x1',
      settings: { personId: person.personId },
    })),
    { id: 'chores.race', widget: 'chores.race', size: '2x1' },
    { id: 'chores.week', widget: 'chores.week', size: '2x1' },
    { id: 'chores.bank', widget: 'chores.bank', size: '1x1' },
    { id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' },
    { id: 'chores.rewards', widget: 'chores.rewards', size: '2x2' },
  ];
}
