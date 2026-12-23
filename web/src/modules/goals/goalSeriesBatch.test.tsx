import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { goal, goalDetail } from '@/test/wireFixtures';
import { GoalTile } from './GoalTile';

const titles: Record<number, string> = {
  1: 'Read twelve books',
  2: 'Learn to swim',
  3: 'Run a 5k',
};

/**
Three goal tiles, as a board draws them, against a server that answers the
batched read with the series it knows: every read it was sent, as its ids.
*/
function board({ known, fails = false }: { known: readonly number[]; fails?: boolean }) {
  const reads: string[] = [];
  stubApi({
    ...goalsStubs(),
    'GET /goal-series': ({ query }) => {
      reads.push(query.get('ids') ?? '');
      if (fails) return refuse(500, 'Down');
      const asked = (query.get('ids') ?? '').split(',').map(Number);
      return {
        goals: asked
          .filter((id) => known.includes(id))
          .map((id) => goalDetail(goal({ id, seriesId: id, title: titles[id] ?? '' }))),
        isMoreForParents: false,
      };
    },
  });
  renderUi(
    <>
      <GoalTile settings={{ seriesId: 1 }} size="2x1" />
      <GoalTile settings={{ seriesId: 2 }} size="2x1" />
      <GoalTile settings={{ seriesId: 3 }} size="2x1" />
    </>,
  );
  return reads;
}

describe('goal series read together', () => {
  it('asks once for every tile drawn together, and each draws its own', async () => {
    const reads = board({ known: [1, 2, 3] });
    for (const title of Object.values(titles)) {
      expect(await screen.findByRole('heading', { name: title })).toBeVisible();
    }
    expect(reads).toEqual(['1,2,3']);
  });

  it('shows a series the answer leaves out as not found, and the rest as usual', async () => {
    board({ known: [1, 3] });
    expect(await screen.findByRole('heading', { name: 'Read twelve books' })).toBeVisible();
    expect(await screen.findByRole('heading', { name: 'Run a 5k' })).toBeVisible();
    expect(await screen.findByText('Not found')).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Learn to swim' })).toBeNull();
  });

  it('fails every tile when the read fails', async () => {
    const reads = board({ known: [1, 2, 3], fails: true });
    await waitFor(() => {
      expect(screen.queryAllByText('Could not load')).toHaveLength(3);
    });
    expect(reads).toEqual(['1,2,3']);
  });
});
