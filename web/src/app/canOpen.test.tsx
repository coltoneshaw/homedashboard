import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useCanOpen, useIsModulesKnown, useModuleSwitches, useRegistry } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import type { Stubs } from '@/test/stubApi';
import { choresStubs } from '@/test/choresHousehold';
import { fitGap, fitLayout, fitLine, fitRow } from '@/test/fitLayout';
import {
  board,
  choreTrip,
  choreTrips,
  goalContainerList,
  idlePhotos,
  groceryItem,
  groceryList,
  groceryLists,
  moduleEntry,
  moduleList,
  person,
  personList,
  session,
  themes,
} from '@/test/wireFixtures';
import type { Module, ModuleList } from '@/lib/wire';
import { qk } from '@/lib/queryKeys';
import { App } from './App';

/**
What the server says a module's pages are for this reader: `closed` names
the manifest paths it keeps from them.
*/
function said(id: string, pages: readonly string[], closed: readonly string[] = []): Module {
  return moduleEntry({
    id,
    name: id,
    about: '',
    isEnabled: true,
    isCore: false,
    pages: pages.filter((page) => !closed.includes(page)),
  });
}

const goals = ['/goals/year', '/goals/reset', '/goals/:personId?'];
const meals = ['/meals', '/stock'];
const chores = ['/chores', '/chores/travel'];

/**
The pages each of three modules has, less those `closed` names.
*/
const pagesWith = (closed: readonly string[] = []): ModuleList =>
  moduleList({
    modules: [
      said('goals', goals, closed),
      said('meals', meals, closed),
      said('chores', chores, closed),
    ],
  });

/**
An answer to `GET /modules` the test gives when it chooses.
*/
function heldList() {
  const gate: { resolve: (list: ModuleList) => void; promise: Promise<ModuleList> } = {
    resolve: () => undefined,
    promise: Promise.resolve(moduleList()),
  };
  gate.promise = new Promise<ModuleList>((resolve) => {
    gate.resolve = resolve;
  });
  return gate;
}

beforeEach(() => {
  // What the server said to this screen before: each test starts with none.
  localStorage.clear();
});

/**
What `useCanOpen` says for `to`, at any moment.
*/
function RawProbe({ to }: { to: string }) {
  return <p>{`${to}: ${useCanOpen(to) ? 'opens' : 'closed'}`}</p>;
}

/**
What `useCanOpen` says for `to`, once the server's list is in: an answer
before then is no answer about the page.
*/
function Probe({ to }: { to: string }) {
  const canOpen = useCanOpen(to);
  const isKnown = useIsModulesKnown();
  const modules = useModuleSwitches().data?.modules;
  if (!isKnown || modules === undefined) return <p>{`${to}: waiting`}</p>;
  return <p>{`${to}: ${canOpen ? 'opens' : 'closed'}`}</p>;
}

describe('useCanOpen', () => {
  it.each([
    { to: '/meals', closed: [], says: 'opens' },
    { to: '/meals#groceries', closed: [], says: 'opens' },
    { to: '/stock?from=tile', closed: [], says: 'opens' },
    { to: '/stock', closed: ['/stock'], says: 'closed' },
    { to: '/chores/travel', closed: ['/chores/travel'], says: 'closed' },
    { to: '/goals/2', closed: [], says: 'opens' },
    { to: '/goals/year', closed: [], says: 'opens' },
    // Closed, though the person route /goals/:personId? would take the address.
    { to: '/goals/year', closed: ['/goals/year'], says: 'closed' },
    { to: '/goals/reset', closed: ['/goals/reset'], says: 'closed' },
    { to: '/goals/2', closed: ['/goals/year'], says: 'opens' },
    // A path no page answers, params and all: no, and nothing thrown.
    { to: '/people/42/edit', closed: [], says: 'closed' },
    { to: '/%E0%A4%A', closed: [], says: 'closed' },
    { to: '', closed: [], says: 'closed' },
  ])('$to with $closed closed: $says', async ({ to, closed, says }) => {
    stubApi({ 'GET /modules': () => pagesWith(closed) });
    renderUi(<Probe to={to} />);
    expect(await screen.findByText(`${to}: ${says}`)).toBeVisible();
  });

  it('says no while the server has not said which pages are this reader’s', async () => {
    const held = heldList();
    stubApi({ 'GET /modules': () => held.promise });
    renderUi(<RawProbe to="/meals" />);
    expect(screen.getByText('/meals: closed')).toBeVisible();
    held.resolve(pagesWith());
    expect(await screen.findByText('/meals: opens')).toBeVisible();
  });

  it('says no when the read of the list failed', async () => {
    stubApi({ 'GET /modules': () => refuse(500, 'Something went wrong.') });
    const { client } = renderUi(<RawProbe to="/meals" />, { isServerless: false });
    await waitFor(() => {
      expect(client.getQueryState(qk.modules.all())?.status).toBe('error');
    });
    expect(screen.getByText('/meals: closed')).toBeVisible();
  });
});

