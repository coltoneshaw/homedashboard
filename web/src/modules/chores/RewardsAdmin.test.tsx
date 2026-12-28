import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { RewardInput } from '@/lib/wire';
import { refuse, renderAdmin } from '@/test/renderUi';
import { reward, rewardShop, shopReward, starEntry, starLedger } from '@/test/wireFixtures';
import { choresModule } from './module';

interface Options {
  onWrite?: () => Response;
}

function shop() {
  return rewardShop({
    rewards: [
      shopReward({ id: 1, title: 'Pick the movie', cost: 15, isOnWheel: true, sortOrder: 1 }),
      shopReward({ id: 2, title: 'Ice cream trip', detail: 'Any flavor', cost: 40, sortOrder: 2 }),
    ],
  });
}

function serverWith(options: Options = {}) {
  const added: RewardInput[] = [];
  const changed: { id: string; body: RewardInput }[] = [];
  const removed: string[] = [];
  const ordered: number[][] = [];
  const api = {
    'GET /rewards': shop,
    'POST /rewards': ({ body }: { body: RewardInput }) => {
      added.push(body);
      return options.onWrite?.() ?? reward({ id: 3, ...body });
    },
    'PUT /rewards/order': ({ body }: { body: { ids: number[] } }) => {
      ordered.push(body.ids);
      return options.onWrite?.() ?? { rewards: shop().rewards };
    },
    'PUT /rewards/{id}': ({
      path: { id = '' },
      body,
    }: {
      path: Record<string, string>;
      body: RewardInput;
    }) => {
      changed.push({ id, body });
      return options.onWrite?.() ?? reward({ id: Number(id), ...body });
    },
    'DELETE /rewards/{id}': ({ path: { id = '' } }: { path: Record<string, string> }) => {
      removed.push(id);
      return options.onWrite?.();
    },
  };
  return { api, added, changed, removed, ordered };
}

function sent(server: ReturnType<typeof serverWith>) {
  return (
    server.added.length + server.changed.length + server.removed.length + server.ordered.length
  );
}

