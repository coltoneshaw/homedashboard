import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ListDetail, ListItem } from '@/lib/wire';
import { renderModule } from '@/test/renderUi';
import type { Stubs } from '@/test/stubApi';
import { listDetail, listItem, listTotals } from '@/test/wireFixtures';
import { listsModule } from './module';

const household = (fields: ListDetail['fields'], items: ListItem[]) =>
  listDetail({
    items,
    fields,
    ...(fields.includes('label') && { labelName: 'Store' }),
    canEdit: true,
  });

function server(list: ListDetail) {
  const writes: string[] = [];
  const api: Stubs = {
    'GET /lists/{id}': () => list,
    'POST /lists/{id}/items': ({ path, body }) => {
      writes.push(`POST ${path['id'] ?? ''} ${JSON.stringify(body)}`);
      return listItem({ id: 9, name: body.name });
    },
    'DELETE /lists/{id}/items/{itemId}': ({ path }) => {
      writes.push(`DELETE ${path['itemId'] ?? ''}`);
    },
    'PUT /lists/{id}/items/{itemId}/done': ({ path }) => {
      writes.push(`PUT ${path['itemId'] ?? ''} done`);
    },
  };
  return { api, writes };
}

describe('a list page', () => {
  it('shows every row with its store and a trash only where it may be removed', async () => {
    const { api, writes } = server(
      household(
        ['amount', 'label'],
        [
          listItem({ id: 1, name: 'Paper towels', label: 'Costco', canRemove: true }),
          listItem({ id: 2, name: 'Dish soap', amount: '2', unit: 'bottles' }),
        ],
      ),
    );
    renderModule(listsModule, { at: '/lists/4', api });
    expect(await screen.findByText('Paper towels')).toBeInTheDocument();
    expect(screen.getByText('Costco')).toBeInTheDocument();
    expect(screen.getByText('2 bottles')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Remove Dish soap' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Remove Paper towels' }));
    await waitFor(() => {
      expect(writes).toEqual(['DELETE 1']);
    });
  });

  it('shows whose a row is beside its day', async () => {
    const { api } = server(
      household(['day', 'person'], [listItem({ id: 1, name: 'Set out towels', personId: 1 })]),
    );
    renderModule(listsModule, { at: '/lists/4', api });
    const tick = await screen.findByRole('checkbox', { name: /Set out towels/ });
    const card = tick.closest('div')?.parentElement?.parentElement?.parentElement ?? document.body;
    expect(within(card).getByText('Alex')).toBeInTheDocument();
  });

  it('shows each price and the total of every row', async () => {
    const list = household(
      ['price'],
      [
        listItem({ id: 1, name: 'Tent', priceCents: 12_000 }),
        listItem({ id: 2, name: 'Lantern', priceCents: 2450, isDone: true }),
        listItem({ id: 3, name: 'Matches' }),
      ],
    );
    const { api } = server({ ...list, totals: listTotals() });
    renderModule(listsModule, { at: '/lists/4', api });
    expect(await screen.findByText('$120.00')).toBeInTheDocument();
    expect(screen.getByText('$24.50')).toBeInTheDocument();
    expect(screen.getByText('Total')).toBeInTheDocument();
    expect(screen.getByText('$144.50')).toBeInTheDocument();
  });

  it('has no total on a list without prices', async () => {
    const { api } = server(household(['note'], [listItem({ id: 1, name: 'Tent' })]));
    renderModule(listsModule, { at: '/lists/4', api });
    expect(await screen.findByText('Tent')).toBeInTheDocument();
    expect(screen.queryByText('Total')).not.toBeInTheDocument();
  });

  it.each([
    { typed: '24.5', cents: 2450 },
    { typed: '$120', cents: 12_000 },
  ])('adds a row priced $typed', async ({ typed, cents }) => {
    const { api, writes } = server(household(['price'], []));
    renderModule(listsModule, { at: '/lists/4', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add something' }));
    await userEvent.type(screen.getByLabelText(/Name/), 'Tent');
    await userEvent.type(screen.getByLabelText('Price'), typed);
    await userEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Add something' }),
    );
    await waitFor(() => {
      expect(writes).toEqual([`POST 4 {"name":"Tent","priceCents":${String(cents)}}`]);
    });
  });

  it.each([
    {
      fields: ['amount', 'label'] as const,
      shown: ['How many', 'Unit', 'Store'],
      hidden: ['Day', 'Price'],
    },
    { fields: ['note', 'day'] as const, shown: ['Note', 'Day'], hidden: ['Store', 'How many'] },
  ])('adds with only the fields $fields', async ({ fields, shown, hidden }) => {
    const { api, writes } = server(household([...fields], []));
    renderModule(listsModule, { at: '/lists/4', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add something' }));
    for (const label of shown) expect(screen.getByLabelText(label)).toBeInTheDocument();
    for (const label of hidden) expect(screen.queryByLabelText(label)).not.toBeInTheDocument();
    await userEvent.type(screen.getByLabelText(/Name/), 'Sponges');
    await userEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Add something' }),
    );
    await waitFor(() => {
      expect(writes).toEqual(['POST 4 {"name":"Sponges"}']);
    });
  });
});
