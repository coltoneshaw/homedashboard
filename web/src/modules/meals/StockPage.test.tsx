import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { MealStockItem } from '@/lib/wire';
import { refuse, renderModule } from '@/test/renderUi';
import { mealStockItem, mealStockList } from '@/test/wireFixtures';
import { mealsModule } from './module';

const house = [
  mealStockItem(),
  mealStockItem({ id: 2, name: 'Chicken broth', place: 'Pantry', count: 3, isMeal: false }),
  mealStockItem({ id: 3, name: 'Eggs', place: 'Fridge', count: 1, isMeal: false }),
];

describe('the add form', () => {
  it('has a count box with buttons and a check box a finger can hit', async () => {
    // A touch screen: the browser says its pointer is coarse.
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => ({
        matches: query === '(pointer: coarse)',
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    );
    renderModule(mealsModule, {
      at: '/stock',
      api: { 'GET /meals/stock': () => mealStockList([]) },
    });
    const count = await screen.findByRole('textbox', { name: 'How many' });
    expect(count).toBeVisible();
    expect(screen.getByRole('button', { name: 'More' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Fewer' })).toBeVisible();
    expect(
      screen.getByRole('checkbox', { name: 'A ready dinner' }).closest('.mantine-Checkbox-root'),
    ).toHaveClass(/touchRow/);
  });
});

describe('StockPage', () => {
  it('lists what is in each place', async () => {
    renderModule(mealsModule, {
      at: '/stock',
      api: { 'GET /meals/stock': () => mealStockList(house) },
    });
    expect(await screen.findByText('Lasagna')).toBeVisible();
    expect(screen.getByText('Chicken broth')).toBeVisible();
    expect(screen.getByText('3 left')).toBeVisible();
    expect(screen.getByText('Eggs')).toBeVisible();
  });

  it('says so when there is nothing', async () => {
    renderModule(mealsModule, {
      at: '/stock',
      api: { 'GET /meals/stock': () => mealStockList([]) },
    });
    expect(await screen.findAllByText('Nothing here')).toHaveLength(3);
  });

  it('says so when the house cannot be read', async () => {
    renderModule(mealsModule, {
      at: '/stock',
      api: { 'GET /meals/stock': () => refuse(500, 'The house is not answering.') },
    });
    expect(await screen.findByText('The house is not answering.')).toBeVisible();
  });

  it('adds something to a place', async () => {
    const sent: unknown[] = [];
    let rows: MealStockItem[] = [];
    renderModule(mealsModule, {
      at: '/stock',
      api: {
        'GET /meals/stock': () => mealStockList(rows),
        'POST /meals/stock': ({ body }) => {
          sent.push(body);
          const added = mealStockItem({ id: 9, name: body.name, place: 'Fridge', count: 2 });
          rows = [added];
          return added;
        },
      },
    });
    await userEvent.type(await screen.findByRole('textbox', { name: 'What is it' }), 'Soup');
    await userEvent.click(screen.getByRole('radio', { name: 'Fridge' }));
    await userEvent.clear(screen.getByRole('textbox', { name: 'How many' }));
    await userEvent.type(screen.getByRole('textbox', { name: 'How many' }), '2');
    await userEvent.click(screen.getByRole('button', { name: 'Add to stock' }));
    expect(await screen.findByText('Soup')).toBeVisible();
    expect(sent).toEqual([{ name: 'Soup', place: 'Fridge', count: 2, isMeal: true }]);
  });

  it.each([
    { button: 'Use one Lasagna', by: -1, after: 1 },
    { button: 'One more Lasagna', by: 1, after: 3 },
  ])('$button counts $by', async ({ button, by, after }) => {
    const sent: number[] = [];
    let count = 2;
    renderModule(mealsModule, {
      at: '/stock',
      api: {
        'GET /meals/stock': () => mealStockList([mealStockItem({ count })]),
        'PUT /meals/stock/{id}/count': ({ body }) => {
          sent.push(body.by);
          count += body.by;
          return mealStockItem({ count });
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: button }));
    expect(await screen.findByText(`${after} left`)).toBeVisible();
    expect(sent).toEqual([by]);
  });

  it('drops a thing that runs out', async () => {
    let rows = [mealStockItem({ count: 1 })];
    renderModule(mealsModule, {
      at: '/stock',
      api: {
        'GET /meals/stock': () => mealStockList(rows),
        'PUT /meals/stock/{id}/count': () => {
          rows = [];
          return mealStockItem({ count: 0 });
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Use one Lasagna' }));
    expect(await screen.findAllByText('Nothing here')).toHaveLength(3);
  });

  it("shows the server's sentence when a count is refused", async () => {
    renderModule(mealsModule, {
      at: '/stock',
      api: {
        'GET /meals/stock': () => mealStockList([mealStockItem({ count: 999 })]),
        'PUT /meals/stock/{id}/count': () => refuse(409, 'There can be at most 999 of one thing.'),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'One more Lasagna' }));
    expect(await screen.findByText('There can be at most 999 of one thing.')).toBeVisible();
    expect(within(document.body).getByText('999 left')).toBeVisible();
  });

  it('counts more of a name that is already there, in the same row', async () => {
    let count = 2;
    renderModule(mealsModule, {
      at: '/stock',
      api: {
        'GET /meals/stock': () => mealStockList([mealStockItem({ count })]),
        'POST /meals/stock': ({ body }) => {
          count += body.count ?? 1;
          return mealStockItem({ count });
        },
      },
    });
    await userEvent.type(await screen.findByRole('textbox', { name: 'What is it' }), 'Lasagna');
    await userEvent.clear(screen.getByRole('textbox', { name: 'How many' }));
    await userEvent.type(screen.getByRole('textbox', { name: 'How many' }), '3');
    await userEvent.click(screen.getByRole('button', { name: 'Add to stock' }));
    expect(await screen.findByText('5 left')).toBeVisible();
    expect(screen.getAllByText('Lasagna')).toHaveLength(1);
  });

  it('says so when the row is already gone, and drops it', async () => {
    let rows = [mealStockItem()];
    renderModule(mealsModule, {
      at: '/stock',
      api: {
        'GET /meals/stock': () => mealStockList(rows),
        'PUT /meals/stock/{id}/count': () => {
          rows = [];
          return refuse(404, 'That is not in the house any more.');
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Use one Lasagna' }));
    expect(await screen.findByText('That is not in the house any more.')).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByText('Lasagna')).not.toBeInTheDocument();
    });
  });

  it('sends each quick tap as its own change', async () => {
    const sent: number[] = [];
    let count = 3;
    renderModule(mealsModule, {
      at: '/stock',
      api: {
        'GET /meals/stock': () => mealStockList([mealStockItem({ count })]),
        'PUT /meals/stock/{id}/count': ({ body }) => {
          sent.push(body.by);
          count += body.by;
          return mealStockItem({ count });
        },
      },
    });
    const minus = await screen.findByRole('button', { name: 'Use one Lasagna' });
    await userEvent.click(minus);
    await userEvent.click(minus);
    expect(await screen.findByText('1 left')).toBeVisible();
    expect(sent).toEqual([-1, -1]);
  });
});
