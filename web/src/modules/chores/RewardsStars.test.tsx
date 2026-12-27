import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { StarAdjust, StarRules } from '@/lib/wire';
import { refuse, renderAdmin } from '@/test/renderUi';
import {
  redemption,
  redemptionList,
  rewardShop,
  shopReward,
  starBank,
  starEntry,
  starLedger,
  starRules,
  without,
} from '@/test/wireFixtures';
import { choresModule } from './module';

interface Refusals {
  rules?: Response | undefined;
  adjust?: Response | undefined;
  refund?: Response | undefined;
}

function serverWith(refusals: Refusals = {}) {
  // A refusal is the server's answer once; the same write sent again goes through.
  const take = (key: keyof Refusals): Response => {
    const refused = refusals[key] ?? new Response(null, { status: 500 });
    refusals[key] = undefined;
    return refused;
  };
  let balance = 12;
  let rules = starRules({ spinCost: 20 });
  let isGivenBack = false;
  const rulesSent: StarRules[] = [];
  const adjusts: StarAdjust[] = [];
  const refunds: string[] = [];
  const api = {
    'GET /rewards': () => rewardShop({ rewards: [shopReward({ id: 1, title: 'Pick the movie' })] }),
    'GET /stars': () => starBank({ balance }),
    'GET /stars/rules': () => rules,
    'PUT /stars/rules': ({ body }: { body: StarRules }) => {
      rulesSent.push(body);
      if (refusals.rules) return take('rules');
      rules = body;
      return body;
    },
    'POST /stars/adjust': ({ body }: { body: StarAdjust }) => {
      adjusts.push(body);
      if (refusals.adjust) return take('adjust');
      balance += body.amount;
      return starEntry({ kind: 'adjust', amount: body.amount, note: body.note });
    },
    'GET /stars/ledger': () =>
      starLedger({
        entries: [
          without(
            starEntry({
              id: 3,
              kind: 'adjust',
              amount: -3,
              source: 'admin',
              note: 'Lost bet',
              at: '2026-12-14T09:00:00Z',
            }),
            'personId',
          ),
          starEntry({ id: 2, kind: 'earn', amount: 2, personId: 1, source: 'chore', note: '' }),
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
          redemption({ id: 8, title: 'Extra screen time', cost: 5, personId: 2, isRefunded: true }),
        ],
      }),
    'POST /rewards/redemptions/{id}/refund': ({
      path: { id = '' },
    }: {
      path: Record<string, string>;
    }) => {
      refunds.push(id);
      if (refusals.refund) return take('refund');
      isGivenBack = true;
      return redemption({ id: Number(id), isRefunded: true });
    },
  };
  return { api, rulesSent, adjusts, refunds };
}

/**
Holds every write until the returned function is called, so a second press lands while the first is still out.
*/
function holdWrites() {
  const real = fetch;
  const gate: { open: () => void; wait: Promise<void> } = {
    open: () => undefined,
    wait: Promise.resolve(),
  };
  gate.wait = new Promise<void>((resolve) => {
    gate.open = resolve;
  });
  vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
    if (init?.method && init.method !== 'GET') await gate.wait;
    return real(input, init);
  });
  return gate.open;
}

async function fillAdjust(way: string, amount: string, note: string) {
  await userEvent.selectOptions(await screen.findByRole('combobox', { name: /What to do/ }), way);
  const stars = screen.getByRole('textbox', { name: /How many stars/ });
  await userEvent.clear(stars);
  await userEvent.type(stars, amount);
  const noteBox = screen.getByRole('textbox', { name: /Note/ });
  await userEvent.clear(noteBox);
  if (note !== '') await userEvent.type(noteBox, note, { delay: null });
}

async function giveBack() {
  await userEvent.click(await screen.findByRole('button', { name: 'Give back Pick the movie' }));
  return screen.findByRole('dialog');
}

