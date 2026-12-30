import { describe, expect, it } from 'vitest';
import { project } from '@/test/wireFixtures';
import { projectTiles } from './projectTiles';

describe('projectTiles', () => {
  it.each([
    ['hosting', ['basics.countdown', 'lists.list', 'meals.tonight']],
    ['moving', ['basics.countdown', 'lists.list', 'calendar.month']],
    ['trip', ['basics.countdown', 'lists.list', 'calendar.weather']],
    [undefined, ['basics.countdown', 'lists.list']],
  ])('starts a %s project with its tiles', (templateKey, widgets) => {
    const tiles = projectTiles(project(templateKey ? { templateKey } : {}));
    expect(tiles.map((tile) => tile.widget)).toEqual(widgets);
  });

  it('names a tile that goes on a board once by its widget', () => {
    const tiles = projectTiles(project({ templateKey: 'hosting' }));
    expect(tiles.map((tile) => tile.id)).toEqual([
      'basics.countdown:1',
      'lists.list:1',
      'meals.tonight',
    ]);
  });

  it('counts down to the project and shows its own list', () => {
    const [countdown, list] = projectTiles(
      project({ name: 'Moving day', day: '2027-03-01', listId: 12 }),
    );
    expect(countdown?.settings).toEqual({ title: 'Moving day', day: '2027-03-01' });
    expect(list?.settings).toEqual({ listId: 12 });
  });
});
