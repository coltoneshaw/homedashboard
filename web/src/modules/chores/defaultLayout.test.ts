import { describe, expect, it } from 'vitest';
import { defaultLayout } from './defaultLayout';

const alex = { personId: 1, isKid: false };
const jo = { personId: 2, isKid: false };
const fi = { personId: 3, isKid: true };
const wren = { personId: 4, isKid: true };

function peopleOf(me: number | undefined) {
  return defaultLayout([alex, jo, fi, wren], me)
    .filter((placement) => placement.widget === 'chores.person')
    .map((placement) => `${placement.id.split(':', 2)[1]}:${placement.size}`);
}

describe('defaultLayout', () => {
  it.each([
    {
      name: 'nobody signed in: kids first, then parents',
      me: undefined,
      order: ['3:2x1', '4:2x1', '1:2x1', '2:2x1'],
    },
    {
      name: 'a kid signed in: their own first',
      me: 3,
      order: ['3:2x1', '1:2x1', '2:2x1', '4:2x1'],
    },
    {
      name: 'a parent signed in: their own first',
      me: 1,
      order: ['1:2x1', '2:2x1', '3:2x1', '4:2x1'],
    },
  ])('$name', ({ me, order }) => {
    expect(peopleOf(me)).toEqual(order);
  });

  it('puts the family tiles after the people', () => {
    expect(
      defaultLayout([alex], undefined).map((placement) => `${placement.widget}:${placement.size}`),
    ).toEqual([
      'chores.person:2x1',
      'chores.race:2x1',
      'chores.fourWeeks:2x1',
      'chores.week:2x2',
      'chores.rewards:2x2',
      'chores.bank:2x1',
      'chores.grabs:2x1',
    ]);
  });
});
