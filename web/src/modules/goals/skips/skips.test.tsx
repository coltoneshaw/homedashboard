import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { GoalDetail, GoalSkipInput } from '@/lib/wire';
import { Page, defineModule } from '@/shared/board';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import { goal, goalDetail, goalSkip, goalTrack, goalYear, goalYearMark } from '@/test/wireFixtures';
import { GoalSheetView } from '../GoalSheetView';
import { goalsModule } from '../module';

const user = userEvent.setup({ delay: null });

type Who = 'parent' | 'kid' | 'wall';

function Sheet() {
  return (
    <Page title="Host">
      <GoalSheetView subject="1" onClose={vi.fn()} />
    </Page>
  );
}
const host = defineModule({
  id: 'sheethost',
  name: 'Host',
  routes: [{ path: '/host', Component: Sheet }],
});

interface Options {
  who: Who;
  skips?: GoalDetail['skips'];
  refusal?: string;
  withYear?: boolean;
}

function show({ who, skips = [], refusal, withYear = false }: Options) {
  const posted: GoalSkipInput[] = [];
  const removed: string[] = [];
  const base = goalDetail({
    ...goal({ id: 1, seriesId: 1 }),
    can: { ...goal().can, canManage: who === 'parent' },
    skips,
  });
  renderModule(host, {
    at: '/host',
    beside: [goalsModule],
    who,
    api: {
      ...goalsStubs(),
      'GET /goal-series': ({ query }) => ({
        goals: [
          withYear && query.get('span') === 'year'
            ? {
                ...base,
                tracks: [
                  goalTrack({
                    year: goalYear({
                      marks: [
                        goalYearMark({ mark: 'done' }),
                        goalYearMark({ from: '2026-12-22', to: '2026-12-22', mark: 'missed' }),
                      ],
                      doneCount: 305,
                      missedCount: 33,
                      skippedCount: 20,
                      awayCount: 1,
                      lostStreak: { count: 5, label: 'A 5 day streak ended' },
                    }),
                  }),
                ],
              }
            : base,
        ],
        isMoreForParents: false,
      }),
      'POST /goal-skips': ({ body }: { body: GoalSkipInput }) => {
        if (refusal !== undefined) return refuse(409, refusal);
        posted.push(body);
        return goalSkip();
      },
      'DELETE /goal-skips/{id}': ({ path }: { path: Record<string, string> }) => {
        removed.push(path['id'] ?? '');
      },
    },
  });
  return { posted, removed };
}

describe('Skips on the goal sheet', () => {
  it.each([
    { who: 'parent', canSkip: true },
    { who: 'wall', canSkip: true },
    { who: 'kid', canSkip: false },
  ] as const)('for a $who, Skip and Remove show: $canSkip', async ({ who, canSkip }) => {
    show({ who, skips: [goalSkip({ id: 5 }), goalSkip({ id: 6, kind: 'paused', reason: '' })] });
    expect(await screen.findByText('Skipped Dec 21 to 27')).toBeVisible();
    expect(screen.getByText('Paused Dec 21 to 27')).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: /^Skip this/ }) !== null).toBe(canSkip);
    });
    // A gap Goals left is nobody's to remove: only the one skip has Remove.
    expect(screen.queryAllByRole('button', { name: 'Remove' })).toHaveLength(canSkip ? 1 : 0);
  });

  it('shows a reason only where the server sent one', async () => {
    show({ who: 'kid', skips: [goalSkip({ reason: '' })] });
    expect(await screen.findByText('Skipped Dec 21 to 27')).toBeVisible();
    expect(screen.queryByText('We were away')).toBeNull();
  });

  it('shows the reason a parent was sent', async () => {
    show({ who: 'parent', skips: [goalSkip()] });
    expect(await screen.findByText('We were away')).toBeVisible();
  });

  it('skips this window with a reason', async () => {
    const at = show({ who: 'parent' });
    await user.click(await screen.findByRole('button', { name: /^Skip this/ }));
    const form = await screen.findByRole('dialog', { name: /^Skip this/ });
    await user.type(within(form).getByRole('textbox', { name: 'Reason' }), 'A trip');
    await user.click(within(form).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(at.posted).toHaveLength(1);
    });
    expect(at.posted[0]).toMatchObject({ goalId: 1, reason: 'A trip' });
    await waitFor(() => {
      expect(at.posted[0]?.on).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    });
  });

  it.each([
    'That window is over.',
    'That window is skipped already.',
    'There is no window to skip.',
  ])('says why it cannot skip: %s', async (sentence) => {
    show({ who: 'parent', refusal: sentence });
    await user.click(await screen.findByRole('button', { name: /^Skip this/ }));
    const form = await screen.findByRole('dialog', { name: /^Skip this/ });
    await user.click(within(form).getByRole('button', { name: 'Save' }));
    expect(await within(form).findByText(sentence)).toBeVisible();
  });

  it('removes a skip', async () => {
    const at = show({ who: 'parent', skips: [goalSkip({ id: 5 })] });
    await user.click(await screen.findByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(at.removed).toEqual(['5']);
    });
  });
});

describe('The year on the goal sheet', () => {
  it('draws the year with its counts and the streak it lost', async () => {
    show({ who: 'parent', withYear: true });
    expect(await screen.findByText('This year')).toBeVisible();
    expect(screen.getByText('305')).toBeVisible();
    expect(screen.getByText('21')).toBeVisible();
    expect(screen.getByText('A 5 day streak ended')).toBeVisible();
  });

  it('says nothing about a year the server sent none for', async () => {
    show({ who: 'parent' });
    await screen.findByText('About this goal');
    expect(screen.queryByText('This year')).toBeNull();
  });
});
