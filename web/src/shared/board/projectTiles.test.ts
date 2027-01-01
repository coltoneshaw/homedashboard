import { describe, expect, it } from 'vitest';
import { project } from '@/test/wireFixtures';
import { projectTiles } from './projectTiles';

const shape = (tiles: ReturnType<typeof projectTiles>) =>
  tiles.map((tile) => `${tile.id} ${tile.size}`);

describe('projectTiles', () => {
  it.each([
    [
      'hosting',
      ['lists.list:1 3x3', 'basics.countdown:1 1x1', 'calendar.day 2x3', 'meals.tonight 1x2'],
    ],
    [
      'trip',
      ['lists.list:1 3x3', 'basics.countdown:1 1x1', 'calendar.day 2x3', 'calendar.weather 1x2'],
    ],
    ['moving', ['lists.list:1 3x3', 'basics.countdown:1 1x3', 'calendar.day 2x3']],
    [undefined, ['lists.list:1 3x3', 'basics.countdown:1 1x3', 'calendar.day 2x3']],
  ])('fills the three rows of the wall for a %s project', (templateKey, tiles) => {
    const given = project(templateKey ? { templateKey } : {});
    expect(shape(projectTiles(given))).toEqual(tiles);
  });

  it.each([
    [
      'hosting',
      [
        'lists.list:1 3x3',
        'basics.countdown:1 1x1',
        'calendar.day 2x3',
        'meals.tonight 1x1',
        'basics.note:1 1x1',
      ],
    ],
    [
      'moving',
      ['lists.list:1 3x3', 'basics.countdown:1 1x1', 'calendar.day 2x3', 'basics.note:1 1x2'],
    ],
  ])(
    'puts the notes under the countdown on a %s project, in the room the tile above held',
    (templateKey, tiles) => {
      const given = projectTiles(project({ templateKey }), ['Spare blankets', 'Bedtime']);
      expect(shape(given)).toEqual(tiles);
      expect(given.at(-1)?.settings).toEqual({
        title: 'Remember',
        words: 'Spare blankets\nBedtime',
      });
    },
  );

  it.each([
    ['moving', [], ['lists.list:1 3x3', 'calendar.day 3x3']],
    ['trip', [], ['lists.list:1 3x3', 'calendar.weather 1x3', 'calendar.day 2x3']],
    [
      'hosting',
      ['Bedtime'],
      ['lists.list:1 3x3', 'meals.tonight 1x1', 'calendar.day 2x3', 'basics.note:1 1x2'],
    ],
  ])('leaves out the countdown on a %s project with no day', (templateKey, notes, tiles) => {
    const { day: _day, ...noDay } = project({ templateKey });
    const given = projectTiles(noDay, notes);
    expect(shape(given)).toEqual(tiles);
    expect(given.find((tile) => tile.id === 'calendar.day')?.settings).not.toHaveProperty('day');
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