/**
A wall, its family, and what three modules' tiles read. `pages` is what the
server says this reader may open.
*/
function tileServer(pages: () => ModuleList | Response | Promise<ModuleList>): Stubs {
  return {
    'GET /session': () => session({ kind: 'device', deviceKind: 'wall', canAdmin: true }),
    'GET /people': () => personList(),
    'GET /notices': () => ({ notices: [] }),
    'GET /modules': pages,
    'GET /goal-containers': () => goalContainerList({ containers: [], isMoreForParents: false }),
    'GET /meals/stock': () => ({ items: [] }),
    'GET /chores/trips': () =>
      choreTrips({
        trips: [choreTrip({ personId: 1, firstDay: '2026-12-28', lastDay: '2026-12-31' })],
      }),
  };
}

function Tile({ placement }: { placement: Placement }) {
  const { widget } = useRegistry();
  return widget(placement.widget)?.render(placement) ?? null;
}

describe('a tile that opens a page', () => {
  it.each([
    {
      id: 'goals.year',
      size: '4x1',
      page: '/goals/year',
      drawn: 'Our year',
      opens: { role: 'button', name: 'Open Our year full screen' },
    },
    {
      id: 'meals.stock',
      size: '2x2',
      page: '/stock',
      drawn: 'Nothing here',
      opens: { role: 'button', name: 'Open Meals in stock full screen' },
    },
    {
      id: 'chores.travel',
      size: '2x1',
      page: '/chores/travel',
      drawn: 'December 28 to 31',
      opens: { role: 'link', name: 'All trips' },
    },
  ] as const)(
    '$id opens $page only for a reader who may',
    async ({ id, size, page, drawn, opens }) => {
      let closed: readonly string[] = [];
      stubApi(tileServer(() => pagesWith(closed)));
      const placement = { id, widget: id, size };
      const open = renderUi(<Tile placement={placement} />);
      expect(await screen.findByRole(opens.role, { name: opens.name })).toBeVisible();
      open.unmount();

      closed = [page];
      renderUi(<Tile placement={placement} />);
      // The tile is drawn with what it read, and its way into the page is not.
      expect(await screen.findAllByText(drawn)).not.toHaveLength(0);
      await waitFor(() => {
        expect(screen.queryByRole(opens.role, { name: opens.name })).toBeNull();
      });
    },
  );
});

describe('a tile whose list opens a page when it runs over', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it.each([
    { id: 'chores.week', size: '2x1', page: '/chores', more: 'Show all 3 people', left: '+2 more' },
    {
      id: 'meals.groceries',
      size: '4x2',
      page: '/meals',
      more: 'Show all 3 groceries',
      left: '+2 more',
    },
  ] as const)(
    '$id opens $page only for a reader who may',
    async ({ id, size, page, more, left }) => {
      fitLayout(fitRow + fitGap + fitLine);
      let closed: readonly string[] = [];
      stubApi({
        ...tileServer(() => pagesWith(closed)),
        ...choresStubs(),
        'GET /people': () =>
          personList({
            people: [
              person({ id: 2, name: 'Alex' }),
              person({ id: 3, name: 'Jo' }),
              person({ id: 4, name: 'Fi', role: 'kid' }),
            ],
          }),
        'GET /lists': () => groceryLists(),
        'GET /lists/{id}': () =>
          groceryList(
            ['Milk', 'Eggs', 'Rice'].map((name, index) => groceryItem({ id: index + 1, name })),
          ),
      });
      const placement = { id, widget: id, size };
      const open = renderUi(<Tile placement={placement} />);
      expect(await screen.findByRole('button', { name: more })).toBeVisible();
      open.unmount();

      closed = [page];
      renderUi(<Tile placement={placement} />);
      // How many were left out is still said, as words and not a button.
      expect(await screen.findByText(left)).toBeVisible();
      await waitFor(() => {
        expect(screen.queryByRole('button', { name: more })).toBeNull();
      });
    },
  );
});

