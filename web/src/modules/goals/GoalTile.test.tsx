import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { goal, goalDetail } from '@/test/wireFixtures';
import { GoalTile } from './GoalTile';

const step = (id: number, title: string, isDone: boolean) => ({
  id,
  title,
  sortOrder: id,
  isGate: false,
  isDone,
});

describe('GoalTile', () => {
  it.each([['1x1' as const], ['2x1' as const], ['2x2' as const]])(
    'draws the goal of its series at %s',
    async (size) => {
      stubApi(goalsStubs());
      renderUi(<GoalTile settings={{ seriesId: 1 }} size={size} />);
      expect(await screen.findByRole('heading', { name: 'Read twelve books' })).toBeVisible();
    },
  );

  it('says so when the goal cannot be read', async () => {
    stubApi({ ...goalsStubs(), 'GET /goal-series/{id}': () => refuse(500, 'Down') });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
    expect(await screen.findByText('Could not load')).toBeVisible();
  });

  it.each([
    { size: '2x1' as const, shown: ['Pack the car', 'Find the map'], left: null },
    { size: '2x2' as const, shown: ['Buy the tent', 'Pack the car', 'Find the map'], left: null },
  ])('draws the steps of a checklist at $size', async ({ size, shown }) => {
    stubApi({
      ...goalsStubs(),
      'GET /goal-series/{id}': () =>
        goalDetail({
          ...goal({ id: 7, seriesId: 7, title: 'Get ready to camp', shape: 'steps' }),
          steps: [
            step(1, 'Buy the tent', true),
            step(2, 'Pack the car', false),
            step(3, 'Find the map', false),
          ],
        }),
    });
    renderUi(<GoalTile settings={{ seriesId: 7 }} size={size} />);
    expect(await screen.findByRole('heading', { name: 'Get ready to camp' })).toBeVisible();
    const drawn = shown.slice(0, size === '2x1' ? 2 : 3);
    for (const title of drawn) {
      expect(screen.getByText(title)).toBeVisible();
    }
    if (size === '2x1') expect(screen.queryByText('Buy the tent')).not.toBeInTheDocument();
  });
});
