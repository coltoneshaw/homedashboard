import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { RewardShop } from '@/lib/wire';
import { BoardPage, defineModule } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import type { Stubs } from '@/test/stubApi';
import { redemption, redemptionResult, rewardShop, session, shopReward } from '@/test/wireFixtures';
import { choresModule } from '../module';

// The seed family: Alex (1) and Jo (2) are parents, Fi (3) and Wren (4) kids.
// The server's clock stands at 10:05 on Monday, December 14, in Chicago.
const NOW = '2026-12-14T16:05:00Z';
const AGO = {
  1: '2026-12-14T16:04:00Z',
  2: '2026-12-14T16:03:00Z',
  6: '2026-12-14T15:59:00Z',
  60: '2026-12-14T15:05:00Z',
  day: '2026-12-13T16:05:00Z',
} as const;
const IN_FOUR_MINUTES = '2026-12-14T16:09:00Z';
// What the server says of a buy this reader may still take back from this screen.
const undoable = { canUndo: true, undoUntil: IN_FOUR_MINUTES };

function show(size: TileSize, api: Stubs = {}, who: 'parent' | 'kid' | 'wall' = 'parent') {
  function Harness() {
    return (
      <BoardPage
        board="tilehost"
        title="Host"
        defaults={[{ id: 'chores.rewards', widget: 'chores.rewards', size }]}
      />
    );
  }
  const host = defineModule({
    id: 'tilehost',
    name: 'Host',
    routes: [{ path: '/host', Component: Harness }],
  });
  return renderModule(host, {
    at: '/host',
    beside: [choresModule],
    api: { ...choresStubs(), ...api },
    who,
  });
}

const { shop } = choresHousehold();

/**
A shop where the bank covers what `starsToGo` says, whatever the balance: the
tile must read the server's count and never work its own out.
*/
function shopOf(overrides: Partial<RewardShop>): () => RewardShop {
  return () => rewardShop({ ...shop, ...overrides });
}

/*
jsdom has no layout: the rewards list gets room for two rows (40 each) and
the "+N more" line (24) under them, the way a short tile on a fitted board
would. Nothing else on the page is measured.
*/
function isRewardsList(element: Element) {
  return (
    element.getAttribute('role') === 'list' && element.getAttribute('aria-label') === 'Rewards'
  );
}

function hasLineAfter(element: Element) {
  return element.nextElementSibling?.hasAttribute('data-more') === true;
}

function rewardsRoom(element: Element) {
  return hasLineAfter(element) ? 80 : 112;
}

function shortRewards() {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    if (isRewardsList(this)) return rewardsRoom(this);
    return this.querySelector(':scope > [role="list"][aria-label="Rewards"]') ? 112 : 0;
  });
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const parent = this.parentElement;
    if (parent && isRewardsList(parent)) {
      const place = [...parent.children].indexOf(this);
      return { top: place * 40, bottom: place * 40 + 40, height: 40 } as DOMRect;
    }
    if (this.dataset['more'] !== undefined && this.previousElementSibling) {
      const top = rewardsRoom(this.previousElementSibling) + 8;
      return { top, bottom: top + 24, height: 24 } as DOMRect;
    }
    const height = isRewardsList(this) ? rewardsRoom(this) : 112;
    return { top: 0, bottom: height, height } as DOMRect;
  });
}

