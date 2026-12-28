import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { GoalDetail, GoalSkipInput } from '@/lib/wire';
import { Page, defineModule } from '@/shared/board';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import {
  goal,
  goalDetail,
  goalLostStreak,
  goalSeriesList,
  goalSkip,
  goalTrack,
  goalYear,
  goalYearMark,
  moduleEntry,
  moduleList,
} from '@/test/wireFixtures';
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
/**
Chores' Travel page, the one the year links to. A test never imports another module.
*/
const travelPage = defineModule({
  id: 'chores',
  name: 'Chores',
  routes: [{ path: '/chores/travel', Component: () => null }],
});

interface Options {
  who: Who;
  skips?: GoalDetail['skips'];
  refusal?: string;
  withYear?: boolean;
  owners?: number[];
  tracking?: 'each' | 'shared';
  travel?: boolean;
  removal?: { status: number; sentence: string };
  away?: number;
  isEnded?: boolean;
}

function show({
  who,
  skips = [],
  refusal,
  withYear = false,
  owners = [1],
  tracking = 'each',
  travel = false,
  removal,
  away = 1,
  isEnded = false,
}: Options) {
  const posted: GoalSkipInput[] = [];
  const pins: (string | null)[] = [];
  const removed: string[] = [];
  const base = goalDetail({
    ...goal({
      id: 1,
      seriesId: 1,
      period: 'week',
      ownerIds: owners,
      tracking,
      ...(isEnded && { endedOn: '2026-12-20' }),
    }),
    can: { ...goal().can, canManage: who === 'parent', canSkip: !isEnded },
    skips,
  });
  const year = goalYear({
    marks: [
      goalYearMark({ mark: 'done' }),
      goalYearMark({ from: '2026-12-22', to: '2026-12-22', mark: 'missed' }),
    ],
    doneCount: 305,
    missedCount: 33,
    skippedCount: 20,
    awayCount: away,
    lostStreak: goalLostStreak({ count: 5, label: 'A 5 day streak ended' }),
  });
  renderModule(host, {
    at: '/host',
    beside: [goalsModule, travelPage],
    who,
    api: {
      ...goalsStubs(),
      'GET /modules': () =>
        moduleList({
          widgets: [],
          modules: [moduleEntry({ about: 'Chores.', pages: travel ? ['/chores/travel'] : [] })],
        }),
      'GET /goal-series': ({ query }) =>
        goalSeriesList({
          goals: [
            withYear && query.get('span') === 'year'
              ? {
                  ...base,
                  tracks: [goalTrack({ year })],
                }
              : base,
          ],
        }),
      'POST /goal-skips': ({ headers, body }: { headers: Headers; body: GoalSkipInput }) => {
        const pin = headers.get('X-Parent-Pin');
        pins.push(pin);
        // A bare wall is asked for a parent's PIN, as the server does.
        if (who !== 'parent' && pin === null) {
          return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
        }
        if (refusal !== undefined) return refuse(409, refusal);
        posted.push(body);
        return goalSkip();
      },
      'DELETE /goal-skips/{id}': ({ path }: { path: Record<string, string> }) => {
        if (removal) return refuse(removal.status, removal.sentence);
        removed.push(path['id'] ?? '');
        return undefined;
      },
    },
  });
  return { posted, removed, pins };
}

