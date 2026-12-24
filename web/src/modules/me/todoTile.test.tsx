import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { personTodoList, todo, todoList, todoNotice, todoResult } from '@/test/wireFixtures';
import { defineModule } from '@/shared/board';
import type { Module } from '@/shared/board';
import { meModule } from './module';

// A module the reader's registry holds, for a notice that says where it came from by name.
const chores = defineModule({ id: 'chores', name: 'Chores' });

// The seed family is Alex 1, Jo 2, Fi 3 and Wren 4. The page is Fi's.
const PAGE = 3;

const overdue = todo({
  id: '1',
  title: 'Return library books',
  personId: PAGE,
  due: 'late',
  source: 'task',
  dueOn: '2026-12-21',
  givenBy: 2,
});
const today = todo({ id: '2', title: 'Feed the dogs', personId: PAGE, due: 'today' });
const goal = todo({
  source: 'goal',
  id: '7',
  title: 'Read 20 pages',
  personId: PAGE,
  due: 'today',
});
const done = todo({ id: '9', title: 'Make my bed', personId: PAGE, done: true });
const later = todo({
  id: '3',
  title: 'Pack for camp',
  personId: PAGE,
  due: 'later',
  source: 'task',
  dueOn: '2026-12-28',
});

const full = personTodoList({
  // The server's number, deliberately not the count of rows.
  left: 9,
  overdue: [overdue],
  today: [today, goal],
  notices: [todoNotice({ id: 5, title: '2 to buy', count: 2 })],
  comingUp: [later],
});

function show(options: {
  list?: ReturnType<typeof personTodoList> | null;
  who?: 'parent' | 'kid' | 'wall';
  at?: string;
  more?: Parameters<typeof renderModule>[1]['api'];
  beside?: readonly Module[];
}) {
  const {
    list = full,
    who = 'parent',
    at = `/me/${String(PAGE)}`,
    more = {},
    beside = [],
  } = options;
  const ticks: string[] = [];
  const unticks: string[] = [];
  renderModule(meModule, {
    at,
    who,
    beside,
    api: {
      'GET /todos': () =>
        todoList({ items: [overdue, today, goal, later, done], ...(list && { list }) }),
      'PUT /todos/{source}/{id}/done': ({ path }) => {
        ticks.push(`${path['source'] ?? ''}:${path['id'] ?? ''}`);
        return todoResult();
      },
      'DELETE /todos/{source}/{id}/done': ({ path }) => {
        unticks.push(`${path['source'] ?? ''}:${path['id'] ?? ''}`);
        return todoResult();
      },
      ...more,
    },
  });
  return { ticks, unticks };
}

const OPEN = `/me/${String(PAGE)}?sheet=me.todo&subject=${String(PAGE)}`;

describe('the To do tile', () => {
  it('shows the server number, never a count of its rows', async () => {
    show({});
    const title = await screen.findByText('To do');
    const tile = title.closest('[data-tile]');
    if (!(tile instanceof HTMLElement)) throw new TypeError('no tile');
    // Three to-do rows and one notice are listed; the number is the server's 9.
    expect(within(tile).getByText('9')).toBeVisible();
  });

  it.each([
    { title: 'Return library books', where: 'To-do · Overdue' },
    { title: 'Feed the dogs', where: 'Chore · Today' },
    { title: 'Read 20 pages', where: 'Goal · Today' },
    { title: '2 to buy', where: 'Notice' },
  ])('says where $title came from', async ({ title, where }) => {
    show({});
    const found = await screen.findByText(title);
    const row = found.closest('[role="listitem"]');
    if (!(row instanceof HTMLElement)) throw new TypeError('no row');
    expect(within(row).getByText(where)).toBeVisible();
  });

  it('lists overdue, then today, then notices, then done, and leaves coming up out', async () => {
    show({});
    await screen.findByText('Feed the dogs');
    const rows = within(screen.getByRole('list', { name: 'To do' })).getAllByRole('listitem');
    const titles = [
      'Return library books',
      'Feed the dogs',
      'Read 20 pages',
      '2 to buy',
      'Make my bed',
    ];
    expect(rows.map((row) => titles.find((title) => row.textContent.startsWith(title)))).toEqual(
      titles,
    );
    expect(screen.queryByText('Pack for camp')).toBeNull();
  });

  it('ticks through the same write as every other list', async () => {
    const { ticks } = show({});
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    await waitFor(() => {
      expect(ticks).toEqual(['chore:2']);
    });
  });

  it.each([
    { name: 'nothing at all', list: personTodoList() },
    { name: 'only coming up', list: personTodoList({ comingUp: [later] }) },
  ])('reads "Nothing left today." with $name left', async ({ list }) => {
    show({ list });
    expect(await screen.findByText('Nothing left today.')).toBeVisible();
  });

  it("says the server's sentence when the list is refused", async () => {
    show({ more: { 'GET /todos': () => refuse(403, 'Ask a parent.') } });
    expect(await screen.findByText('Ask a parent.')).toBeVisible();
  });

  it('draws its tile, with no rows, when the server sends no list', async () => {
    show({ list: null });
    expect(await screen.findByText('To do')).toBeVisible();
    expect(screen.queryByRole('checkbox')).toBeNull();
    expect(screen.queryByText('Nothing left today.')).toBeNull();
  });

  it('draws nothing private the server did not send at the bare wall', async () => {
    show({ who: 'wall', list: personTodoList({ left: 1, today: [today] }) });
    expect(await screen.findByText('Feed the dogs')).toBeVisible();
    expect(screen.queryByText('2 to buy')).toBeNull();
  });
});

