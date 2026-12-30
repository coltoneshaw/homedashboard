import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { groceryList, groceryLists, session } from '@/test/wireFixtures';
import { mealsModule } from './module';
import { groceriesAddress } from './phoneAddress';

function show(publicUrl: string) {
  renderModule(mealsModule, {
    at: '/meals',
    api: {
      'GET /meals/plan': planStub({ 0: recipeDay() }),
      'GET /lists': () => groceryLists([]),
      'GET /lists/{id}': () => groceryList([]),
      'GET /session': () => session({ publicUrl }),
    },
  });
}

describe('groceriesAddress', () => {
  it.each([
    ['http://dashboard.test', 'http://dashboard.test/meals#groceries'],
    ['http://dashboard.test/', 'http://dashboard.test/meals#groceries'],
    ['', ''],
    ['  ', ''],
    ['http://localhost', ''],
    ['http://localhost:8400', ''],
    ['http://127.0.0.1:8400', ''],
    ['http://[::1]:8400', ''],
    ['http://192.168.1.20:8080', 'http://192.168.1.20:8080/meals#groceries'],
    ['https://home.example.com', 'https://home.example.com/meals#groceries'],
    ['not an address', ''],
  ])('%j gives %j', (given, want) => {
    expect(groceriesAddress(given)).toBe(want);
  });
});

describe('Send to my phone', () => {
  it('opens a code to scan', async () => {
    show('http://dashboard.test');
    const [button] = await screen.findAllByRole('button', { name: 'Send to my phone' });
    if (!button) throw new Error('no Send to my phone button');
    await userEvent.click(button);
    expect(await screen.findByText('Scan to open on your phone')).toBeTruthy();
    expect(screen.getByRole('img', { name: 'Code for the grocery list' })).toBeTruthy();
    const closers = screen.getAllByRole('button', { name: 'Close' });
    const [last] = closers.slice(-1);
    if (!last) throw new Error('no Close button');
    await userEvent.click(last);
    expect(screen.queryByText('Scan to open on your phone')).toBeNull();
  });

  it('is not offered with no public address', async () => {
    show('');
    await screen.findAllByRole('button', { name: 'Add something' });
    expect(screen.queryByRole('button', { name: 'Send to my phone' })).toBeNull();
  });

  it('is not offered at phone width', async () => {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query.includes('max-width'),
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
    }));
    show('http://dashboard.test');
    await screen.findAllByRole('button', { name: 'Add something' });
    expect(screen.queryByRole('button', { name: 'Send to my phone' })).toBeNull();
  });
});
