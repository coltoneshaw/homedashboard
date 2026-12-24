import { act, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Module } from '@/lib/wire';
import { setIdle } from '@/shared/board';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { personList, session } from '@/test/wireFixtures';
import { App } from './App';

/**
A wall on Today whose dock may or may not offer Meals, and how often the
grocery list (on the Meals board alone) and the calendar's events were asked.
*/
function wallServer({ mealsPages }: { mealsPages: string[] }) {
  const asked = { groceries: 0, events: 0, boards: [] as string[] };
  const module = { about: '', isEnabled: true, isCore: false };
  const modules: Module[] = [
    { ...module, id: 'today', name: 'Today', isCore: true, pages: ['/today'] },
    { ...module, id: 'calendar', name: 'Calendar', pages: ['/calendar'] },
    { ...module, id: 'meals', name: 'Meals', pages: mealsPages },
  ];
  stubApi({
    'GET /session': () => session({ kind: 'device', deviceKind: 'wall', canAdmin: false }),
    'GET /modules': () => ({ modules }),
    'GET /people': () => personList(),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /boards/{key}': ({ path }) => {
      asked.boards.push(path['key'] ?? '');
      return refuse(404, 'Nobody has arranged this board.');
    },
    'GET /calendar/events': () => {
      asked.events += 1;
      return { events: [] };
    },
    'GET /meals/plan': () => ({ days: [] }),
    'GET /meals/groceries': () => {
      asked.groceries += 1;
      return { items: [] };
    },
    'GET /meals/stock': () => ({ items: [] }),
  });
  return asked;
}

const WARM_WAIT = { timeout: 5000 };

describe('the boards behind the dock', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('are fetched once Today has drawn, so Meals opens from the cache', async () => {
    const asked = wallServer({ mealsPages: ['/meals', '/stock'] });
    renderUi(<App />, { route: '/today' });
    await waitFor(() => {
      expect(asked.groceries).toBe(1);
    }, WARM_WAIT);
    expect(asked.boards).toEqual(expect.arrayContaining(['today', 'calendar', 'meals']));
  });

  it('never include a page the server did not give this reader', async () => {
    const asked = wallServer({ mealsPages: [] });
    renderUi(<App />, { route: '/today' });
    // The calendar's board is warmed; Meals, kept from this reader, is not.
    await waitFor(() => {
      expect(asked.boards).toContain('calendar');
    }, WARM_WAIT);
    expect(asked.boards).not.toContain('meals');
    expect(asked.groceries).toBe(0);
  });

  it('wait while the idle photos show', async () => {
    const asked = wallServer({ mealsPages: ['/meals'] });
    // A wall, not a phone: it has an idle screen.
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: false,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
    }));
    renderUi(<App />, { route: '/today' });
    expect(await screen.findByRole('navigation', { name: 'Screens' })).toBeInTheDocument();
    // The wall went idle before the pass began.
    act(() => {
      setIdle(true);
    });
    await new Promise((resolve) => {
      setTimeout(resolve, 2500);
    });
    expect(asked.groceries).toBe(0);
    act(() => {
      setIdle(false);
    });
    await waitFor(() => {
      expect(asked.groceries).toBe(1);
    }, WARM_WAIT);
  });
});
