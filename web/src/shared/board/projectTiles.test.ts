import { describe, expect, it } from 'vitest';
import { project } from '@/test/wireFixtures';
import { projectTiles } from './projectTiles';

const shape = (tiles: ReturnType<typeof projectTiles>) =>
  tiles.map((tile) => `${tile.id} ${tile.size}`);

describe('projectTiles', () => {
  it.each([
    [
      'hosting',
      ['lists.list:1 3x2', 'basics.countdown:1 1x1', 'calendar.day 2x2', 'meals.tonight 1x1'],
    ],
    [
      'trip',
      ['lists.list:1 3x2', 'basics.countdown:1 1x1', 'calendar.day 2x2', 'calendar.weather 1x1'],
    ],
    ['moving', ['lists.list:1 3x2', 'basics.countdown:1 1x2', 'calendar.day 2x2']],
    [undefined, ['lists.list:1 3x2', 'basics.countdown:1 1x2', 'calendar.day 2x2']],
  ])('fills two whole rows for a %s project', (templateKey, tiles) => {
    const given = project(templateKey ? { templateKey } : {});
    expect(shape(projectTiles(given))).toEqual(tiles);
  });

  it('puts the notes in a row of their own and grows the day to meet it', () => {
    const tiles = projectTiles(project({ templateKey: 'hosting' }), ['Spare blankets', 'Bedtime']);
    expect(shape(tiles)).toEqual([
      'lists.list:1 3x2',
      'basics.countdown:1 1x1',
      'calendar.day 2x3',
      'meals.tonight 1x1',
      'basics.note:1 4x1',
    ]);
    expect(tiles.at(-1)?.settings).toEqual({ title: 'Remember', words: 'Spare blankets\nBedtime' });
  });

  it('sets every tile to the project: its list, its day and who helps', () => {
    const tiles = projectTiles(
      project({
        name: 'Hosting friends',
        day: '2027-03-06',
        listId: 12,
        personIds: [2, 1],
        templateKey: 'hosting',
      }),
    );
    expect(tiles.map((tile) => tile.settings)).toEqual([
      { listId: 12 },
      { title: 'Hosting friends', day: '2027-03-06' },
      { people: [2, 1], day: '2027-03-06' },
      { day: '2027-03-06' },
    ]);
  });
});
