import { describe, expect, it } from 'vitest';
import { goalContainer, goalContainerReference } from '@/test/wireFixtures';
import { INDENT, pillarNames, pillarOptions } from './pillars';

const year = goalContainer({ id: 1, depth: 1, name: 'Our year', path: [] });
delete year.parentId;
const outside = goalContainer({
  id: 2,
  parentId: 1,
  depth: 2,
  name: 'Getting outside',
  path: [goalContainerReference(), goalContainerReference({ id: 2, name: 'Getting outside' })],
});
const kids = goalContainer({
  id: 3,
  parentId: 2,
  depth: 3,
  name: 'Time with the kids',
  path: [
    goalContainerReference(),
    goalContainerReference({ id: 2, name: 'Getting outside' }),
    goalContainerReference({ id: 3, name: 'Time with the kids' }),
  ],
});
const home = goalContainer({ id: 4, parentId: 1, depth: 2, name: 'Home', path: [] });

const lost = goalContainer({ id: 8, parentId: 99, depth: 3, name: 'Lost child', path: [] });
const grand = goalContainer({ id: 9, parentId: 8, depth: 4, name: 'Grandchild', path: [] });

describe('pillars', () => {
  it('starts a branch for a container whose parent is missing, its own children beneath it', () => {
    const options = pillarOptions([year, home, grand, lost]);
    expect(options.map((each) => each.label)).toEqual([
      'Our year',
      'Home',
      'Lost child',
      `${INDENT}Grandchild`,
    ]);
  });

  it('lists a child under its parent, indented, by its own name', () => {
    const options = pillarOptions([year, outside, home, kids]);
    expect(options.map((each) => each.label)).toEqual([
      'Our year',
      'Getting outside',
      `${INDENT}Time with the kids`,
      'Home',
    ]);
    expect(options.every((each) => !each.label.includes(' / '))).toBe(true);
  });

  it.each([
    { name: 'a pillar', container: outside, expected: { name: 'Getting outside' } },
    {
      name: 'a child',
      container: kids,
      expected: { name: 'Time with the kids', parent: 'Getting outside' },
    },
    { name: 'nothing', container: undefined, expected: { name: '' } },
  ])('names $name by its own name and its parent', ({ container, expected }) => {
    expect(pillarNames(container)).toEqual(expected);
  });
});
