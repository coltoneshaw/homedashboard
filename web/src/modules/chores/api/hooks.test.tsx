import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it } from 'vitest';
import { qk } from '@/lib/queryKeys';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { stubApi } from '@/test/renderUi';
import {
  choreTick,
  choreTickInput,
  choreTickResult,
  rewardChoice,
  rewardGot,
  starAdjust,
} from '@/test/wireFixtures';
import { choresKeys } from './choresKeys';
import { useBuyReward } from './useBuyReward';
import { useChoreJobs } from './useChoreJobs';
import { useChoreTrips } from './useChoreTrips';
import { useRewardShop } from './useRewardShop';
import { useChoreTicks } from './useChoreTicks';
import { useChoresBoard } from './useChoresBoard';
import { useChoreTick, useTickChore } from './useTickChore';
import { useChoreUntick, useUntickChore } from './useUntickChore';
import { useRedemptions } from './useRedemptions';
import { useSpin } from './useSpin';
import { useUndoRedemption } from './useUndoRedemption';
import { useStarBank } from './useStarBank';
import { useStarLedger } from './useStarLedger';
import { useStarRules } from './useStarRules';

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

describe('the chores read hooks', () => {
  const rows: [string, () => { data: unknown; isSuccess: boolean }, string, unknown][] = [
    ['useChoresBoard', () => useChoresBoard(), 'people.length', 3],
    ['useChoresBoard for a day', () => useChoresBoard('2026-12-14'), 'date', '2026-12-14'],
    ['useChoreTicks', () => useChoreTicks({ from: '2026-12-01' }), 'ticks.length', 1],
    ['useChoreJobs', () => useChoreJobs(), 'jobs.length', 6],
    ['useChoreTrips', () => useChoreTrips('2026-12-01'), 'trips.length', 1],
    ['useRewardShop', () => useRewardShop(), 'rewards.length', 4],
    ['useStarBank', () => useStarBank(), 'balance', 12],
    ['useStarRules', () => useStarRules(), 'spinCost', 20],
    ['useStarLedger', () => useStarLedger(10), 'entries.length', 2],
    ['useRedemptions', () => useRedemptions(5), 'redemptions.length', 2],
  ];

  it.each(rows)('%s reads its route', async (_name, hook, path, expected) => {
    stubApi(choresStubs());
    expect(await read(hook)).toHaveProperty(path, expected);
  });

  it('sends the day and the range it is given', async () => {
    const asked: string[] = [];
    stubApi({
      ...choresStubs(),
      'GET /chores': ({ query }) => {
        asked.push(query.toString());
        return choresHousehold().board;
      },
    });
    await read(() => useChoresBoard('2026-12-14'));
    expect(asked).toEqual(['date=2026-12-14']);
  });

  it('keys the board under chores and the bank under stars', () => {
    expect(choresKeys.all()).toEqual(['chores']);
    expect(qk.stars.all()).toEqual(['stars']);
  });
});

describe('the chores write hooks', () => {
  const rows: [
    string,
    () => { mutate: (given: never) => void; isSuccess: boolean; data?: unknown },
    unknown,
    string,
    unknown,
  ][] = [
    [
      'useChoreTick',
      () => useChoreTick(),
      { jobId: 10, date: '2026-12-14', personId: 2 },
      'starsAdded',
      1,
    ],
    ['useChoreUntick', () => useChoreUntick(), { jobId: 10 }, 'starBalance', 11],
    ['useBuyReward', () => useBuyReward(), { rewardId: 1, personId: 2 }, 'starBalance', 2],
    ['useSpin', () => useSpin(), 3, 'redemption.kind', 'spin'],
    ['useUndoRedemption', () => useUndoRedemption(), 1, 'isRefunded', true],
  ];

  it.each(rows)(
    '%s sends its write and keeps the answer',
    async (_name, hook, given, path, expected) => {
      stubApi(choresStubs());
      const view = renderHook(hook, { wrapper });
      act(() => {
        view.result.current.mutate(given as never);
      });
      await waitFor(() => {
        expect(view.result.current.isSuccess).toBe(true);
      });
      expect(view.result.current.data).toHaveProperty(path, expected);
    },
  );

  it('sends the day and who in the tick', async () => {
    const seen: { query: string; body: unknown; id: string | undefined }[] = [];
    stubApi({
      ...choresStubs(),
      'PUT /chores/jobs/{id}/done': ({ path, query, body }) => {
        seen.push({ id: path['id'], query: query.toString(), body });
        return choreTickResult({
          item: choresHousehold().items.feed,
          starsAdded: 1,
          starBalance: 13,
        });
      },
    });
    const view = renderHook(() => useChoreTick(), { wrapper });
    act(() => {
      view.result.current.mutate({ jobId: 14, date: '2026-12-13', personId: 3 });
    });
    await waitFor(() => {
      expect(view.result.current.isSuccess).toBe(true);
    });
    expect(seen).toEqual([{ id: '14', query: 'date=2026-12-13', body: { personId: 3 } }]);
  });
});

describe('the chores household', () => {
  it('has three rewards on the wheel and a spin as the last redemption', () => {
    const { shop } = choresHousehold();
    expect(shop.rewards.filter((r) => r.isOnWheel)).toHaveLength(3);
    expect(shop.lastRedemption?.kind).toBe('spin');
  });

  it('has a tie for first, a hidden racer and last week’s winner', () => {
    const { board } = choresHousehold();
    const firsts = board.people.filter((p) => p.place === 1);
    expect(firsts).toHaveLength(2);
    expect(firsts[0]?.starsThisWeek).toBe(firsts[1]?.starsThisWeek);
    expect(board.people.some((p) => p.place === undefined)).toBe(true);
    expect(board.family.lastWeekWinner?.personId).toBe(3);
    expect(board.grabs[0]?.due).toBe('late');
    expect(board.people.some((p) => p.jobs.some((job) => job.handedFrom !== undefined))).toBe(true);
  });
});

describe('the chores fixtures', () => {
  const rows: [string, unknown, string, unknown][] = [
    ['choreTick', choreTick({ stars: 3 }), 'stars', 3],
    ['choreTickInput', choreTickInput({ personId: 2 }), 'personId', 2],
    ['rewardGot', rewardGot({ personId: 3 }), 'personId', 3],
    ['rewardChoice', rewardChoice({ personId: 4 }), 'personId', 4],
    ['starAdjust', starAdjust({ amount: -5 }), 'amount', -5],
  ];

  it.each(rows)('%s takes overrides', (_name, built, path, expected) => {
    expect(built).toHaveProperty(path, expected);
  });
});

describe('the face-step hooks', () => {
  it.each([
    ['useTickChore', () => useTickChore().tick],
    ['useUntickChore', () => useUntickChore().untick],
  ])('%s gives a function and a dialog', (_name, pick) => {
    stubApi(choresStubs());
    const view = renderHook(pick, { wrapper });
    expect(typeof view.result.current).toBe('function');
  });
});