describe('RewardsTile', () => {
  it.each([
    {
      size: '1x1' as const,
      seen: ['3 of 5', 'you can get now', 'Saving for', 'A new book, 15 ★', '3 more ★'],
      unseen: ['Pick the film'],
    },
    {
      size: '2x1' as const,
      seen: ['Pick the film', 'Stay up late', 'Spin the wheel', '3 more ★', '8 more ★'],
      unseen: ['Never got yet'],
    },
    {
      size: '2x2' as const,
      seen: [
        'Last got yesterday, Fi chose',
        'Never got yet',
        '3 more stars to go',
        '8 more stars to go',
        'Spin the wheel, by Fi',
        'Won Pick the dinner.',
      ],
      unseen: [],
    },
  ])('draws the shop at $size', async ({ size, seen, unseen }) => {
    show(size);
    const [first] = await screen.findAllByText(String(seen[0]));
    expect(first).toBeVisible();
    for (const text of seen) expect(screen.getAllByText(text)[0]).toBeVisible();
    // The bank tile says the balance; the shop does not say it again.
    expect(screen.queryByText(/to spend$/)).toBeNull();
    for (const text of unseen) expect(screen.queryByText(text)).toBeNull();
  });

  it.each([
    {
      name: 'a reward the server says is covered can be got, whatever the balance',
      balance: 0,
      starsToGo: 0,
      button: true,
      words: undefined,
    },
    {
      name: 'a reward the server says is short says so, whatever the balance',
      balance: 500,
      starsToGo: 5,
      button: false,
      words: '5 more ★',
    },
  ])('$name', async ({ balance, starsToGo, button, words }) => {
    show('2x1', {
      'GET /rewards': shopOf({
        balance,
        rewards: [shopReward({ id: 1, title: 'Pick the film', cost: 10, starsToGo })],
      }),
    });
    expect(await screen.findByText('Pick the film')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Get it: Pick the film' }) !== null).toBe(button);
    if (words) expect(screen.getByText(words)).toBeVisible();
  });

  it('says so when there is nothing to buy', async () => {
    show('2x1', { 'GET /rewards': () => rewardShop({ rewards: [] }) });
    expect(await screen.findByText('No rewards yet')).toBeVisible();
  });

  it.each([
    { who: 'parent' as const, pick: undefined, forWhom: 'For Alex.', body: {} },
    { who: 'kid' as const, pick: undefined, forWhom: 'For Fi.', body: {} },
    { who: 'wall' as const, pick: 'Jo', forWhom: 'For Jo.', body: { personId: 2 } },
  ])(
    'asks once with the amount and sends one buy, for $who',
    async ({ who, pick, forWhom, body }) => {
      const sent: unknown[] = [];
      show(
        '2x1',
        {
          'POST /rewards/{id}/buy': ({ path, body: given }) => {
            sent.push({ id: path['id'], body: given });
            return redemptionResult();
          },
        },
        who,
      );
      await userEvent.click(await screen.findByRole('button', { name: 'Get it: Pick the film' }));
      if (pick) {
        const faces = await screen.findByRole('dialog', { name: 'Who is it?' });
        await userEvent.click(within(faces).getByRole('button', { name: new RegExp(pick) }));
      }
      const ask = await screen.findByRole('dialog', { name: 'Spend 10 stars on Pick the film?' });
      expect(within(ask).getByText(forWhom)).toBeVisible();
      const yes = within(ask).getByRole('button', { name: 'Get it' });
      await userEvent.dblClick(yes);
      await waitFor(() => {
        expect(screen.queryByRole('dialog', { name: /Spend/ })).toBeNull();
      });
      expect(sent).toEqual([{ id: '1', body }]);
    },
  );

  it('sends nothing when the question is put away', async () => {
    const sent: unknown[] = [];
    show('2x1', {
      'POST /rewards/{id}/buy': () => {
        sent.push(1);
        return redemptionResult();
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Get it: Pick the film' }));
    const ask = await screen.findByRole('dialog', { name: /Spend/ });
    await userEvent.click(within(ask).getByRole('button', { name: 'Cancel' }));
    expect(sent).toEqual([]);
  });

  it('keeps the question open with the server refusal in view', async () => {
    show('2x1', {
      'POST /rewards/{id}/buy': () => refuse(409, 'The bank does not hold that many stars.'),
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Get it: Pick the film' }));
    const ask = await screen.findByRole('dialog', { name: /Spend/ });
    await userEvent.click(within(ask).getByRole('button', { name: 'Get it' }));
    expect(await within(ask).findByText('The bank does not hold that many stars.')).toBeVisible();
  });

  it('shows what was bought and by whom from the shop read again after the buy', async () => {
    let isBought = false;
    show('2x1', {
      'GET /rewards': () =>
        rewardShop({
          ...shop,
          balance: isBought ? 2 : 12,
          lastRedemption: redemption(
            isBought
              ? {
                  id: 9,
                  title: 'Pick the film',
                  personId: 1,
                  at: NOW,
                  canUndo: true,
                  undoUntil: null,
                }
              : { at: AGO.day },
          ),
        }),
      'POST /rewards/{id}/buy': () => {
        isBought = true;
        return redemptionResult();
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Get it: Pick the film' }));
    expect(screen.queryByText('Bought today')).toBeNull();
    const ask = await screen.findByRole('dialog', { name: /Spend/ });
    await userEvent.click(within(ask).getByRole('button', { name: 'Get it' }));
    expect(await screen.findByText('Bought today')).toBeVisible();
    expect(screen.getByText('Pick the film, by Alex')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Undo' })).toBeVisible();
  });

  it('takes back a buy made at the bare wall, on that screen, when the server says it may', async () => {
    let isBought = false;
    const undone: unknown[] = [];
    show(
      '2x1',
      {
        'GET /rewards': () =>
          rewardShop({
            ...shop,
            ...(isBought && {
              lastRedemption: redemption({
                id: 9,
                title: 'Pick the film',
                personId: 3,
                at: NOW,
                ...undoable,
              }),
            }),
          }),
        'POST /rewards/{id}/buy': () => {
          isBought = true;
          return redemptionResult();
        },
        'DELETE /rewards/redemptions/{id}': ({ path }) => {
          undone.push(path['id']);
          return redemption({ id: 9, isRefunded: true });
        },
      },
      'wall',
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Get it: Pick the film' }));
    const faces = await screen.findByRole('dialog', { name: 'Who is it?' });
    await userEvent.click(within(faces).getByRole('button', { name: /Fi/ }));
    const ask = await screen.findByRole('dialog', { name: /Spend/ });
    await userEvent.click(within(ask).getByRole('button', { name: 'Get it' }));
    expect(await screen.findByText('Pick the film, by Fi')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Undo' }));
    await waitFor(() => {
      expect(undone).toEqual(['9']);
    });
  });

  // The screen draws Undo from the server's canUndo alone: who is here does not decide it.
  it.each([
    {
      name: 'the chooser, while the server allows it',
      who: 'kid' as const,
      last: redemption({ personId: 3, at: AGO[1], ...undoable }),
      undo: true,
    },
    {
      name: 'a parent, with no end time',
      who: 'parent' as const,
      last: redemption({ personId: 3, at: AGO.day, canUndo: true, undoUntil: null }),
      undo: true,
    },
    {
      name: 'the bare wall on its own buy',
      who: 'wall' as const,
      last: redemption({ at: AGO[1], ...undoable }),
      undo: true,
    },
    {
      name: 'a kid named in a wall buy, signed in elsewhere',
      who: 'kid' as const,
      last: redemption({ personId: 3, at: AGO[1], canUndo: false, undoUntil: null }),
      undo: false,
    },
    {
      name: 'once the time the server gave has passed',
      who: 'kid' as const,
      last: redemption({ personId: 3, at: AGO[6], canUndo: true, undoUntil: AGO[1] }),
      undo: false,
    },
    {
      name: 'a spin, never',
      who: 'parent' as const,
      last: redemption({ kind: 'spin', personId: 3, at: AGO[1], canUndo: false, undoUntil: null }),
      undo: false,
    },
  ])('offers Undo or not: $name', async ({ who, last, undo }) => {
    show('2x2', { 'GET /rewards': shopOf({ lastRedemption: last }) }, who);
    expect(await screen.findByText(/^(Bought|Spun) /)).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Undo' }) !== null).toBe(undo);
  });

  it('says a choice was given back, with no Undo', async () => {
    show('2x2', {
      'GET /rewards': shopOf({ lastRedemption: redemption({ isRefunded: true }) }),
    });
    expect(await screen.findByText('Given back: Pick the film')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Undo' })).toBeNull();
  });

  it.each([
    {
      name: 'takes the buy back',
      answer: () => redemption({ isRefunded: true }),
      words: undefined,
    },
    {
      name: 'shows the server refusal of a late tap',
      answer: () => refuse(409, 'Only a parent can give this back now.'),
      words: 'Only a parent can give this back now.',
    },
  ])('Undo $name with one write', async ({ answer, words }) => {
    const sent: unknown[] = [];
    show(
      '2x2',
      {
        'GET /rewards': shopOf({
          lastRedemption: redemption({ id: 7, personId: 3, at: AGO[1], ...undoable }),
        }),
        'DELETE /rewards/redemptions/{id}': ({ path }) => {
          sent.push(path['id']);
          return answer();
        },
      },
      'kid',
    );
    await userEvent.dblClick(await screen.findByRole('button', { name: 'Undo' }));
    await waitFor(() => {
      expect(sent).toEqual(['7']);
    });
    if (words) expect(await screen.findByText(words)).toBeVisible();
  });

  it('stops offering Undo when the parent signs out and the shop is read again', async () => {
    let isParentHere = true;
    show(
      '2x2',
      {
        'GET /session': () =>
          session(
            isParentHere
              ? { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }
              : { kind: 'device', canAdmin: false },
          ),
        'DELETE /session/pin': () => {
          isParentHere = false;
          return new Response(null, { status: 204 });
        },
        'GET /rewards': () =>
          shopOf({
            lastRedemption: redemption({
              id: 7,
              personId: 3,
              at: AGO[60],
              canUndo: isParentHere,
              undoUntil: null,
            }),
          })(),
      },
      'parent',
    );
    expect(await screen.findByRole('button', { name: 'Undo' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Done' }));
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Undo' })).toBeNull();
    });
    expect(screen.getByText('Pick the film, by Fi')).toBeVisible();
  });

  it("takes a buy back on a locked screen once a parent's PIN is given", async () => {
    let isParentHere = false;
    let isBack = false;
    const sent: string[] = [];
    show(
      '2x2',
      {
        'GET /session': () =>
          session({
            isLocked: true,
            ...(isParentHere && { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
          }),
        'POST /session/pin': () => {
          isParentHere = true;
          return session({
            isLocked: true,
            kind: 'pin',
            canAdmin: true,
            personId: 1,
            role: 'parent',
          });
        },
        'GET /rewards': () =>
          shopOf({
            lastRedemption: redemption({ id: 7, at: AGO[1], isRefunded: isBack, ...undoable }),
          })(),
        'DELETE /rewards/redemptions/{id}': ({ path }) => {
          sent.push(path['id'] ?? '');
          if (!isParentHere) return refuse(423, "This screen is locked. It needs a parent's PIN.");
          isBack = true;
          return redemption({ id: 7, isRefunded: true });
        },
      },
      'wall',
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Undo' }));
    const pad = within(await screen.findByRole('dialog'));
    for (const digit of '1234')
      await userEvent.click(await pad.findByRole('button', { name: digit }));
    await userEvent.click(await pad.findByRole('button', { name: 'OK' }));
    expect(await screen.findByText('Given back: Pick the film')).toBeVisible();
    expect(sent).toEqual(['7', '7']);
  });
});

async function openWheel(api: Stubs, who: 'parent' | 'wall' = 'parent') {
  show('2x1', api, who);
  await userEvent.click(await screen.findByRole('button', { name: 'Get it: Spin the wheel' }));
  return screen.findByRole('img', { name: /Reward wheel/ });
}

describe('WheelSheet', () => {
  it.each([
    { who: 'parent' as const, pick: undefined, forWhom: 'For Alex.', body: {} },
    { who: 'wall' as const, pick: 'Fi', forWhom: 'For Fi.', body: { personId: 3 } },
  ])(
    'spins on the server after asking once, and shows what was won, for $who',
    async ({ who, pick, forWhom, body }) => {
      const sent: unknown[] = [];
      let isSpun = false;
      await openWheel(
        {
          'GET /rewards': () =>
            rewardShop({
              ...shop,
              starsToSpin: 0,
              balance: isSpun ? 0 : 20,
              ...(isSpun && {
                lastRedemption: redemption({
                  id: 5,
                  kind: 'spin',
                  title: 'Stay up late',
                  personId: 1,
                  at: NOW,
                }),
              }),
            }),
          'POST /rewards/spin': ({ body }) => {
            sent.push(body);
            isSpun = true;
            return redemptionResult({
              redemption: redemption({ id: 5, kind: 'spin', rewardId: 2 }),
            });
          },
        },
        who,
      );
      expect(
        screen.getByRole('img', {
          name: /Reward wheel: Stay up late, Pick the dinner, A new book/,
        }),
      ).toBeVisible();
      expect(screen.getByText('20 ★ a spin, 20 ★ to spend')).toBeVisible();
      await userEvent.click(screen.getByRole('button', { name: 'Spin the wheel' }));
      if (pick) {
        const faces = await screen.findByRole('dialog', { name: 'Who is it?' });
        await userEvent.click(within(faces).getByRole('button', { name: new RegExp(pick) }));
      }
      const ask = await screen.findByRole('dialog', { name: 'Spend 20 stars on a spin?' });
      expect(within(ask).getByText(forWhom)).toBeVisible();
      await userEvent.dblClick(within(ask).getByRole('button', { name: 'Spin' }));
      // The prize waits for the wheel to come to rest.
      expect(await screen.findByText('20 ★ a spin, 0 ★ to spend')).toBeVisible();
      const sheet = screen.getByRole('dialog', { name: 'Spin the wheel' });
      expect(within(sheet).queryByText('Won Stay up late.')).toBeNull();
      fireEvent.transitionEnd(within(sheet).getByRole('img', { name: /Reward wheel/ }));
      expect(await within(sheet).findByText('Won Stay up late.')).toBeVisible();
      expect(sent).toEqual([body]);
      expect(screen.queryByRole('button', { name: 'Undo' })).toBeNull();
    },
  );

  it('has no Spin button while the bank is short, and says by how much', async () => {
    show('2x1', { 'GET /rewards': shopOf({ starsToSpin: 8 }) });
    expect(await screen.findByText('8 more ★')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Get it: Spin the wheel' })).toBeNull();
  });

  it('shows the server refusal of a spin', async () => {
    await openWheel({
      'GET /rewards': shopOf({ starsToSpin: 0 }),
      'POST /rewards/spin': () => refuse(409, 'Nothing is on the wheel yet.'),
    });
    await userEvent.click(screen.getByRole('button', { name: 'Spin the wheel' }));
    const ask = await screen.findByRole('dialog', { name: /a spin/ });
    await userEvent.click(within(ask).getByRole('button', { name: 'Spin' }));
    expect(await within(ask).findByText('Nothing is on the wheel yet.')).toBeVisible();
  });

  it('offers no spin when nothing is on the wheel', async () => {
    show('2x1', {
      'GET /rewards': shopOf({
        rewards: [shopReward({ id: 1, title: 'Pick the film', isOnWheel: false })],
      }),
    });
    expect(await screen.findByText('Pick the film')).toBeVisible();
    expect(screen.queryByText('Spin the wheel')).toBeNull();
  });

  describe('made short on purpose', () => {
    afterEach(() => {
      vi.restoreAllMocks();
    });

    it('shows whole offers, then a line that opens every offer', async () => {
      shortRewards();
      const rewards = ['Pick the film', 'Stay up late', 'A day out', 'Ice cream trip'];
      show('2x1', {
        'GET /rewards': shopOf({
          rewards: rewards.map((title, at) =>
            shopReward({ id: at + 1, title, isOnWheel: false, starsToGo: 3 }),
          ),
        }),
      });
      const list = await screen.findByRole('list', { name: 'Rewards' });
      await waitFor(() => {
        expect(within(list).getAllByRole('listitem')).toHaveLength(2);
      });
      expect(within(list).getByText('Pick the film')).toBeVisible();
      expect(within(list).queryByText('A day out')).toBeNull();
      await userEvent.click(screen.getByRole('button', { name: 'Show all 4 rewards' }));
      const all = await screen.findByRole('dialog', { name: 'What stars can buy' });
      for (const title of rewards) expect(within(all).getByText(title)).toBeVisible();
    });
  });
});
