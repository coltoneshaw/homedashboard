import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { NumbersHiddenContext } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { goalByGoal, goalList, goalRollup } from '@/test/wireFixtures';
import { YearTile } from './YearTile';

describe('YearTile', () => {
  it.each([
    {
      name: 'each group the server counts',
      rollup: goalRollup(),
      seen: [
        ['2', 'on track'],
        ['1', 'to pick up'],
        ['1', 'behind'],
        ['1', 'done'],
      ],
    },
    {
      name: 'nothing done left out',
      rollup: goalRollup({ byGoal: goalByGoal({ done: 0, behind: 0, push: 0, onTrack: 7 }) }),
      seen: [['7', 'on track']],
    },
    {
      name: 'a paused goal at its target once, as paused',
      rollup: goalRollup({
        goalsOpen: 6,
        goalsDone: 1,
        paused: 2,
        gone: 0,
        byGoal: goalByGoal({ paused: 2, gone: 0, done: 0, behind: 0, push: 0, onTrack: 4 }),
      }),
      seen: [
        ['4', 'on track'],
        ['2', 'paused'],
      ],
    },
    {
      name: 'a goal whose pick is gone apart, as no longer there',
      rollup: goalRollup({
        gone: 1,
        byGoal: goalByGoal({ paused: 0, gone: 1, done: 0, behind: 0, push: 0, onTrack: 4 }),
      }),
      seen: [
        ['4', 'on track'],
        ['1', 'no longer there'],
      ],
    },
    {
      name: 'no count for goals with no pace',
      rollup: goalRollup({
        byGoal: goalByGoal({ done: 0, behind: 0, push: 0, onTrack: 3, none: 2 }),
      }),
      seen: [['3', 'on track']],
    },
    {
      name: 'no counts with no goals',
      rollup: goalRollup({ byGoal: goalByGoal({ done: 0, behind: 0, push: 0, onTrack: 0 }) }),
      seen: [],
    },
  ])('shows $name', async ({ rollup, seen }) => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => goalList({ rollup }) });
    renderUi(<YearTile />);
    await screen.findByRole('heading', { level: 2 });
    for (const [count = '', words = ''] of seen) {
      expect(await screen.findByText(words)).toBeVisible();
      expect(screen.getAllByText(count).length).toBeGreaterThan(0);
    }
    if (seen.length === 0) expect(screen.queryByText('on track')).toBeNull();
    expect(screen.queryByText('no pace')).toBeNull();
  });

  it('hides every count when the numbers are hidden', async () => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => goalList({ rollup: goalRollup() }) });
    renderUi(
      <NumbersHiddenContext value={true}>
        <YearTile />
      </NumbersHiddenContext>,
    );
    expect(await screen.findByText('on track')).toBeVisible();
    expect(screen.getAllByRole('img', { name: 'Hidden' })).toHaveLength(4);
    expect(screen.queryByText('3')).toBeNull();
  });

  it('says so when the goals cannot be read', async () => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => refuse(500, 'Down.') });
    renderUi(<YearTile />);
    expect(await screen.findByText('Could not load the goals')).toBeVisible();
  });
});
