import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { goal, goalDetail, goalStreak, goalTrack } from '@/test/wireFixtures';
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

  it.each([
    { name: 'a streak of five', count: 5, shown: '5 wk streak' },
    { name: 'a streak of zero', count: 0, shown: undefined },
  ])('draws $name under a 1x1 tile', async ({ count, shown }) => {
    stubApi({
      ...goalsStubs(),
      'GET /goal-series/{id}': () =>
        goalDetail({
          tracks: [
            goalTrack({ streak: goalStreak({ count, best: 5, label: `${String(count)} wk` }) }),
          ],
        }),
    });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
    await screen.findByRole('heading', { name: 'Read twelve books' });
    if (shown) expect(await screen.findByText(shown)).toBeVisible();
    else expect(screen.queryByText(/wk/)).toBeNull();
  });

  it('says so when the goal cannot be read', async () => {
    stubApi({ ...goalsStubs(), 'GET /goal-series/{id}': () => refuse(500, 'Down') });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
    expect(await screen.findByText('Could not load')).toBeVisible();
  });

  it.each([
    {
      name: 'one row on a 1x1: the next step, no more line',
      size: '1x1' as const,
      steps: 3,
      visible: ['Step 1'],
      hidden: ['Step 2', 'Step 3'],
      more: null,
    },
    {
      name: 'two steps fit a 2x1 with no more line',
      size: '2x1' as const,
      steps: 2,
      visible: ['Step 1', 'Step 2'],
      hidden: [],
      more: null,
    },
    {
      name: 'three steps on a 2x1 give a row to the more line',
      size: '2x1' as const,
      steps: 3,
      visible: ['Step 1'],
      hidden: ['Step 2', 'Step 3'],
      more: '+2 more',
    },
    {
      name: 'ten steps on a 2x2 show seven and the more line',
      size: '2x2' as const,
      steps: 10,
      visible: ['Step 1', 'Step 7'],
      hidden: ['Step 8', 'Step 10'],
      more: '+3 more',
    },
  ])('draws a checklist: $name', async ({ size, steps, visible, hidden, more }) => {
    const items = Array.from({ length: steps }, (_, index) =>
      step(index + 1, `Step ${String(index + 1)}`, false),
    );
    stubApi({
      ...goalsStubs(),
      'GET /goal-series/{id}': () =>
        goalDetail({
          ...goal({ id: 7, seriesId: 7, title: 'Get ready to camp', shape: 'steps' }),
          steps: items,
        }),
    });
    renderUi(<GoalTile settings={{ seriesId: 7 }} size={size} />);
    expect(await screen.findByRole('heading', { name: 'Get ready to camp' })).toBeVisible();
    for (const title of visible) expect(screen.getByText(title)).toBeVisible();
    for (const title of hidden) expect(screen.queryByText(title)).not.toBeInTheDocument();
    if (more) expect(screen.getByText(more)).toBeVisible();
    else expect(screen.queryByText(/^\+\d+ more$/)).not.toBeInTheDocument();
  });
});
