import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { GoalTile } from './GoalTile';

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
});
