import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { NumbersHiddenContext } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { goalList, goalRollup, goalRollupPart } from '@/test/wireFixtures';
import { YearTile } from './YearTile';

describe('YearTile', () => {
  it.each([
    {
      name: 'each group the server counts, and the done',
      rollup: goalRollup(),
      seen: [
        ['3', 'on track'],
        ['1', 'to pick up'],
        ['1', 'done'],
      ],
    },
    {
      name: 'nothing done left out',
      rollup: goalRollup({
        goalsDone: 0,
        parts: [goalRollupPart({ count: 7, label: '7 on track' })],
      }),
      seen: [['7', 'on track']],
    },
    {
      name: 'the paused apart',
      rollup: goalRollup({
        goalsDone: 0,
        paused: 2,
        parts: [goalRollupPart({ count: 4, label: '4 on track' })],
      }),
      seen: [
        ['4', 'on track'],
        ['2', 'paused'],
      ],
    },
    { name: 'no counts with no goals', rollup: goalRollup({ goalsDone: 0, parts: [] }), seen: [] },
  ])('shows $name', async ({ rollup, seen }) => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => goalList({ rollup }) });
    renderUi(<YearTile />);
    await screen.findByRole('heading', { level: 2 });
    for (const [count = '', words = ''] of seen) {
      expect(await screen.findByText(words)).toBeVisible();
      expect(screen.getAllByText(count).length).toBeGreaterThan(0);
    }
    if (seen.length === 0) expect(screen.queryByText('on track')).toBeNull();
  });

  it('hides every count when the numbers are hidden', async () => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => goalList({ rollup: goalRollup() }) });
    renderUi(
      <NumbersHiddenContext value={true}>
        <YearTile />
      </NumbersHiddenContext>,
    );
    expect(await screen.findByText('on track')).toBeVisible();
    expect(screen.getAllByRole('img', { name: 'Hidden' })).toHaveLength(3);
    expect(screen.queryByText('3')).toBeNull();
  });

  it('says so when the goals cannot be read', async () => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => refuse(500, 'Down.') });
    renderUi(<YearTile />);
    expect(await screen.findByText('Could not load the goals')).toBeVisible();
  });
});
