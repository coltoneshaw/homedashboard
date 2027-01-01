import { describe, expect, it } from 'vitest';
import type { TemplateTile } from '@/lib/wire';
import { project, projectList, templateTile } from '@/test/wireFixtures';
import { templateTiles } from './templateTiles';

const widgets: Readonly<Record<string, { isRepeatable: boolean }>> = {
  'lists.list': { isRepeatable: true },
  'basics.note': { isRepeatable: true },
  'basics.countdown': { isRepeatable: true },
  'calendar.day': { isRepeatable: false },
};
const widgetOf = (id: string) => widgets[id];
const listTile = (listAt = 0, size = '6x3') =>
  templateTile({ size, fromProject: ['listId'], listAt });

const made = project({
  name: 'Game night',
  day: '2027-01-09',
  personIds: [2, 3],
  boardKey: 'game-night',
  lists: [projectList({ listId: 41 }), projectList({ listId: 42, name: 'Snacks', isTasks: false })],
});

describe('templateTiles', () => {
  it.each<[string, TemplateTile, object | undefined]>([
    ['the tasks list', listTile(), { listId: 41 }],
    ['a list by its place', listTile(1), { listId: 42 }],
    ['none chosen when the list is not there', listTile(5), { listId: 0 }],
    [
      'the project’s day, name, people and board',
      templateTile({
        widget: 'basics.countdown',
        size: '1x1',
        settings: { tone: 'quiet' },
        fromProject: ['day', 'title', 'people', 'boardKey'],
      }),
      {
        tone: 'quiet',
        day: '2027-01-09',
        title: 'Game night',
        people: [2, 3],
        boardKey: 'game-night',
      },
    ],
    [
      'what the template kept as it is',
      templateTile({ widget: 'basics.note', size: '2x3', settings: { words: 'Chips' } }),
      { words: 'Chips' },
    ],
    ['no settings when none', templateTile({ widget: 'calendar.day' }), undefined],
  ])('fills %s', (_, tile, settings) => {
    expect(templateTiles([tile], made, widgetOf)[0]?.settings).toEqual(settings);
  });

  it('leaves out a day the project does not have', () => {
    const tile = templateTile({ widget: 'basics.countdown', fromProject: ['day'] });
    const { day: _, ...noDay } = made;
    expect(templateTiles([tile], noDay, widgetOf)[0]?.settings).toBeUndefined();
  });

  it('numbers a widget that repeats, names one that does not, and drops one it lacks', () => {
    const tiles = templateTiles(
      [
        listTile(0, '4x3'),
        templateTile({ size: '2x3', isRowStart: true }),
        templateTile({ widget: 'calendar.day', size: '2x3' }),
        templateTile({ widget: 'gone.widget', size: '1x1' }),
      ],
      made,
      widgetOf,
    );
    expect(tiles.map((tile) => [tile.id, tile.size, tile.isRowStart])).toEqual([
      ['lists.list:1', '4x3', undefined],
      ['lists.list:2', '2x3', true],
      ['calendar.day', '2x3', undefined],
    ]);
  });
});
