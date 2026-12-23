import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { goal, goalDetail } from '@/test/wireFixtures';
import { useGoalSeries } from './api/useGoalSeries';
import type { GoalSpan } from './api/useGoalSeries';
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

  it.each([
    { name: '50 series', count: 50, reads: 1 },
    { name: '51 series', count: 51, reads: 2 },
    { name: '120 series', count: 120, reads: 3 },
  ])('asks at most 50 at a time: $name in $reads reads', async ({ count, reads }) => {
    const asked = serve();
    const ids = Array.from({ length: count }, (_, index) => index + 1);
    renderUi(
      <>
        {ids.map((id) => (
          <One key={id} id={id} />
        ))}
      </>,
    );
    expect(await screen.findByText(`series ${String(count)} period`)).toBeVisible();
    await waitFor(() => {
      expect(screen.getAllByText(/^series \d+ period$/)).toHaveLength(count);
    });
    expect(asked.map((read) => read.ids.split(',').length)).toEqual(
      Array.from({ length: reads }, (_, index) => Math.min(50, count - index * 50)),
    );
    expect(asked.flatMap((read) => read.ids.split(',').map(Number))).toEqual(ids);
  });

  it('asks only for a tile drawn later, in a read of its own', async () => {
    const asked = serve();
    renderUi(<Later />);
    expect(await screen.findByText('series 2 period')).toBeVisible();
    expect(asked).toEqual([{ ids: '1,2', span: 'period' }]);
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    expect(await screen.findByText('series 3 period')).toBeVisible();
    expect(asked).toEqual([
      { ids: '1,2', span: 'period' },
      { ids: '3', span: 'period' },
    ]);
  });

  it('asks once a span when two spans are asked for together', async () => {
    const asked = serve();
    renderUi(
      <>
        <One id={1} span="period" />
        <One id={2} span="year" />
        <One id={1} span="year" />
      </>,
    );
    expect(await screen.findByText('series 1 period')).toBeVisible();
    await waitFor(() => {
      expect(screen.getAllByText(/ year$/)).toHaveLength(2);
    });
    expect(asked).toHaveLength(2);
    expect(asked).toContainEqual({ ids: '1', span: 'period' });
    expect(asked).toContainEqual({ ids: '2,1', span: 'year' });
  });

  it('asks for a series once when two tiles show it', async () => {
    const asked = serve();
    renderUi(
      <>
        <One id={4} />
        <One id={4} />
      </>,
    );
    await waitFor(() => {
      expect(screen.getAllByText('series 4 period')).toHaveLength(2);
    });
    expect(asked).toEqual([{ ids: '4', span: 'period' }]);
  });
});

/**
A server that knows every series and answers each with its id and the span
asked in the title: every read it was sent.
*/
function serve() {
  const asked: { ids: string; span: string }[] = [];
  stubApi({
    'GET /goal-series': ({ query }) => {
      const ids = query.get('ids') ?? '';
      const span = query.get('span') ?? 'period';
      asked.push({ ids, span });
      return {
        goals: ids
          .split(',')
          .map(Number)
          .map((id) =>
            goalDetail(goal({ id, seriesId: id, title: `series ${String(id)} ${span}` })),
          ),
        isMoreForParents: false,
      };
    },
  });
  return asked;
}

/**
One tile's read of one series, drawn as its title.
*/
function One({ id, span = 'period' }: { id: number; span?: GoalSpan }) {
  const series = useGoalSeries(id, span);
  return <p>{series.data?.title ?? ''}</p>;
}

/**
Two tiles at first, and a third a person adds after they have drawn.
*/
function Later() {
  const [isAdded, setIsAdded] = useState(false);
  return (
    <>
      <One id={1} />
      <One id={2} />
      {isAdded ? <One id={3} /> : null}
      <button
        onClick={() => {
          setIsAdded(true);
        }}
      >
        Add a tile
      </button>
    </>
  );
}
