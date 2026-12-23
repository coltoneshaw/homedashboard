import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { BoardPage, defineModule } from '@/shared/board';
import { choresStubs } from '@/test/choresHousehold';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule } from '@/test/renderUi';
import { todo, todoList } from '@/test/wireFixtures';
import { meModule } from './module';

// The seed family is Alex 1, Jo 2, Fi 3 and Wren 4. Alex is a parent.
const ALEX = 1;

/*
jsdom has no layout, so this draws one for the list under test alone. Its rows
box has room for `rows` rows (40 each) and, when the "+N more" line is drawn
after it, the line (24) and a gap (8) under them. Nothing else is measured.
*/
function shortList(label: string, rows: number) {
  const room = rows * 40 + 32;
  const isList = (element: Element) =>
    element.getAttribute('role') === 'list' && element.getAttribute('aria-label') === label;
  const rowsRoom = (element: Element) =>
    element.nextElementSibling?.hasAttribute('data-more') === true ? room - 32 : room;
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    if (isList(this)) return rowsRoom(this);
    return this.querySelector(`:scope > [role="list"][aria-label="${CSS.escape(label)}"]`)
      ? room
      : 0;
  });
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const parent = this.parentElement;
    if (parent && isList(parent)) {
      const place = [...parent.children].indexOf(this);
      return { top: place * 40, bottom: place * 40 + 40, height: 40 } as DOMRect;
    }
    if (this.dataset['more'] !== undefined && this.previousElementSibling) {
      const top = rowsRoom(this.previousElementSibling) + 8;
      return { top, bottom: top + 24, height: 24 } as DOMRect;
    }
    const height = isList(this) ? rowsRoom(this) : room;
    return { top: 0, bottom: height, height } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

const titles = ['Call the dentist', 'Return library books', 'Sign the forms', 'Water the plants'];
const items = titles.map((title, at) => todo({ id: String(at + 1), title, personId: ALEX }));
const api = {
  ...choresStubs(),
  ...goalsStubs(),
  'GET /todos': () => todoList({ items }),
};

function Cards() {
  return (
    <BoardPage
      board="cards"
      title="Cards"
      defaults={[
        { id: 'me.person:1', widget: 'me.person', size: '1x1', settings: { personId: ALEX } },
      ]}
    />
  );
}

const cards = defineModule({
  id: 'cards',
  name: 'Cards',
  routes: [{ path: '/cards', Component: Cards }],
});

const tiles = [
  {
    tile: 'Quick to-dos',
    list: 'Quick to-dos',
    show: () => renderModule(meModule, { at: `/me/${String(ALEX)}`, api }),
  },
  {
    tile: "Alex's card",
    list: "Alex's list",
    show: () => renderModule(cards, { at: '/cards', beside: [meModule], api }),
  },
];

describe('a list made short on purpose', () => {
  it.each(
    tiles.flatMap((each) => [
      { ...each, rows: 2 },
      { ...each, rows: 0 },
    ]),
  )(
    '$tile with room for $rows rows shows them whole and counts the rest',
    async ({ list, show, rows }) => {
      shortList(list, rows);
      show();
      const box = await screen.findByRole('list', { name: list });
      await waitFor(() => {
        expect(within(box).queryAllByRole('listitem')).toHaveLength(rows);
      });
      for (const title of titles.slice(0, rows)) expect(within(box).getByText(title)).toBeVisible();
      for (const title of titles.slice(rows)) expect(within(box).queryByText(title)).toBeNull();
      expect(
        screen.getByText(rows === 0 ? '4 to-dos' : `+${String(titles.length - rows)} more`),
      ).toBeVisible();
    },
  );

  it.each(tiles)('the line on $tile opens every row', async ({ list, show }) => {
    shortList(list, 2);
    show();
    const box = await screen.findByRole('list', { name: list });
    await waitFor(() => {
      expect(within(box).queryAllByRole('listitem')).toHaveLength(2);
    });
    await userEvent.click(screen.getByRole('button', { name: 'Show all 4 to-dos' }));
    const all = await screen.findByRole('dialog', { name: 'Everything for Alex today' });
    for (const title of titles) expect(within(all).getByText(title)).toBeVisible();
  });
});

describe('Quick to-dos', () => {
  it('keeps the Add field under a short list', async () => {
    shortList('Quick to-dos', 1);
    renderModule(meModule, { at: `/me/${String(ALEX)}`, api });
    expect(await screen.findByText('+3 more')).toBeVisible();
    expect(screen.getAllByRole('textbox', { name: 'New to-do' })[0]).toBeVisible();
  });
});
