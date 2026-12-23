import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { RewardInput } from '@/lib/wire';
import { refuse, renderAdmin } from '@/test/renderUi';
import { reward, rewardShop } from '@/test/wireFixtures';
import { choresModule } from './module';

interface Options {
  onWrite?: () => Response;
}

function shop() {
  return rewardShop({
    rewards: [
      reward({ id: 1, title: 'Pick the movie', cost: 15, isOnWheel: true, sortOrder: 1 }),
      reward({ id: 2, title: 'Ice cream trip', detail: 'Any flavor', cost: 40, sortOrder: 2 }),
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

describe('RewardsAdmin', () => {
  it('lists the rewards as sent', async () => {
    renderAdmin(choresModule, 'rewards', { api: serverWith().api });
    expect(
      await screen.findByRole('row', { name: /Pick the movie.*15.*On the wheel/ }),
    ).toBeVisible();
    expect(
      screen.getByRole('row', { name: /Ice cream trip.*Any flavor.*40.*Not on the wheel/ }),
    ).toBeVisible();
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

  it.each([
    { name: 'a price out of range', status: 422, sentence: 'A reward costs 1 to 500 stars.' },
    { name: 'a reward kids have bought', status: 409, sentence: 'Kids have bought this one.' },
  ])('says why $name was refused', async ({ status, sentence }) => {
    const server = serverWith({ onWrite: () => refuse(status, sentence) });
    renderAdmin(choresModule, 'rewards', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Ice cream trip' }));
    const confirm = await screen.findByRole('dialog', { name: 'Remove Ice cream trip?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Remove' }));
    expect(await screen.findByText('That did not save')).toBeVisible();
    expect(screen.getByText(sentence)).toBeVisible();
  });
});