describe('Rewards Admin, stars', () => {
  it('shows the bank, the ledger and the choices as sent, with the note in For', async () => {
    renderAdmin(choresModule, 'rewards', { api: serverWith().api });
    expect(await screen.findByText('12 stars in the bank')).toBeVisible();
    const adjusted = await screen.findByRole('row', { name: /Adjusted.*Family.*Lost bet.*-3/ });
    expect(adjusted).not.toHaveTextContent(/admin/);
    const earned = screen.getByRole('row', { name: /Earned.*Alex.*\+2/ });
    expect(earned).not.toHaveTextContent(/chore/);
    expect(await screen.findByRole('button', { name: 'Give back Pick the movie' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Give back Extra screen time' })).toBeNull();
  });

  it('offers a spin cost in steps of 5 from 5 to 200 and saves it with the other rules', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    const cost = await screen.findByRole('combobox', { name: /Stars a spin costs/ });
    const offered = within(cost)
      .getAllByRole('option')
      .map((option) => option.textContent);
    expect(offered).toHaveLength(40);
    expect(offered[0]).toBe('5');
    expect(offered.at(-1)).toBe('200');
    expect(cost).toHaveValue('20');
    await userEvent.selectOptions(cost, '35');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await screen.findByDisplayValue('35');
    expect(server.rulesSent).toEqual([
      { starsPerWeeklyJob: 2, starsPerMonthlyJob: 4, spinCost: 35 },
    ]);
  });

  it.each([
    {
      name: 'adds',
      way: 'Add',
      typed: '5',
      amount: 5,
      button: 'Add 5 stars',
      balance: '17 stars in the bank',
    },
    {
      name: 'takes out',
      way: 'Take out',
      typed: '4',
      amount: -4,
      button: 'Take out 4 stars',
      balance: '8 stars in the bank',
    },
    {
      name: 'adds the most',
      way: 'Add',
      typed: '500',
      amount: 500,
      button: 'Add 500 stars',
      balance: '512 stars in the bank',
    },
    {
      name: 'takes out one',
      way: 'Take out',
      typed: '1',
      amount: -1,
      button: 'Take out 1 star',
      balance: '11 stars in the bank',
    },
  ])('$name stars and shows the bank the server answers with', async (row) => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await fillAdjust(row.way, row.typed, '  Helped with the move ');
    await userEvent.click(screen.getByRole('button', { name: row.button }));
    expect(await screen.findByText(row.balance)).toBeVisible();
    expect(server.adjusts).toEqual([{ amount: row.amount, note: 'Helped with the move' }]);
  });

  it.each([
    { name: 'amount 0', amount: '0', note: 'Oops', say: /How many stars/ },
    { name: 'amount 501', amount: '501', note: 'Oops', say: /How many stars/ },
    { name: 'a note of 201 letters', amount: '3', note: 'n'.repeat(201), say: /200 letters/ },
    { name: 'no note', amount: '3', note: '', say: 'Note is needed' },
  ])('refuses $name on the screen and sends nothing', async ({ amount, note, say }) => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await fillAdjust('Add', amount, note);
    await userEvent.click(screen.getByRole('button', { name: /^Add \d+ stars?$/ }));
    expect(await screen.findByText(say)).toBeVisible();
    expect(server.adjusts).toEqual([]);
  });

  it('sends a note of 200 letters', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await fillAdjust('Add', '3', 'n'.repeat(200));
    await userEvent.click(screen.getByRole('button', { name: 'Add 3 stars' }));
    await screen.findByText('15 stars in the bank');
    expect(server.adjusts).toEqual([{ amount: 3, note: 'n'.repeat(200) }]);
  });

  it('asks who and how many before giving a choice back, and cancel sends nothing', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    const dialog = await giveBack();
    expect(
      within(dialog).getByText('Give 15 stars back to Alex for Pick the movie?'),
    ).toBeVisible();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    expect(server.refunds).toEqual([]);
    expect(screen.getByRole('button', { name: 'Give back Pick the movie' })).toBeVisible();
  });

  it('gives a choice back once confirmed and shows it given back', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    const dialog = await giveBack();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Give back' }));
    await screen.findByRole('row', { name: /Pick the movie.*Given back/ });
    expect(screen.queryByRole('button', { name: 'Give back Pick the movie' })).toBeNull();
    expect(server.refunds).toEqual(['7']);
  });

  it.each([
    {
      name: 'the spin cost',
      send: async () => {
        await userEvent.dblClick(await screen.findByRole('button', { name: 'Save' }));
      },
      count: (server: ReturnType<typeof serverWith>) => server.rulesSent.length,
    },
    {
      name: 'the adjust',
      send: async () => {
        await fillAdjust('Add', '2', 'Twice');
        await userEvent.dblClick(screen.getByRole('button', { name: 'Add 2 stars' }));
      },
      count: (server: ReturnType<typeof serverWith>) => server.adjusts.length,
    },
    {
      name: 'the give back',
      send: async () => {
        const dialog = await giveBack();
        await userEvent.dblClick(within(dialog).getByRole('button', { name: 'Give back' }));
      },
      count: (server: ReturnType<typeof serverWith>) => server.refunds.length,
    },
  ])('sends one write when $name is pressed twice', async ({ send, count }) => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    const release = holdWrites();
    await send();
    release();
    await screen.findByText('Choices');
    await vi.waitFor(() => {
      expect(count(server)).toBe(1);
    });
  });

  it.each([
    {
      name: 'the adjust, when the bank is short',
      refusals: () => ({
        adjust: refuse(409, 'The bank does not hold that many stars.'),
      }),
      act: async () => {
        await fillAdjust('Take out', '40', 'Too many');
        await userEvent.click(screen.getByRole('button', { name: 'Take out 40 stars' }));
      },
      sentence: 'The bank does not hold that many stars.',
      again: async () => {
        await userEvent.click(screen.getByRole('button', { name: 'Take out 40 stars' }));
      },
      calls: (server: ReturnType<typeof serverWith>) => server.adjusts.length,
      sent: '-28 stars in the bank',
      kept: () => {
        expect(screen.getByRole('combobox', { name: /What to do/ })).toHaveValue('take');
        expect(screen.getByRole('textbox', { name: /How many stars/ })).toHaveValue('40');
        expect(screen.getByRole('textbox', { name: /Note/ })).toHaveValue('Too many');
      },
    },
    {
      name: 'the adjust, for a kid or a locked screen',
      refusals: () => ({ adjust: refuse(403, 'This needs a parent.') }),
      act: async () => {
        await fillAdjust('Add', '7', 'Reward');
        await userEvent.click(screen.getByRole('button', { name: 'Add 7 stars' }));
      },
      sentence: 'This needs a parent.',
      again: async () => {
        await userEvent.click(screen.getByRole('button', { name: 'Add 7 stars' }));
      },
      calls: (server: ReturnType<typeof serverWith>) => server.adjusts.length,
      sent: '19 stars in the bank',
      kept: () => {
        expect(screen.getByRole('textbox', { name: /How many stars/ })).toHaveValue('7');
        expect(screen.getByRole('textbox', { name: /Note/ })).toHaveValue('Reward');
      },
    },
    {
      name: 'the spin cost',
      refusals: () => ({ rules: refuse(422, 'That value is not allowed.') }),
      act: async () => {
        await userEvent.selectOptions(
          await screen.findByRole('combobox', { name: /Stars a spin costs/ }),
          '35',
        );
        await userEvent.click(screen.getByRole('button', { name: 'Save' }));
      },
      sentence: 'That value is not allowed.',
      again: async () => {
        await userEvent.click(screen.getByRole('button', { name: 'Save' }));
      },
      calls: (server: ReturnType<typeof serverWith>) => server.rulesSent.length,
      sent: '12 stars in the bank',
      kept: () => {
        expect(screen.getByRole('combobox', { name: /Stars a spin costs/ })).toHaveValue('35');
      },
    },
    {
      name: 'the give back, for a choice already given back',
      refusals: () => ({ refund: refuse(409, 'Those stars were already given back.') }),
      act: async () => {
        const dialog = await giveBack();
        await userEvent.click(within(dialog).getByRole('button', { name: 'Give back' }));
      },
      sentence: 'Those stars were already given back.',
      again: async () => {
        const dialog = await giveBack();
        await userEvent.click(within(dialog).getByRole('button', { name: 'Give back' }));
      },
      calls: (server: ReturnType<typeof serverWith>) => server.refunds.length,
      sent: '12 stars in the bank',
      kept: () => {
        expect(screen.getByRole('button', { name: 'Give back Pick the movie' })).toBeVisible();
      },
    },
  ])('shows the server sentence when $name is refused', async (row) => {
    const server = serverWith(row.refusals());
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await row.act();
    expect(await screen.findByText(row.sentence)).toBeVisible();
    expect(screen.getByText('12 stars in the bank')).toBeVisible();
    row.kept();
    // Sent again, the same write goes through: the first refusal left nothing stuck.
    await row.again();
    await vi.waitFor(() => {
      expect(row.calls(server)).toBe(2);
    });
    await vi.waitFor(() => {
      expect(screen.queryByText(row.sentence)).toBeNull();
    });
    expect(await screen.findByText(row.sent)).toBeVisible();
  });
});
