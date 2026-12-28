import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderAdmin } from '@/test/renderUi';
import type { GoalContainerChange } from '@/lib/wire';
import { goalContainer, goalContainerList } from '@/test/wireFixtures';
import { goalsModule } from './module';

const year = goalContainer({ id: 1, name: 'Steady', depth: 1, sortOrder: 0 });
const home = goalContainer({ id: 2, parentId: 1, name: 'Home', sortOrder: 1 });
const body = goalContainer({
  id: 3,
  parentId: 1,
  name: 'Body',
  sortOrder: 2,
  isPutAway: true,
  putAwayOn: '2027-03-02',
});
const inBody = goalContainer({ id: 4, parentId: 3, name: 'Run', depth: 3, isPutAway: true });

function server(refusal?: string, held?: Promise<void>) {
  const calls: string[] = [];
  const renames: { id: string | undefined; body: GoalContainerChange }[] = [];
  return {
    calls,
    renames,
    api: {
      'PUT /goal-containers/{id}': ({
        path,
        body: change,
      }: {
        path: Record<string, string>;
        body: GoalContainerChange;
      }) => {
        if (refusal !== undefined) return refuse(422, refusal);
        renames.push({ id: path['id'], body: change });
        return { ...home, name: change.name };
      },
      'GET /goal-containers': ({ query }: { query: URLSearchParams }) => {
        const { parentId: _above, ...top } = year;
        return goalContainerList({
          containers: query.get('state') === 'put_away' ? [body, inBody] : [top, home],
        });
      },
      'PUT /goal-containers/{id}/put-away': ({ path }: { path: Record<string, string> }) => {
        if (refusal !== undefined) return refuse(422, refusal);
        calls.push(`put ${path['id']}`);
        return home;
      },
      'DELETE /goal-containers/{id}/put-away': async ({
        path,
      }: {
        path: Record<string, string>;
      }) => {
        calls.push(`back ${path['id']}`);
        await held;
        return body;
      },
    },
  };
}

describe('PutAwayParts', () => {
  it('takes a part off the wall after asking', async () => {
    const stub = server();
    renderAdmin(goalsModule, 'year', { api: stub.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Take off' }));
    const dialog = await screen.findByRole('dialog', { name: 'Take Home off the wall?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Take off' }));
    await waitFor(() => {
      expect(stub.calls).toEqual(['put 2']);
    });
  });

  it('says why a part cannot be taken off', async () => {
    const stub = server('A goal is still running in it.');
    renderAdmin(goalsModule, 'year', { api: stub.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Take off' }));
    const dialog = await screen.findByRole('dialog', { name: 'Take Home off the wall?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Take off' }));
    expect(await within(dialog).findByText('A goal is still running in it.')).toBeVisible();
  });

  it('lists what was taken off and puts it back, only the part taken off itself', async () => {
    const stub = server();
    renderAdmin(goalsModule, 'year', { api: stub.api });
    expect(await screen.findByText('Mar 2')).toBeVisible();
    expect(screen.getAllByRole('button', { name: 'Put back' })).toHaveLength(1);
    await userEvent.click(screen.getByRole('button', { name: 'Put back' }));
    await waitFor(() => {
      expect(stub.calls).toEqual(['back 3']);
    });
  });

  it('sends Put back once while the first is on its way', async () => {
    let release: () => void = () => undefined;
    // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here does not type withResolvers
    const held = new Promise<void>((resolve) => {
      release = resolve;
    });
    const stub = server(undefined, held);
    renderAdmin(goalsModule, 'year', { api: stub.api });
    const button = await screen.findByRole('button', { name: 'Put back' });
    await userEvent.click(button);
    expect(button).toBeDisabled();
    await userEvent.click(button);
    release();
    await waitFor(() => {
      expect(stub.calls).toEqual(['back 3']);
    });
  });

  it('renames a part and sends the rest of it unchanged', async () => {
    const stub = server();
    renderAdmin(goalsModule, 'year', { api: stub.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Rename Home' }));
    const dialog = await screen.findByRole('dialog', { name: 'Rename Home' });
    const name = within(dialog).getByRole('textbox', { name: 'Name' });
    expect(name).toHaveValue('Home');
    await userEvent.clear(name);
    await userEvent.type(name, 'House');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(
        stub.renames.map(({ id, body }) => ({ id, name: body.name, sortOrder: body.sortOrder })),
      ).toEqual([{ id: '2', name: 'House', sortOrder: 1 }]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Rename Home' })).not.toBeInTheDocument();
    });
  });

  it('keeps the rename open and says why it was refused', async () => {
    renderAdmin(goalsModule, 'year', { api: server('That name is taken.').api });
    await userEvent.click(await screen.findByRole('button', { name: 'Rename Home' }));
    const dialog = await screen.findByRole('dialog', { name: 'Rename Home' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('That name is taken.')).toBeInTheDocument();
  });

  it('offers no rename on the year itself', async () => {
    renderAdmin(goalsModule, 'year', { api: server().api });
    await screen.findByRole('button', { name: 'Rename Home' });
    expect(screen.queryByRole('button', { name: 'Rename Steady' })).not.toBeInTheDocument();
  });
});
