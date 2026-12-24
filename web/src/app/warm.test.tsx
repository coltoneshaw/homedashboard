import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { newQueryClient } from '@/lib/queryClient';
import { qk } from '@/lib/queryKeys';
import type { Module, Session } from '@/lib/wire';
import { setIdle } from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import { board, personList, session } from '@/test/wireFixtures';
import { App } from './App';

/**
The main thread's idle moments, as the test hands them out: the pass waits
for one (`requestIdleCallback`), and `runIdle` gives it.
*/
const idle = { asked: new Map<number, () => void>(), next: 1 };

function runIdle() {
  const due = [...idle.asked.values()];
  idle.asked.clear();
  act(() => {
    for (const start of due) start();
  });
}

const kid: Partial<Session> = { kind: 'pin', canAdmin: false, personId: 3, role: 'kid' };

/**
A wall on Today. Meals is in the dock of whoever `mealsFor` names; every read
of the boards, the calendar and the grocery list is counted, with who asked.
*/
function wallServer({
  mealsFor = ['wall', 'kid'],
  isModulesHeld = false,
  isSessionHeld = false,
}: { mealsFor?: string[]; isModulesHeld?: boolean; isSessionHeld?: boolean } = {}) {
  const wall = {
    who: 'wall',
    asked: [] as string[],
    groceriesBy: [] as string[],
  };
  const module = { about: '', isEnabled: true, isCore: false };
  const modulesFor = (who: string): Module[] => [
    { ...module, id: 'today', name: 'Today', isCore: true, pages: ['/today'] },
    { ...module, id: 'calendar', name: 'Calendar', pages: ['/calendar'] },
    { ...module, id: 'meals', name: 'Meals', pages: mealsFor.includes(who) ? ['/meals'] : [] },
  ];
  const never = () => new Promise<never>(() => undefined);
  const note = (path: string) => {
    wall.asked.push(path);
  };
  stubApi({
    'GET /session': () =>
      isSessionHeld
        ? never()
        : session(
            wall.who === 'kid' ? kid : { kind: 'device', deviceKind: 'wall', canAdmin: false },
          ),
    'GET /modules': () => (isModulesHeld ? never() : { modules: modulesFor(wall.who) }),
    'GET /people': () => personList(),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /boards/{key}': ({ path }) => {
      note(`boards/${path['key'] ?? ''}`);
      // As the server answers for a board nobody has arranged.
      return board({ key: path['key'] ?? '', isArranged: false, items: [] });
    },
    'GET /calendar/events': ({ query }) => {
      note(`events ${query.get('from') ?? ''} ${query.get('to') ?? ''}`);
      return { events: [] };
    },
    'GET /modules/{id}/settings': ({ path }) => {
      note(`settings/${path['id'] ?? ''}`);
      return { settings: {} };
    },
    'GET /meals/plan': () => ({ days: [] }),
    'GET /meals/groceries': () => {
      note('groceries');
      wall.groceriesBy.push(wall.who);
      return { items: [] };
    },
    'GET /meals/stock': () => {
      note('stock');
      return { items: [] };
    },
  });
  return wall;
}

const dock = () => within(screen.getByRole('navigation', { name: 'Screens' }));

/**
Today drawn and quiet: its own reads are in, and the pass is waiting for an
idle moment.
*/
async function todayDrawn() {
  expect(await dock().findByRole('link', { name: 'Meals' })).toBeVisible();
  await waitFor(() => {
    expect(idle.asked.size).toBeGreaterThan(0);
  });
}

