import { describe, expect, it } from 'vitest';
import { goal } from '@/test/wireFixtures';
import { goalPlacements } from './goalsBoard';

describe('goalPlacements', () => {
  it.each([
    {
      name: 'one tile per series, the year first and the PIN count last',
      goals: [
        goal({ id: 1, seriesId: 1 }),
        goal({ id: 2, seriesId: 1 }),
        goal({ id: 3, seriesId: 3 }),
      ],
      withYear: true,
      isMoreForParents: true,
      ids: ['goals.year', 'goals.goal:1', 'goals.goal:3', 'goals.kept'],
    },
    {
      name: 'no year and no count on a person page of someone with nothing kept',
      goals: [goal({ id: 4, seriesId: 4 })],
      withYear: false,
      isMoreForParents: false,
      ids: ['goals.goal:4'],
    },
    { name: 'nothing for no goals', goals: [], withYear: false, isMoreForParents: false, ids: [] },
  ])('$name', ({ goals, withYear, isMoreForParents, ids }) => {
    expect(goalPlacements(goals, { withYear, isMoreForParents }).map((tile) => tile.id)).toEqual(
      ids,
    );
  });

  it('sizes a tile by what the goal is', () => {
    const [steps, date, total] = goalPlacements(
      [
        goal({ seriesId: 1, shape: 'steps' }),
        goal({ seriesId: 2, shape: 'date' }),
        goal({ seriesId: 3, shape: 'total' }),
      ],
      { withYear: false, isMoreForParents: false },
    );
    expect([steps?.size, date?.size, total?.size]).toEqual(['2x1', '2x1', '1x1']);
  });
});