/**
Holds every write until `release` is called, so a second press lands while the first is still out.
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

describe('RewardsAdmin', () => {
  it('lists the rewards as sent', async () => {
    renderAdmin(choresModule, 'rewards', { api: serverWith().api });
    expect(
      await screen.findByRole('row', { name: /Pick the movie.*15.*On the wheel/ }),
    ).toBeVisible();
    expect(
      screen.getByRole('row', { name: /Ice cream trip.*Any flavor.*40.*Not on the wheel/ }),
    ).toBeVisible();
    // A reward with no detail says None, never an empty cell.
    expect(screen.getByRole('row', { name: /Pick the movie.*None.*15/ })).toBeVisible();
  });

  it('adds a reward with whole stars', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a reward' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a reward' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(within(dialog).getByText('Reward is needed')).toBeVisible();
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Reward' }), 'Zoo day');
    const cost = within(dialog).getByRole('textbox', { name: 'Stars it costs' });
    await userEvent.clear(cost);
    await userEvent.type(cost, '20');
    await userEvent.click(within(dialog).getByRole('switch', { name: /In the spin wheel/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await screen.findByRole('row', { name: /Pick the movie/ });
    expect(server.added).toEqual([{ title: 'Zoo day', cost: 20, isOnWheel: true }]);
  });

  it('changes a reward', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Pick the movie' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit Pick the movie' });
    await userEvent.click(within(dialog).getByRole('switch', { name: /In the spin wheel/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await screen.findByRole('row', { name: /Pick the movie/ });
    expect(server.changed).toEqual([
      { id: '1', body: { title: 'Pick the movie', cost: 15, isOnWheel: false } },
    ]);
  });

  it.each([
    { name: 'down', button: 'Move Pick the movie down', ids: [2, 1] },
    { name: 'up', button: 'Move Ice cream trip up', ids: [2, 1] },
  ])('moves a reward $name', async ({ button, ids }) => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: button }));
    await screen.findByRole('row', { name: /Pick the movie/ });
    expect(server.ordered).toEqual([ids]);
  });

  it('removes a reward', async () => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Ice cream trip' }));
    const confirm = await screen.findByRole('dialog', { name: 'Remove Ice cream trip?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Remove' }));
    await screen.findByRole('row', { name: /Pick the movie/ });
    expect(server.removed).toEqual(['2']);
  });

  const doings = {
    add: async () => {
      await userEvent.click(await screen.findByRole('button', { name: 'Add a reward' }));
      const dialog = await screen.findByRole('dialog', { name: 'Add a reward' });
      await userEvent.type(within(dialog).getByRole('textbox', { name: 'Reward' }), 'Zoo day');
      return within(dialog).getByRole('button', { name: 'Save' });
    },
    edit: async () => {
      await userEvent.click(await screen.findByRole('button', { name: 'Edit Pick the movie' }));
      const dialog = await screen.findByRole('dialog', { name: 'Edit Pick the movie' });
      await userEvent.type(within(dialog).getByRole('textbox', { name: 'Reward' }), ' night');
      return within(dialog).getByRole('button', { name: 'Save' });
    },
    remove: async () => {
      await userEvent.click(await screen.findByRole('button', { name: 'Remove Ice cream trip' }));
      const dialog = await screen.findByRole('dialog', { name: 'Remove Ice cream trip?' });
      return within(dialog).getByRole('button', { name: 'Remove' });
    },
    reorder: async () => screen.findByRole('button', { name: 'Move Pick the movie down' }),
  };

  it.each([
    {
      name: 'a reward added',
      doing: 'add',
      status: 422,
      sentence: 'A reward costs 1 to 500 stars.',
    },
    { name: 'a reward changed', doing: 'edit', status: 422, sentence: 'That title is too long.' },
    {
      name: 'a reward removed that kids bought',
      doing: 'remove',
      status: 409,
      sentence: 'Kids have bought this one.',
    },
    {
      name: 'a new order',
      doing: 'reorder',
      status: 409,
      sentence: 'The rewards changed. Try again.',
    },
  ] as const)(
    'says why $name was refused and leaves the list as it was',
    async ({ doing, status, sentence }) => {
      const server = serverWith({ onWrite: () => refuse(status, sentence) });
      renderAdmin(choresModule, 'rewards', { api: server.api });
      await userEvent.click(await doings[doing]());
      if (doing === 'remove') {
        // The question stays open and says why, in view.
        const dialog = await screen.findByRole('dialog', { name: 'Remove Ice cream trip?' });
        expect(await within(dialog).findByText(sentence)).toBeVisible();
        await userEvent.click(within(dialog).getByRole('button', { name: 'Keep it' }));
      } else if (doing === 'add' || doing === 'edit') {
        // The form stays open, with what was typed, and says why.
        const dialog = await screen.findByRole('dialog');
        expect(await within(dialog).findByText(sentence)).toBeVisible();
        expect(within(dialog).getByRole('textbox', { name: 'Reward' })).toHaveValue(
          doing === 'add' ? 'Zoo day' : 'Pick the movie night',
        );
        await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
      } else {
        expect(await screen.findByText('That did not work')).toBeVisible();
        expect(screen.getByText(sentence)).toBeVisible();
      }
      const rows = screen.getAllByRole('row').slice(1);
      expect(rows).toHaveLength(2);
      expect(rows[0]).toHaveTextContent(/^Pick the movie.*15/);
      expect(rows[1]).toHaveTextContent(/^Ice cream trip.*40/);
      expect(screen.queryByText(/Zoo day|night$/)).not.toBeInTheDocument();
    },
  );

  it.each([
    { name: 'add', doing: 'add' },
    { name: 'edit', doing: 'edit' },
    { name: 'remove', doing: 'remove' },
    { name: 'reorder', doing: 'reorder' },
  ] as const)('sends one call when $name is pressed twice', async ({ doing }) => {
    const server = serverWith();
    renderAdmin(choresModule, 'rewards', { api: server.api });
    const release = holdWrites();
    await userEvent.dblClick(await doings[doing]());
    release();
    await screen.findByRole('row', { name: /Pick the movie/ });
    await waitFor(() => {
      expect(sent(server)).toBeGreaterThan(0);
    });
    expect(sent(server)).toBe(1);
  });
});

describe('Rewards Admin history', () => {
  it('lists the ten newest ledger lines and Show all for the rest', async () => {
    const entries = Array.from({ length: 12 }, (_, index) =>
      starEntry({ id: index + 1, note: `Line ${String(index + 1)}` }),
    );
    renderAdmin(choresModule, 'rewards', {
      api: { ...serverWith().api, 'GET /stars/ledger': () => starLedger({ entries }) },
    });
    expect(await screen.findByText('Line 10')).toBeInTheDocument();
    expect(screen.queryByText('Line 11')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Show all' }));
    expect(screen.getByText('Line 12')).toBeInTheDocument();
  });
});
