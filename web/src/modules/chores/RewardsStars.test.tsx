import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { StarAdjust, StarRules } from '@/lib/wire';
import { refuse, renderAdmin } from '@/test/renderUi';
import {
  redemption,
  redemptionList,
  reward,
  rewardShop,
  starBank,
  starEntry,
  starLedger,
  starRules,
} from '@/test/wireFixtures';
import { choresModule } from './module';

interface Options {
  onWrite?: () => Response;
}

function serverWith(options: Options = {}) {
  let balance = 12;
  let rules = starRules({ spinCost: 20 });
  let isGivenBack = false;
  const rulesSent: StarRules[] = [];
  const adjusts: StarAdjust[] = [];
  const refunds: string[] = [];
  const api = {
    'GET /rewards': () => rewardShop({ rewards: [reward({ id: 1, title: 'Pick the movie' })] }),
    'GET /stars': () => starBank({ balance }),
    'GET /stars/rules': () => rules,
    'PUT /stars/rules': ({ body }: { body: StarRules }) => {
      rulesSent.push(body);
      const refused = options.onWrite?.();
      if (refused) return refused;
      rules = body;
      return body;
    },
    'POST /stars/adjust': ({ body }: { body: StarAdjust }) => {
      adjusts.push(body);
      const refused = options.onWrite?.();
      if (refused) return refused;
      balance += body.amount;
      return starEntry({
        kind: 'adjust',
        amount: body.amount,
        note: body.note,
      });
    },
    'GET /stars/ledger': () =>
      starLedger({
        entries: [
          {
            id: 3,
            kind: 'adjust',
            amount: -3,
            source: '',
            note: 'Lost bet',
            at: '2026-12-14T09:00:00Z',
          },
          starEntry({
            id: 2,
            kind: 'earn',
            amount: 2,
            personId: 1,
            source: 'Feed the cat',
          }),
        ],
      }),
    'GET /rewards/redemptions': () =>
      redemptionList({
        redemptions: [
          redemption({
            id: 7,
            title: 'Pick the movie',
            cost: 15,
            personId: 1,
            isRefunded: isGivenBack,
          }),
          redemption({
            id: 8,
            title: 'Extra screen time',
            cost: 5,
            personId: 2,
            isRefunded: true,
          }),
        ],
      }),
    'POST /rewards/redemptions/{id}/refund': ({
      path: { id = '' },
    }: {
      path: Record<string, string>;
    }) => {
      refunds.push(id);
      const refused = options.onWrite?.();
      if (refused) return refused;
      isGivenBack = true;
      return redemption({ id: Number(id), isRefunded: true });
    },
  };
  return { api, rulesSent, adjusts, refunds };
}

describe('Rewards Admin, stars', () => {
  it('shows the bank, the ledger and the choices as sent', async () => {
    renderAdmin(choresModule, 'rewards', { api: serverWith().api });
    expect(await screen.findByText('12 stars in the bank')).toBeVisible();
    expect(
      await screen.findByRole('row', {
        name: /Adjusted.*Family.*Lost bet.*-3/,
      }),
    ).toBeVisible();
    expect(screen.getByRole('row', { name: /Earned.*Alex.*Feed the cat.*\+2/ })).toBeVisible();
    expect(await screen.findByRole('button', { name: 'Give back Pick the movie' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Give back Extra screen time' })).toBeNull();
  });

  it('saves the spin cost with the other rules as the server held them', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    const cost = await screen.findByRole('textbox', {
      name: /Stars a spin costs/,
    });
    expect(cost).toHaveValue('20');
    await userEvent.clear(cost);
    await userEvent.type(cost, '30');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await screen.findByDisplayValue('30');
    expect(server.rulesSent).toEqual([
      { starsPerWeeklyJob: 2, starsPerMonthlyJob: 4, spinCost: 30 },
    ]);
  });

  it.each([
    { name: 'adds', typed: '5', amount: 5, balance: '17 stars in the bank' },
    {
      name: 'takes out',
      typed: '-4',
      amount: -4,
      balance: '8 stars in the bank',
    },
  ])('$name stars with a note and shows the bank the server answers with', async (row) => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    const amount = await screen.findByRole('textbox', {
      name: /Stars to add or take out/,
    });
    await userEvent.clear(amount);
    await userEvent.type(amount, row.typed);
    await userEvent.type(screen.getByRole('textbox', { name: /Note/ }), '  Helped with the move ');
    await userEvent.click(screen.getByRole('button', { name: 'Adjust' }));
    expect(await screen.findByText(row.balance)).toBeVisible();
    expect(server.adjusts).toEqual([{ amount: row.amount, note: 'Helped with the move' }]);
  });

  it('asks for a note before it sends', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Adjust' }));
    expect(await screen.findByText('Note is needed')).toBeVisible();
    expect(server.adjusts).toEqual([]);
  });

  it('gives a choice back and shows it isGivenBack back', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Give back Pick the movie' }));
    await screen.findByRole('row', { name: /Pick the movie.*Given back/ });
    expect(screen.queryByRole('button', { name: 'Give back Pick the movie' })).toBeNull();
    expect(server.refunds).toEqual(['7']);
  });

  it.each([
    { name: 'spin cost', sentence: 'A spin costs a multiple of 5.' },
    { name: 'adjust', sentence: 'The bank cannot go below zero.' },
    { name: 'refund', sentence: 'That was already isGivenBack back.' },
  ])("shows the server's sentence when the $name is refused", async ({ name, sentence }) => {
    const server = serverWith({ onWrite: () => refuse(422, sentence) });
    renderAdmin(choresModule, 'rewards', { api: server.api });
    if (name === 'spin cost') {
      await userEvent.click(await screen.findByRole('button', { name: 'Save' }));
    } else if (name === 'adjust') {
      await userEvent.type(await screen.findByRole('textbox', { name: /Note/ }), 'Oops');
      await userEvent.click(screen.getByRole('button', { name: 'Adjust' }));
    } else {
      await userEvent.click(
        await screen.findByRole('button', {
          name: 'Give back Pick the movie',
        }),
      );
    }
    expect(await screen.findByText(sentence)).toBeVisible();
    expect(screen.getByText('12 stars in the bank')).toBeVisible();
  });
});
