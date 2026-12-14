import { describe, expect, it } from 'vitest';
import { activeDockItem, dockItems } from './dockItems';

describe('dockItems', () => {
  it('lists every wall area in order', () => {
    expect(dockItems.map((item) => item.label)).toEqual([
      'Today',
      'Calendar',
      'Chores',
      'Meals',
      'Goals',
      'House',
      'Movies',
      'Money',
    ]);
  });
});

describe('activeDockItem', () => {
  it.each([
    ['/', 'today'],
    ['/calendar', 'calendar'],
    ['/chores', 'chores'],
    ['/meals', 'meals'],
    ['/meals/recipes/7', 'meals'],
    ['/goals', 'goals'],
    ['/goals/new', 'goals'],
    ['/goals/12', 'goals'],
    ['/goals/year', 'goals'],
    ['/house', 'house'],
    ['/movies', 'movies'],
    ['/money', 'money'],
  ])('lights %s as %s', (pathname, key) => {
    expect(activeDockItem(pathname)).toBe(key);
  });

  it.each(['/me/3', '/goals/reset', '/nowhere'])('lights nothing at %s', (pathname) => {
    expect(activeDockItem(pathname)).toBeUndefined();
  });
});
