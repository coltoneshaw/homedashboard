import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsHousehold, goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { goalList, goalRollup } from '@/test/wireFixtures';
import { MyGoalsFor, MyGoalsView } from './MyGoalsTile';

const { goals } = goalsHousehold();
const rollup = goalRollup({ label: 'All on track', tone: 'good' });

describe('MyGoalsView', () => {
  it.each([
    {
      size: '1x1' as const,
      seen: ['2 goals', 'All on track', 'Next'],
      unseen: ['Read twelve books'],
    },
    {
      size: '2x1' as const,
      seen: ['Read twelve books', 'Walk three times a week'],
      unseen: ['Next'],
    },
    {
      size: '2x2' as const,
      seen: ['Read twelve books', 'Walk three times a week'],
      unseen: ['Next'],
    },
  ])('lays itself out at $size', ({ size, seen, unseen }) => {
    renderUi(<MyGoalsView goals={goals.slice(0, 2)} rollup={rollup} personId={1} size={size} />);
    for (const text of seen) expect(screen.getAllByText(text).length).toBeGreaterThan(0);
    for (const text of unseen) expect(screen.queryByText(text)).toBeNull();
  });

  it('says how many more when the tile is full', () => {
    renderUi(<MyGoalsView goals={[...goals, ...goals]} rollup={rollup} personId={1} size="2x1" />);
    expect(screen.getByText('5 more')).toBeVisible();
  });
});

describe('goals the server sends', () => {
  it.each([
    { name: 'a flag shows the line', isMore: true, line: 1 },
    { name: 'no flag, no line', isMore: false, line: 0 },
  ])('$name', async ({ isMore, line }) => {
    stubApi({
      ...goalsStubs(),
      'GET /goals': () => goalList({ goals, isMoreForParents: isMore }),
    });
    renderUi(<MyGoalsFor personId={1} size="2x1" />);
    expect(await screen.findAllByText('Read twelve books')).not.toHaveLength(0);
    expect(screen.queryAllByRole('button', { name: /More for parents/ })).toHaveLength(line);
  });

  it('says so when goals cannot be read', async () => {
    stubApi({ 'GET /goals': () => refuse(500, 'Down') });
    renderUi(<MyGoalsFor personId={1} size="2x1" />);
    expect(await screen.findByText('This did not load')).toBeVisible();
  });
});