describe('Skips on the goal sheet', () => {
  it.each([
    { who: 'parent', canSkip: true },
    { who: 'wall', canSkip: true },
    { who: 'kid', canSkip: false },
  ] as const)('for a $who, Skip and Remove show: $canSkip', async ({ who, canSkip }) => {
    show({
      who,
      skips: [
        goalSkip({ id: 5, fromOn: '2026-12-07', toOn: '2026-12-13' }),
        goalSkip({ id: 6, kind: 'paused', reason: '', fromOn: '2026-11-30', toOn: '2026-12-06' }),
      ],
    });
    expect(await screen.findByText('Skipped Dec 7 to 13')).toBeVisible();
    expect(screen.getByText('Paused Nov 30 to Dec 6')).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: /^Skip (this|today)/ }) !== null).toBe(canSkip);
    });
    // A gap Goals left is nobody's to remove: only the one skip has Remove.
    expect(screen.queryAllByRole('button', { name: 'Remove' })).toHaveLength(canSkip ? 1 : 0);
  });

  // An ended goal: the server says it cannot be skipped. With no skips
  // the box is not drawn; with some it lists them and offers no Skip.
  it.each([
    { name: 'no skips', skips: [], isBox: false },
    {
      name: 'a skip',
      skips: [goalSkip({ id: 5, fromOn: '2026-12-07', toOn: '2026-12-13' })],
      isBox: true,
    },
  ])('offers no Skip on an ended goal, with $name', async ({ skips, isBox }) => {
    show({ who: 'parent', skips, isEnded: true });
    expect(await screen.findByRole('button', { name: 'Edit this goal' })).toBeVisible();
    expect(screen.queryByRole('button', { name: /^Skip (this|today)/ })).toBeNull();
    expect(screen.queryByText('Skips') !== null).toBe(isBox);
  });

  // A live goal at a bare wall keeps Skip: it asks for a parent's PIN and sends it again.
  it('at a bare wall, Skip on a live goal asks for a PIN', async () => {
    const at = show({ who: 'wall' });
    await user.click(await screen.findByRole('button', { name: /^Skip (this|today)/ }));
    const form = await screen.findByRole('dialog', { name: /^Skip (this|today)/ });
    await user.click(within(form).getByRole('button', { name: 'Save' }));
    const pad = await screen.findByRole('dialog', { name: "A parent's PIN" });
    for (const digit of '4821') await user.click(within(pad).getByRole('button', { name: digit }));
    await user.click(within(pad).getByRole('button', { name: 'OK' }));
    await waitFor(() => {
      expect(at.pins).toEqual([null, '4821']);
    });
    expect(at.posted).toHaveLength(1);
  });

  it('shows a reason only where the server sent one', async () => {
    show({ who: 'kid', skips: [goalSkip({ reason: '' })] });
    expect(await screen.findByText('Skipping Dec 21 to 27')).toBeVisible();
    expect(screen.queryByText('We were away')).toBeNull();
  });

  it('reads a skip still running in the present', async () => {
    show({ who: 'parent', skips: [goalSkip({ fromOn: '2026-12-14', toOn: '2026-12-20' })] });
    expect(await screen.findByText('Skipping this week')).toBeVisible();
  });

  it('does not offer to skip a window that is skipped already', async () => {
    show({ who: 'parent', skips: [goalSkip({ fromOn: '2026-12-14', toOn: '2026-12-20' })] });
    expect(await screen.findByText('Skipping this week')).toBeVisible();
    expect(screen.queryByRole('button', { name: /^Skip (this|today)/ })).toBeNull();
  });

  it('shows the reason a parent was sent', async () => {
    show({ who: 'parent', skips: [goalSkip()] });
    expect(await screen.findByText('We were away')).toBeVisible();
  });

  it('skips this window with a reason', async () => {
    const at = show({ who: 'parent' });
    await user.click(await screen.findByRole('button', { name: /^Skip (this|today)/ }));
    const form = await screen.findByRole('dialog', { name: /^Skip (this|today)/ });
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
    {
      name: 'offers each owner and Everyone, and sends none for Everyone',
      skips: [],
      choose: 'Everyone',
      options: ['Everyone', 'Alex', 'Jo'],
      sent: undefined,
    },
    {
      name: 'sends the owner chosen',
      skips: [],
      choose: 'Jo',
      options: ['Everyone', 'Alex', 'Jo'],
      sent: 2,
    },
    {
      name: 'drops Everyone and the owner skipped, and sends the one left',
      skips: [goalSkip({ fromOn: '2026-12-14', toOn: '2026-12-20', personId: 1 })],
      choose: undefined,
      options: ['Jo'],
      sent: 2,
    },
  ])('for a goal with a number each, $name', async ({ skips, choose, options, sent }) => {
    const at = show({ who: 'parent', owners: [1, 2], skips });
    await user.click(await screen.findByRole('button', { name: /^Skip (this|today)/ }));
    const form = await screen.findByRole('dialog', { name: /^Skip (this|today)/ });
    const picker = within(form).getByRole('combobox', { name: 'For' });
    expect(
      within(picker)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(options);
    if (choose !== undefined) await user.selectOptions(picker, choose);
    await user.click(within(form).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(at.posted).toHaveLength(1);
    });
    expect(at.posted[0]?.personId).toBe(sent);
  });

  it('offers no For to a goal with one number for all', async () => {
    show({ who: 'parent', owners: [1, 2], tracking: 'shared' });
    await user.click(await screen.findByRole('button', { name: /^Skip (this|today)/ }));
    const form = await screen.findByRole('dialog', { name: /^Skip (this|today)/ });
    expect(within(form).queryByRole('combobox', { name: 'For' })).toBeNull();
  });

  it.each([
    'That window is over.',
    'That window is skipped already.',
    'There is no window to skip.',
  ])('says why it cannot skip: %s', async (sentence) => {
    show({ who: 'parent', refusal: sentence });
    await user.click(await screen.findByRole('button', { name: /^Skip (this|today)/ }));
    const form = await screen.findByRole('dialog', { name: /^Skip (this|today)/ });
    await user.click(within(form).getByRole('button', { name: 'Save' }));
    expect(await within(form).findByText(sentence)).toBeVisible();
  });

  it.each([
    { status: 403, sentence: 'Only a parent can remove a skip.' },
    { status: 409, sentence: 'That skip is over.' },
  ])('keeps a skip the server will not remove: $status', async ({ status, sentence }) => {
    const at = show({
      who: 'parent',
      skips: [goalSkip({ id: 5, fromOn: '2026-12-07', toOn: '2026-12-13' })],
      removal: { status, sentence },
    });
    await user.click(await screen.findByRole('button', { name: 'Remove' }));
    expect(await screen.findByText(sentence)).toBeVisible();
    expect(screen.getByText('Skipped Dec 7 to 13')).toBeVisible();
    expect(at.removed).toEqual([]);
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

  it.each([
    {
      name: 'links Travel when the page is listed and there was time away',
      travel: true,
      away: 2,
      shown: true,
    },
    { name: 'leaves Travel out when the page is not listed', travel: false, away: 2, shown: false },
    { name: 'leaves Travel out when there was no time away', travel: true, away: 0, shown: false },
  ])('$name', async ({ travel, away, shown }) => {
    show({ who: 'parent', withYear: true, travel, away });
    await screen.findByText('This year');
    await waitFor(() => {
      expect(screen.queryByRole('link', { name: 'Travel' }) !== null).toBe(shown);
    });
  });

  it('says how the year went to a screen reader', async () => {
    show({ who: 'parent', withYear: true });
    expect(
      await screen.findByRole('img', { name: '305 done, 33 missed, 21 skipped or away' }),
    ).toBeVisible();
  });

  it('says nothing about a year the server sent none for', async () => {
    show({ who: 'parent' });
    await screen.findByText('About this goal');
    expect(screen.queryByText('This year')).toBeNull();
  });
});
