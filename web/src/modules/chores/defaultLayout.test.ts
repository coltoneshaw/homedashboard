import { describe, expect, it } from 'vitest';
import { defaultLayout } from './defaultLayout';

const alex = { personId: 1, jobs: 2, isKid: false };
const jo = { personId: 2, jobs: 5, isKid: false };
const fi = { personId: 3, jobs: 3, isKid: true };
const wren = { personId: 4, jobs: 9, isKid: true };

function peopleOf(me: number | undefined, people = [alex, jo, fi, wren]) {
  return defaultLayout(people, me)
    .filter((placement) => placement.widget === 'chores.person')
    .map((placement) => `${placement.id.split(':', 2)[1]}:${placement.size}`);
}

describe('defaultLayout', () => {
  it.each([
    {
      name: 'nobody signed in: kids first, then parents, each sized by its jobs',
      me: undefined,
      order: ['3:2x2', '4:2x2', '1:2x1', '2:2x2'],
    },
    {
      name: 'a kid signed in: their own first',
      me: 3,
      order: ['3:2x2', '1:2x1', '2:2x2', '4:2x2'],
    },
    {
      name: 'a parent signed in: their own first',
      me: 1,
      order: ['1:2x1', '2:2x2', '3:2x2', '4:2x2'],
    },
  ])('$name', ({ me, order }) => {
    expect(peopleOf(me)).toEqual(order);
  });

  it('sizes by the jobs a person has, not the jobs left', () => {
    expect(peopleOf(undefined, [{ ...fi, jobs: 3 }])).toEqual(['3:2x2']);
    expect(peopleOf(undefined, [{ ...fi, jobs: 2 }])).toEqual(['3:2x1']);
  });

  it('puts the race, the week, the bank, the grabs and the rewards after the people', () => {
    expect(defaultLayout([alex], undefined).map((placement) => placement.widget)).toEqual([
      'chores.person',
      'chores.race',
      'chores.week',
      'chores.bank',
      'chores.grabs',
      'chores.rewards',
    ]);
  });
});
