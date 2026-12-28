import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { ModuleList, Session } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  board,
  moduleEntry,
  moduleList,
  moneyBudget,
  moneyKid,
  personList,
  session,
  themes,
} from '@/test/wireFixtures';
import { qk } from '@/lib/queryKeys';
import { App } from './App';

/**
What the server says of two modules to a reader who may open Money's page, or may not.
*/
function said(canSeeMoney: boolean): ModuleList {
  const module = { about: '', isEnabled: true, isCore: false };
  return moduleList({
    modules: [
      { ...module, id: 'today', name: 'Today', isCore: true, pages: ['/today'] },
      { ...module, id: 'money', name: 'Money', pages: canSeeMoney ? ['/money'] : [] },
    ],
  });
}

const wall = () => session({ kind: 'device', canAdmin: false });
const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
const child = () => session({ kind: 'sso', canAdmin: false, personId: 3, role: 'kid' });

/**
The server, answering as whoever `who` says is at the screen now.
*/
function server(who: () => Session, canSeeMoney: () => boolean) {
  stubApi({
    'GET /session': () => who(),
    'GET /modules': () => said(canSeeMoney()),
    'GET /people': () => personList(),
    'GET /themes': () => themes({ themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /boards/{key}': () => board(),
    'GET /made-boards': () => ({ boards: [] }),
    'GET /money/budget': () => moneyBudget(),
    'POST /session/pin': () => parent(),
    'DELETE /session/pin': () => new Response(null, { status: 204 }),
  });
}

const dock = () => within(screen.getByRole('navigation', { name: 'Screens' }));
/**
Finds in the page's dock: the frame drawn while the pages are on their way
has no page in its dock, and gives way to the page's own.
*/
const findInDock = (...query: Parameters<ReturnType<typeof dock>['getByRole']>) =>
  waitFor(() => {
    expect(dock().getAllByRole('link').length).toBeGreaterThan(0);
    return dock().getByRole(...query);
  });

describe('the shell and who sees a page', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('leaves a page the server keeps from the wall out of the dock, and its address is no page', async () => {
    server(wall, () => false);
    renderUi(<App />, { route: '/money' });
    expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeVisible();
    expect(screen.queryByText("This month's budget")).toBeNull();
  });

  it('draws the dock from the pages the server sends, for the wall and for a child', async () => {
    server(child, () => false);
    renderUi(<App />, { route: '/today' });
    expect(await findInDock('link', { name: 'Today' })).toBeVisible();
    await waitFor(() => {
      expect(dock().queryByRole('link', { name: 'Money' })).toBeNull();
    });
    // A module the server did not name is left as it is.
    expect(dock().getByRole('link', { name: 'Calendar' })).toBeVisible();
  });

  it.each([
    ['a parent', parent, ['/admin/*'], true],
    ['a bare wall', wall, ['/admin/*'], true],
    ['a kid', child, [], false],
  ])(
    '%s: Admin is in the dock only when the server sends the page',
    async (_who, who, pages, isShown) => {
      server(who, () => false);
      // A new stub replaces every route, so the session is said again.
      stubApi({
        'GET /session': () => who(),
        'GET /people': () => personList(),
        'GET /themes': () => themes({ themes: [] }),
        'GET /notices': () => ({ notices: [] }),
        'GET /boards/{key}': () => board(),
        'GET /modules': () =>
          moduleList({
            modules: [
              moduleEntry({
                id: 'today',
                name: 'Today',
                about: '',
                isEnabled: true,
                isCore: true,
                pages: ['/today'],
              }),
              moduleEntry({
                id: 'admin',
                name: 'Admin',
                about: '',
                isEnabled: true,
                isCore: true,
                pages,
              }),
            ],
          }),
      });
      renderUi(<App />, { route: '/today' });
      expect(await findInDock('link', { name: 'Today' })).toBeVisible();
      if (isShown) {
        expect(await findInDock('link', { name: 'Admin' })).toHaveAttribute('href', '/admin');
      } else {
        await waitFor(() => {
          expect(dock().queryByRole('link', { name: 'Admin' })).toBeNull();
        });
      }
    },
  );

  it('opens the page for a reader the server sends it to', async () => {
    server(parent, () => true);
    renderUi(<App />, { route: '/money' });
    expect(await screen.findByRole('heading', { name: 'Money · December' })).toBeVisible();
    expect(dock().getByRole('link', { name: 'Money' })).toBeVisible();
    expect(await screen.findByRole('list', { name: 'Budget by category' })).toBeVisible();
  });

  it('gives a parent the whole wall from their PIN, and takes it back when they sign out', async () => {
    let who = wall;
    server(
      () => who(),
      () => who === parent,
    );
    renderUi(<App />, { route: '/today' });
    await userEvent.click(await screen.findByRole('button', { name: "A parent's PIN" }));
    expect(dock().queryByRole('link', { name: 'Money' })).toBeNull();
    const gate = await screen.findByRole('dialog', {
      name: "A parent's PIN",
    });
    who = parent;
    for (const digit of ['1', '2', '3', '4']) {
      await userEvent.click(within(gate).getByRole('button', { name: digit }));
    }
    await userEvent.click(within(gate).getByRole('button', { name: 'OK' }));
    expect(await findInDock('link', { name: 'Money' })).toBeVisible();

    who = wall;
    await userEvent.click(screen.getByRole('button', { name: 'Done' }));
    expect(await screen.findByRole('button', { name: "A parent's PIN" })).toBeVisible();
    expect(dock().queryByRole('link', { name: 'Money' })).toBeNull();
  });
});

/**
The server as Fi's phone sees it, writing down every board and every
family-budget read. Every module is on, so every module's sheet is mounted
as it is in the app.
*/
function asFiOnHerPhone() {
  const boards: string[] = [];
  const budget = vi.fn(() => moneyBudget());
  stubApi({
    'GET /session': () => child(),
    'GET /modules': () => said(true),
    'GET /people': () => personList(),
    'GET /themes': () => themes({ themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /boards/{key}': ({ path }) => {
      boards.push(path['key'] ?? '');
      return board();
    },
    'GET /money/budget': budget,
    'GET /money/kid': () => moneyKid(),
  });
  return { boards, budget };
}

describe("a kid's own Money page in the whole app", () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it("asks for Fi's own board and never the parents' board or the family budget", async () => {
    const asked = asFiOnHerPhone();
    renderUi(<App />, { route: '/money' });
    expect(await screen.findByRole('heading', { name: "Fi's money" })).toBeVisible();
    expect(await screen.findByText('A little behind')).toBeVisible();
    expect(asked.boards).toEqual(['money.kid.3']);
    expect(asked.budget).not.toHaveBeenCalled();
  });
});

describe('one main landmark', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it.each([
    ['a board page', '/today', { role: 'navigation', name: 'Screens' }],
    ['Page not found', '/nowhere', { role: 'heading', name: 'Page not found' }],
    ['a made board that is gone', '/boards/gone', { role: 'heading', name: 'Page not found' }],
  ] as const)('is drawn once on %s', async (_name, route, drawn) => {
    server(wall, () => false);
    renderUi(<App />, { route });
    expect(await screen.findByRole(drawn.role, { name: drawn.name })).toBeVisible();
    await waitFor(() => {
      expect(screen.getAllByRole('main')).toHaveLength(1);
    });
    // The dock is a navigation of its own, never the main region itself.
    expect(screen.queryByRole('main', { name: 'Screens' })).toBeNull();
  });

  it('is drawn once on the claim screen', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'none', authenticated: false }),
      'POST /session/claim': () => refuse(429, 'Wait a moment.'),
    });
    renderUi(<App />, { route: '/today' });
    await waitFor(() => {
      expect(screen.getAllByRole('main')).toHaveLength(1);
    });
  });
});

describe('an away wall', () => {
  it('takes the board and an open sheet down and shows only the clock', async () => {
    let isAway = false;
    server(
      () => session({ kind: 'device', canAdmin: false, away: isAway }),
      () => false,
    );
    const { client } = renderUi(<App />, { route: '/today?sheet=chores.addJob&subject=' });
    expect(await screen.findByRole('dialog')).toBeVisible();
    expect(await findInDock('link', { name: 'Today' })).toBeVisible();
    isAway = true;
    await client.invalidateQueries({ queryKey: qk.session.all() });
    expect(await screen.findByRole('region', { name: 'Idle wall' })).toBeVisible();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(screen.queryByRole('navigation', { name: 'Screens' })).toBeNull();
  });
});