describe('the boards behind the dock', () => {
  beforeEach(() => {
    localStorage.clear();
    idle.asked.clear();
    vi.stubGlobal('requestIdleCallback', (start: () => void) => {
      const id = idle.next;
      idle.next += 1;
      idle.asked.set(id, start);
      return id;
    });
    vi.stubGlobal('cancelIdleCallback', (id: number) => {
      idle.asked.delete(id);
    });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('are fetched in one pass once Today has drawn, and Calendar then asks nothing', async () => {
    const wall = wallServer();
    // The app's own client: an answer stays fresh for five minutes.
    renderUi(<App />, { route: '/today', client: newQueryClient() });
    await todayDrawn();
    const before = wall.asked.length;
    runIdle();
    await waitFor(() => {
      expect(wall.asked).toContain('stock');
    });
    // One pass for the seeded shape: two boards, the month's two ranges and
    // the choice between them, the grocery list and what is in stock. Today's
    // own reads, still coming in, are not the pass's.
    const todays = new Set([
      'boards/today',
      'events 2026-12-14 2026-12-14',
      'events 2026-12-14 2026-12-20',
    ]);
    expect(
      wall.asked
        .slice(before)
        .filter((asked) => !todays.has(asked))
        .toSorted(),
    ).toEqual(
      [
        'boards/calendar',
        'boards/meals',
        'events 2026-12-01 2026-12-31',
        'events 2026-12-14 2027-01-17',
        'groceries',
        'settings/calendar',
        'stock',
      ].toSorted(),
    );
    const warmed = wall.asked.length;
    await userEvent.click(dock().getByRole('link', { name: 'Calendar' }));
    expect(await screen.findByRole('heading', { name: 'Calendar' })).toBeVisible();
    // Nothing the Calendar board shows is asked again.
    expect(wall.asked.slice(warmed).filter((asked) => !todays.has(asked))).toEqual([]);
  });

  it('never include a page the server did not give this reader', async () => {
    const wall = wallServer({ mealsFor: [] });
    renderUi(<App />, { route: '/today' });
    expect(await dock().findByRole('link', { name: 'Calendar' })).toBeVisible();
    await waitFor(() => {
      expect(idle.asked.size).toBeGreaterThan(0);
    });
    runIdle();
    await waitFor(() => {
      expect(wall.asked).toContain('boards/calendar');
    });
    expect(wall.asked).not.toContain('boards/meals');
    expect(wall.asked).not.toContain('groceries');
  });

  it('wait while the idle photos show, and go on waking', async () => {
    const wall = wallServer();
    renderUi(<App />, { route: '/today' });
    await todayDrawn();
    act(() => {
      setIdle(true);
    });
    runIdle();
    expect(idle.asked.size).toBe(0);
    expect(wall.asked).not.toContain('groceries');
    act(() => {
      setIdle(false);
    });
    await waitFor(() => {
      expect(idle.asked.size).toBeGreaterThan(0);
    });
    runIdle();
    await waitFor(() => {
      expect(wall.asked).toContain('groceries');
    });
  });

  it('are fetched for whoever is here when the pass starts, not when Today drew', async () => {
    const wall = wallServer({ mealsFor: ['wall'] });
    const { client } = renderUi(<App />, { route: '/today' });
    await todayDrawn();
    // Fi signs in before the main thread is idle: Meals is not hers.
    wall.who = 'kid';
    act(() => {
      client.setQueryData(qk.session.all(), session(kid));
    });
    await waitFor(() => {
      expect(dock().queryByRole('link', { name: 'Meals' })).toBeNull();
    });
    await waitFor(() => {
      expect(idle.asked.size).toBeGreaterThan(0);
    });
    runIdle();
    await waitFor(() => {
      expect(wall.asked).toContain('boards/calendar');
    });
    expect(wall.groceriesBy).toEqual([]);
    expect(wall.asked).not.toContain('boards/meals');
  });

  it.each([
    { held: 'the server has not said which pages', server: { isModulesHeld: true } },
    { held: 'nobody knows who is here yet', server: { isSessionHeld: true } },
  ])('wait while $held', async ({ server }) => {
    const wall = wallServer(server);
    renderUi(<App />, { route: '/today' });
    await act(async () => {
      await Promise.resolve();
    });
    runIdle();
    expect(idle.asked.size).toBe(0);
    expect(wall.asked).not.toContain('boards/calendar');
  });

  it.each([
    {
      why: 'the browser asks to save data',
      set: () => {
        vi.stubGlobal('navigator', { ...navigator, connection: { saveData: true } });
      },
    },
    {
      why: 'the page is hidden',
      set: () => {
        vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('hidden');
      },
    },
  ])('are not fetched when $why', async ({ set }) => {
    set();
    const wall = wallServer();
    renderUi(<App />, { route: '/today' });
    expect(await dock().findByRole('link', { name: 'Meals' })).toBeVisible();
    runIdle();
    expect(idle.asked.size).toBe(0);
    expect(wall.asked).not.toContain('boards/calendar');
  });
});
