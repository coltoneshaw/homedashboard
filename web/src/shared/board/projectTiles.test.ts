import { describe, expect, it } from 'vitest';
import { project, projectList } from '@/test/wireFixtures';
import { projectTiles, withListTile, withoutListTile } from './projectTiles';

const shape = (tiles: ReturnType<typeof projectTiles>) =>
  tiles.map((tile) => `${tile.id} ${tile.size}`);

const wishList = projectList({ listId: 13, name: 'Wish list', isTasks: false });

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
    ['moving', [], ['lists.list:1 6x3']],
    ['trip', [], ['lists.list:1 6x3']],
    ['hosting', ['Bedtime'], ['lists.list:1 4x3', 'basics.note:1 2x3']],
  ])(
    'places only the list and the notes on a %s project with no day',
    (templateKey, notes, tiles) => {
      const { day: _day, ...noDay } = project({ templateKey });
      expect(shape(projectTiles(noDay, notes))).toEqual(tiles);
    },
  );

  it('puts the tasks list on the board even when it is not first', () => {
    const tiles = projectTiles(
      project({
        lists: [wishList, projectList({ listId: 12, name: 'Moving' })],
      }),
    );
    expect(tiles[0]?.settings).toEqual({ listId: 12 });
  });

  it('sets every tile to the project: its list, its day and who helps', () => {
    const tiles = projectTiles(
      project({
        name: 'Hosting friends',
        day: '2027-03-06',
        lists: [projectList({ listId: 12 }), wishList],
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

const tasks = (size: string) => ({
  id: 'lists.list:1',
  widget: 'lists.list',
  size,
  settings: { listId: 9 },
});

describe('list tiles', () => {
  const note = { id: 'basics.note:1', widget: 'basics.note', size: '2x3' };

  it.each([
    {
      name: 'a full board narrows its widest list',
      items: [tasks('4x3'), note],
      shape: ['lists.list:1 2x3', 'lists.list:l13 2x3', 'basics.note:1 2x3'],
    },
    {
      name: 'a list across the whole wall gives up two columns',
      items: [tasks('6x3')],
      shape: ['lists.list:1 4x3', 'lists.list:l13 2x3'],
    },
    {
      name: 'a board with a free column takes it at the end',
      items: [tasks('4x3')],
      shape: ['lists.list:1 4x3', 'lists.list:l13 2x3'],
    },
    {
      name: 'a full board with no wide list takes it at the end',
      items: [tasks('2x3'), { ...note, size: '4x3' }],
      shape: ['lists.list:1 2x3', 'basics.note:1 4x3', 'lists.list:l13 2x3'],
    },
  ])('$name', ({ items, shape: want }) => {
    expect(shape(withListTile(items, 13))).toEqual(want);
  });

  it.each([
    {
      name: 'a wider grid has a free column where the wall has none',
      items: [tasks('4x3'), note],
      grid: { across: 8, down: 3 },
      shape: ['lists.list:1 4x3', 'basics.note:1 2x3', 'lists.list:l13 2x3'],
    },
    {
      name: 'a smaller grid is full sooner, and the new tile is as tall as its neighbor',
      items: [tasks('4x2')],
      grid: { across: 4, down: 2 },
      shape: ['lists.list:1 2x2', 'lists.list:l13 2x2'],
    },
    {
      name: 'a grid two down with room takes a tile two down',
      items: [tasks('2x2')],
      grid: { across: 6, down: 2 },
      shape: ['lists.list:1 2x2', 'lists.list:l13 2x2'],
    },
  ])('$name', ({ items, grid, shape: want }) => {
    expect(shape(withListTile(items, 13, grid))).toEqual(want);
  });

  it('adds a tile once and takes off every tile of a list put away', () => {
    const first = tasks('6x3');
    const added = withListTile(withListTile([first], 13), 13);
    expect(added.map((item) => item.id)).toEqual(['lists.list:1', 'lists.list:l13']);
    expect(withoutListTile(added, 13)).toEqual([first]);
  });

  it.each([
    {
      name: 'a narrowed list is whole again',
      items: [
        tasks('2x3'),
        { ...tasks('2x3'), id: 'lists.list:l13', settings: { listId: 13 } },
        note,
      ],
      shape: ['lists.list:1 4x3', 'basics.note:1 2x3'],
    },
    {
      name: 'a list of another height keeps its size',
      items: [tasks('4x2'), { ...tasks('2x3'), id: 'lists.list:l13', settings: { listId: 13 } }],
      shape: ['lists.list:1 4x2'],
    },
    {
      name: 'a tile that is not a list keeps its size',
      items: [note, { ...tasks('2x3'), id: 'lists.list:l13', settings: { listId: 13 } }],
      shape: ['basics.note:1 2x3'],
    },
    {
      name: 'a list never grows to a size a list tile does not come in',
      items: [tasks('3x3'), { ...tasks('2x3'), id: 'lists.list:l13', settings: { listId: 13 } }],
      shape: ['lists.list:1 3x3'],
    },
    {
      name: 'a list never grows past the grid',
      items: [tasks('6x3'), { ...tasks('2x3'), id: 'lists.list:l13', settings: { listId: 13 } }],
      shape: ['lists.list:1 6x3'],
    },
    {
      name: 'a list on a wider grid stops at the widest list size',
      items: [tasks('6x3'), { ...tasks('2x3'), id: 'lists.list:l13', settings: { listId: 13 } }],
      grid: { across: 8, down: 3 },
      shape: ['lists.list:1 6x3'],
    },
  ])('putting away: $name', ({ items, shape: want, grid }) => {
    expect(shape(withoutListTile(items, 13, grid))).toEqual(want);
  });
});
