import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it } from 'vitest';
import { goalsHousehold, goalsStubs } from '@/test/goalsHousehold';
import { goalRollup } from '@/test/wireFixtures';
import { stubApi } from '@/test/renderUi';
import { goalKeys } from './goalKeys';
import { useAllGoalEntries } from './useAllGoalEntries';
import { useGoal } from './useGoal';
import { useGoalContainer } from './useGoalContainer';
import { useGoalContainers } from './useGoalContainers';
import { useGoalEntries } from './useGoalEntries';
import { useGoalList } from './useGoalList';
import { useGoalSeries } from './useGoalSeries';
import { useGoalTypes } from './useGoalTypes';

function wrapper({ children }: { children: ReactNode }) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}

async function read(hook: () => { data: unknown; isSuccess: boolean }): Promise<unknown> {
  const view = renderHook(hook, { wrapper });
  await waitFor(() => {
    expect(view.result.current.isSuccess).toBe(true);
  });
  return view.result.current.data;
}

describe('the goals read hooks', () => {
  const rows: [string, () => { data: unknown; isSuccess: boolean }, string, unknown][] = [
    ['useGoalList', () => useGoalList(), 'goals.length', 4],
    ['useGoal', () => useGoal(3), 'title', 'Book the ferry'],
    ['useGoalSeries', () => useGoalSeries(2, 'year'), 'id', 2],
    ['useGoalEntries', () => useGoalEntries(1), 'entries.length', 2],
    ['useAllGoalEntries', () => useAllGoalEntries({ personId: 2 }), 'entries.length', 1],
    ['useGoalContainers', () => useGoalContainers(), 'containers.length', 3],
    ['useGoalContainer', () => useGoalContainer(2), 'goals.length', 1],
    ['useGoalTypes', () => useGoalTypes(), 'types.length', 1],
  ];

  it.each(rows)('%s reads its route', async (_name, hook, path, expected) => {
    stubApi(goalsStubs());
    expect(await read(hook)).toHaveProperty(path, expected);
  });

  const idle: [string, () => { fetchStatus: string }][] = [
    ['useGoal', () => useGoal(undefined)],
    ['useGoalSeries', () => useGoalSeries(undefined)],
    ['useGoalEntries', () => useGoalEntries(undefined)],
    ['useGoalContainer', () => useGoalContainer(undefined)],
  ];

  it.each(idle)('%s asks nothing without an id', (_name, hook) => {
    stubApi({});
    const view = renderHook(hook, { wrapper });
    expect(view.result.current.fetchStatus).toBe('idle');
  });

  it('sends the query it is given', async () => {
    const asked: string[] = [];
    stubApi({
      ...goalsStubs(),
      'GET /goals': ({ query }) => {
        asked.push(query.toString());
        return { goals: [], rollup: goalRollup(), isMoreForParents: false };
      },
    });
    await read(() => useGoalList({ containerId: 2, state: 'done' }));
    expect(asked).toEqual(['containerId=2&state=done']);
  });

  it('keys everything under the module root', () => {
    expect(goalKeys.all()).toEqual(['goals']);
    expect(goalKeys.detail(3)[0]).toBe('goals');
  });

  it('builds one goal of each shape and frame', () => {
    const { goals } = goalsHousehold();
    expect(new Set(goals.map((g) => g.shape))).toEqual(
      new Set(['total', 'level', 'steps', 'date']),
    );
    expect(new Set(goals.map((g) => g.frame))).toEqual(
      new Set(['by_date', 'year', 'repeating', 'open']),
    );
    expect(goals.some((g) => g.tracking === 'each' && g.tracks.length > 1)).toBe(true);
  });
});