/**
What Fi may open: Today, nothing of Meals, and Goals but not Our year.
*/
const fiPages = (): ModuleList =>
  moduleList({
    modules: [
      said('today', ['/today']),
      said('meals', meals, ['/meals', '/stock']),
      said('goals', goals, ['/goals/year']),
    ],
  });
describe('the shell before the server says which pages are this reader’s', () => {
  it('draws no page and no Page not found until it answers', async () => {
    const held = heldList();
    stubApi({
      ...tileServer(() => held.promise),
      'GET /themes': () => themes({ themes: [] }),
      'GET /boards/{key}': () => board(),
    });
    renderUi(<App />, { route: '/meals' });
    expect(await screen.findByRole('main', { name: 'Loading' })).toHaveAttribute(
      'aria-busy',
      'true',
    );
    expect(screen.queryByRole('heading', { name: 'Page not found' })).toBeNull();
    expect(screen.queryByRole('heading', { name: 'Meals' })).toBeNull();
    held.resolve(fiPages());
    // Meals is closed to this reader: Page not found, and Meals never drew.
    expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeVisible();
  });
});

describe('Admin while the server says which pages are this reader’s', () => {
  it('starts no read of the wall meanwhile, and is not busy once it answers', async () => {
    const held = heldList();
    // What the wall's dock and clock read: called off when the page came, such a
    // read left Admin marked busy for good.
    const wallReads = vi.fn(() => ({ boards: [] }));
    stubApi({
      ...tileServer(() => held.promise),
      'GET /session': () =>
        session({ kind: 'device', deviceKind: 'wall', canAdmin: true, personId: 1 }),
      'GET /themes': () => themes({ themes: [] }),
      'GET /made-boards': wallReads,
      'GET /idle/photos': () => {
        wallReads();
        return idlePhotos();
      },
    });
    renderUi(<App />, { route: '/admin' });
    expect(await screen.findByRole('main', { name: 'Loading' })).toHaveAttribute(
      'aria-busy',
      'true',
    );
    // A read the frame would start comes once the session and the theme are in:
    // given that long, none is asked for.
    await expect(
      waitFor(
        () => {
          expect(wallReads).toHaveBeenCalled();
        },
        { timeout: 1000 },
      ),
    ).rejects.toThrow();
    held.resolve(pagesWith());
    expect(await screen.findByRole('heading', { name: 'Admin' })).toBeVisible();
    await waitFor(() => {
      expect(document.querySelectorAll('main[aria-busy]')).toHaveLength(0);
    });
  });
});

describe('Page not found', () => {
  it.each([
    { at: '/nowhere', why: 'no page answers it' },
    { at: '/meals', why: 'this reader may not open it' },
    { at: '/boards/gone', why: 'no board was made with that key' },
    // A person with the id "year" is nobody: the closed page, not the person route.
    { at: '/goals/year', why: 'it is closed, though the person route would take it' },
  ])('is a page of the wall when $why, with one way to Today', async ({ at }) => {
    stubApi({
      ...tileServer(() => fiPages()),
      'GET /themes': () => themes({ themes: [] }),
      'GET /boards/{key}': () => board(),
      'GET /made-boards': () => ({ boards: [] }),
      'GET /calendar/events': () => ({ events: [] }),
    });
    renderUi(<App />, { route: at });
    const heading = await screen.findByRole('heading', { level: 1, name: 'Page not found' });
    expect(heading).toBeVisible();
    // A screen reader hears where the link led.
    await waitFor(() => {
      expect(heading).toHaveFocus();
    });
    // The wall's frame: its dock is there, Today in it.
    const dock = within(screen.getByRole('navigation', { name: 'Screens' }));
    expect(await dock.findByRole('link', { name: 'Today' })).toBeVisible();
    // It takes no place from the address: a closed page and one that does not
    // exist light no module and draw no way up, so the two read the same.
    expect(dock.getByRole('link', { name: 'Goals' })).toBeVisible();
    expect(
      dock.queryAllByRole('link').filter((link) => link.getAttribute('aria-current') === 'page'),
    ).toEqual([]);
    expect(screen.queryByRole('navigation', { name: 'You are in' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Back' })).toBeNull();
    await userEvent.click(screen.getByRole('link', { name: 'Go to Today' }));
    await waitFor(() => {
      expect(screen.queryByRole('heading', { name: 'Page not found' })).toBeNull();
    });
  });
});