describe('what is done today', () => {
  it('is under Done in the sheet, outside the count, and unticks', async () => {
    const { unticks } = show({ at: OPEN });
    // The sheet is drawn again once the family is named: take it once its rows are in.
    const group = await screen.findByRole('region', { name: 'Done' });
    const box = within(group).getByRole('checkbox', { name: /Make my bed/ });
    expect(box).toBeChecked();
    await userEvent.click(box);
    await waitFor(() => {
      expect(unticks).toEqual(['chore:9']);
    });
  });

  it('stays out of the number on the tile, and a list with only done things is still empty', async () => {
    show({ list: personTodoList({ left: 0 }) });
    expect(await screen.findByText('Nothing left today.')).toBeVisible();
    const heading = await screen.findByText('To do');
    const tile = heading.closest('[data-tile]');
    if (!(tile instanceof HTMLElement)) throw new TypeError('no tile');
    expect(within(tile).getByRole('checkbox', { name: /Make my bed/ })).toBeChecked();
    expect(within(tile).queryByText('1')).toBeNull();
  });
});

describe('who gave it', () => {
  it('names the face on a given row', async () => {
    show({});
    expect(await screen.findByRole('img', { name: 'from Jo' })).toBeVisible();
  });
});

describe('the list sheet', () => {
  it('opens from the tile and holds the groups whole, then coming up, not counted', async () => {
    show({});
    await userEvent.click(await screen.findByRole('button', { name: /Open To do|To do/ }));
    const sheet = await screen.findByRole('dialog');
    expect(within(sheet).getByRole('heading', { name: "Fi's to do" })).toBeVisible();
    for (const heading of ['Overdue', 'Today', 'Notices', 'Coming up']) {
      expect(within(sheet).getByRole('heading', { name: heading })).toBeVisible();
    }
    expect(within(sheet).getByText('Not counted in what is left')).toBeVisible();
    expect(within(sheet).getByText('Pack for camp')).toBeVisible();
    expect(within(sheet).getByText(/from Jo/)).toBeVisible();
  });

  it('puts Add at the top, above the groups', async () => {
    show({ at: OPEN });
    const add = await screen.findByRole('textbox', { name: 'New to-do' });
    const sheet = screen.getByRole('dialog');
    const first = within(sheet).getByRole('heading', { name: 'Overdue' });
    expect(add.compareDocumentPosition(first) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('asks the server only once it is open, and ticks', async () => {
    const { ticks } = show({ at: OPEN });
    const box = await screen.findByRole('checkbox', { name: /Pack for camp/ });
    await userEvent.click(box);
    await waitFor(() => {
      expect(ticks).toEqual(['task:3']);
    });
  });
});

/**
The sheet opened by the address, once it shows `text`: it is drawn again when
the family is named, so the first one found may be gone.
*/
function sheetWith(text: string) {
  return waitFor(() => {
    const open = screen.getByRole('dialog');
    within(open).getByText(text);
    return open;
  });
}

describe('what the server says about a notice and a done to-do', () => {
  it.each([
    {
      name: 'a notice from a module the registry does not hold says Notice, not its id, then its detail',
      notice: todoNotice({
        id: 6,
        title: 'Paper is low',
        module: 'meals',
        detail: 'Ask at the store',
        level: 'urgent',
      }),
      knows: false,
      says: 'Notice · Ask at the store',
    },
    {
      name: 'a notice from a known module says its name, then its detail',
      notice: todoNotice({
        id: 8,
        title: 'Paper is low',
        module: 'chores',
        detail: 'Ask at the store',
        level: 'urgent',
      }),
      knows: true,
      says: 'Chores · Ask at the store',
    },
    {
      name: 'a notice from a known module with no detail says only its name',
      notice: todoNotice({ id: 9, title: 'Paper is low', module: 'chores', detail: '' }),
      knows: true,
      says: 'Chores',
    },
    {
      name: 'a notice with no detail from an unknown module says only Notice',
      notice: todoNotice({ id: 7, title: 'Soap is low', detail: '' }),
      knows: false,
      says: 'Notice',
    },
  ])('$name', async ({ notice, says, knows }) => {
    show({
      beside: knows ? [chores] : [],
      list: personTodoList({ left: 2, notices: [notice] }),
      at: OPEN,
    });
    const sheet = await sheetWith(notice.title);
    const title = within(sheet).getByText(notice.title);
    const row = title.closest('div');
    if (!row?.parentElement) throw new TypeError('no row');
    expect(within(row.parentElement).getByText(says)).toBeVisible();
  });

  it.each([
    {
      name: 'someone else ticked it',
      done: { doneBy: 2, doneAt: '2026-12-14T15:30:00Z' },
      says: 'To-do · Done by Jo, 9:30 AM',
    },
    {
      name: 'the person ticked it, at a time',
      done: { doneBy: PAGE, doneAt: '2026-12-14T15:30:00Z' },
      says: 'To-do · Done, 9:30 AM',
    },
    { name: 'the source records neither', done: {}, says: 'To-do · Done' },
  ])('says who and when when $name', async ({ done, says }) => {
    const ticked = todo({
      id: '9',
      title: 'Make my bed',
      personId: PAGE,
      done: true,
      source: 'task',
      ...done,
    });
    show({
      at: OPEN,
      more: { 'GET /todos': () => todoList({ items: [ticked], list: personTodoList() }) },
    });
    const sheet = await sheetWith(says);
    expect(within(sheet).getByText(says)).toBeVisible();
  });
});
