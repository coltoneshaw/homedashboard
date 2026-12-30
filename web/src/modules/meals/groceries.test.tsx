import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { groceryItem, groceryList, groceryLists, listsCleared } from '@/test/wireFixtures';
import type { ListItem } from '@/lib/wire';
import { mealsModule } from './module';

// The default clock is Monday, December 14, 2026. Alex's PIN is 4821.
const start: ListItem[] = [
  groceryItem({ id: 1, name: 'Milk', amount: '2', unit: 'gal', canRemove: true }),
  groceryItem({ id: 2, name: 'Buns', label: 'Costco', note: 'brioche', day: '2026-12-15' }),
  groceryItem({ id: 3, name: 'Eggs', isDone: true, canRemove: true }),
];

/**
A server that keeps the list. `needsPin` makes clearing ask a bare wall for a parent's PIN.
*/
function groceryServer({
  needsPin = false,
  items = start,
}: { needsPin?: boolean; items?: ListItem[] } = {}) {
  let list = [...items];
  const writes: string[] = [];
  const pins: (string | null)[] = [];
  const api: Stubs = {
    'GET /meals/plan': planStub({ 0: recipeDay() }),
    'GET /lists': () => groceryLists(list),
    'GET /lists/{id}': () => groceryList(list),
    'POST /lists/{id}/items': ({ body }) => {
      writes.push(`POST ${JSON.stringify(body)}`);
      const item = groceryItem({ id: 9, ...body });
      list = [...list, item];
      return item;
    },
    'PUT /lists/{id}/items/{itemId}/done': ({ path }) => {
      writes.push(`PUT ${path['itemId'] ?? ''} done`);
      list = list.map((item) =>
        String(item.id) === path['itemId'] ? { ...item, isDone: true } : item,
      );
    },
    'DELETE /lists/{id}/items/{itemId}/done': ({ path }) => {
      writes.push(`DELETE ${path['itemId'] ?? ''} done`);
      list = list.map((item) =>
        String(item.id) === path['itemId'] ? { ...item, isDone: false } : item,
      );
    },
    'DELETE /lists/{id}/items/{itemId}': ({ path }) => {
      writes.push(`DELETE ${path['itemId'] ?? ''}`);
      list = list.filter((item) => String(item.id) !== path['itemId']);
    },
    'DELETE /lists/{id}/done': ({ headers }) => {
      if (needsPin) {
        const pin = headers.get('X-Parent-Pin');
        pins.push(pin);
        if (pin === null) return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
        if (pin !== '4821') return refuse(401, 'Wrong PIN. 3 tries left.');
      }
      writes.push('DELETE done');
      list = list.filter((item) => !item.isDone);
      return listsCleared();
    },
  };
  return { api, writes, pins };
}

function show(api: Stubs, who: 'parent' | 'wall' | 'kid' = 'parent') {
  renderModule(mealsModule, { at: '/meals', api, who });
}

async function openAdd() {
  const [first] = await screen.findAllByRole('button', { name: 'Add something' });
  if (!first) throw new Error('no Add something button');
  await userEvent.click(first);
}

describe('the grocery list', () => {
  it('shows what the server has: amounts, notes, the day it is for, the store and the count', async () => {
    show(groceryServer().api);
    expect(await screen.findByRole('checkbox', { name: /Milk/ })).toBeVisible();
    expect(screen.getByText('2 gal')).toBeVisible();
    expect(screen.getByText('brioche, for tue')).toBeVisible();
    expect(screen.getByText('Costco')).toBeVisible();
    expect(screen.getByText('2 to get')).toBeVisible();
  });

  it.each([
    { name: 'a nothing list', items: [], words: 'Nothing on the list' },
    { name: 'a list all got', items: [groceryItem({ isDone: true })], words: 'All got' },
  ])('$name', async ({ items, words }) => {
    show(groceryServer({ items }).api);
    expect(await screen.findByText(words)).toBeVisible();
  });

  it('says so when the list will not load', async () => {
    const { api } = groceryServer();
    show({ ...api, 'GET /lists/{id}': () => refuse(500, 'Down.') });
    expect(await screen.findByText('Could not load the grocery list')).toBeVisible();
  });

  it('shows nothing when a parent hid the list from this reader', async () => {
    const { api } = groceryServer();
    let isAsked = false;
    show(
      {
        ...api,
        'GET /lists': () => {
          isAsked = true;
          return groceryLists(null);
        },
      },
      'kid',
    );
    await waitFor(() => {
      expect(isAsked).toBe(true);
    });
    await waitFor(() => {
      expect(screen.queryByText(/loading/i)).toBeNull();
    });
    expect(screen.queryByRole('checkbox')).toBeNull();
    expect(screen.queryByText('Could not load the grocery list')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Add something' })).toBeNull();
  });

  it.each([
    { name: 'ticks an open item', item: /Milk/, sent: 'PUT 1 done', left: '1 to get' },
    { name: 'puts a ticked item back', item: /Eggs/, sent: 'DELETE 3 done', left: '3 to get' },
  ])('$name', async ({ item, sent, left }) => {
    const server = groceryServer();
    show(server.api, 'kid');
    await userEvent.click(await screen.findByRole('checkbox', { name: item }));
    expect(await screen.findByText(left)).toBeVisible();
    expect(server.writes).toEqual([sent]);
  });

  it.each([
    { name: 'a kid', who: 'kid' as const },
    { name: 'a bare wall', who: 'wall' as const },
  ])('$name sees Remove only on the items the server says they may', async ({ who }) => {
    show(groceryServer().api, who);
    await screen.findByRole('checkbox', { name: /Milk/ });
    expect(screen.getByRole('button', { name: 'Remove Milk' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Remove Buns' })).toBeNull();
  });

  it('puts Remove inside its own row, at the end', async () => {
    show(groceryServer().api);
    const milk = await screen.findByRole('checkbox', { name: /Milk/ });
    const remove = screen.getByRole('button', { name: 'Remove Milk' });
    let row = remove.parentElement;
    while (row && !row.contains(milk)) row = row.parentElement;
    expect(row).not.toContainElement(screen.getByRole('checkbox', { name: /Buns/ }));
    expect(row?.lastElementChild).toContainElement(remove);
  });

  it('removes an item', async () => {
    const server = groceryServer();
    show(server.api);
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Milk' }));
    await waitFor(() => {
      expect(screen.queryByRole('checkbox', { name: /Milk/ })).toBeNull();
    });
    expect(server.writes).toEqual(['DELETE 1']);
  });

  it.each([
    { name: 'the same tap twice', second: 'checkbox' as const, name2: /Milk/ },
    {
      name: 'a remove while a tick is on its way',
      second: 'button' as const,
      name2: 'Remove Milk',
    },
  ])('sends one write for $name', async ({ second, name2 }) => {
    const server = groceryServer();
    const slow = server.api['PUT /lists/{id}/items/{itemId}/done'];
    const list = server.api['GET /lists/{id}'];
    if (!list) throw new Error('the server has no list');
    let release: (() => void) | undefined;
    // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
    const answer = new Promise<void>((resolve) => {
      release = resolve;
    });
    let reads = 0;
    show({
      ...server.api,
      'GET /lists/{id}': (given) => {
        reads += 1;
        return list(given);
      },
      'PUT /lists/{id}/items/{itemId}/done': async (given) => {
        await answer;
        return slow?.(given);
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Milk/ }));
    const before = reads;
    await userEvent.click(screen.getByRole(second, { name: name2 }));
    release?.();
    // The list is read again once the tick is answered: the second tap had its chance by then.
    await waitFor(() => {
      expect(reads).toBeGreaterThan(before);
    });
    expect(server.writes).toEqual(['PUT 1 done']);
  });
});

describe('adding something', () => {
  it.each([
    {
      name: 'a name only',
      fill: { Name: 'Bread' },
      sent: 'POST {"name":"Bread"}',
    },
    {
      name: 'the whole of it',
      fill: { Name: 'Rice', 'How many': '1.5', Unit: 'kg', Store: 'Costco' },
      sent: 'POST {"name":"Rice","amount":"1.5","unit":"kg","label":"Costco"}',
    },
  ])('$name', async ({ fill, sent }) => {
    const server = groceryServer();
    show(server.api, 'kid');
    await openAdd();
    const form = await screen.findByRole('dialog', { name: 'Add something' });
    for (const [label, text] of Object.entries(fill)) {
      await userEvent.type(within(form).getByRole('textbox', { name: new RegExp(label) }), text);
    }
    await userEvent.click(within(form).getByRole('button', { name: 'Add something' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Add something' })).toBeNull();
    });
    expect(server.writes).toEqual([sent]);
    expect(await screen.findByRole('checkbox', { name: new RegExp(fill.Name) })).toBeVisible();
  });

  it("shows the server's words when the list is full and keeps the form open", async () => {
    const { api } = groceryServer();
    show({ ...api, 'POST /lists/{id}/items': () => refuse(409, 'The list is full.') }, 'kid');
    await openAdd();
    const form = await screen.findByRole('dialog', { name: 'Add something' });
    await userEvent.type(within(form).getByRole('textbox', { name: /Name/ }), 'Bread');
    await userEvent.click(within(form).getByRole('button', { name: 'Add something' }));
    expect(await within(form).findByText('The list is full.')).toBeVisible();
  });
});

describe('clearing what is ticked', () => {
  it.each([
    { name: 'a parent', who: 'parent' as const, needsPin: false, pins: [] },
    {
      name: 'a bare wall, with the PIN',
      who: 'wall' as const,
      needsPin: true,
      pins: [null, '4821'],
    },
  ])('$name clears after the question', async ({ who, needsPin, pins }) => {
    const server = groceryServer({ needsPin });
    show(server.api, who);
    await userEvent.click(await screen.findByRole('button', { name: 'Clear ticked' }));
    const ask = await screen.findByRole('dialog', { name: 'Clear everything that is ticked?' });
    expect(server.writes).toEqual([]);
    await userEvent.click(within(ask).getByRole('button', { name: 'Clear ticked' }));
    if (needsPin) {
      const pad = await screen.findByRole('dialog', { name: "A parent's PIN" });
      for (const digit of '4821')
        await userEvent.click(within(pad).getByRole('button', { name: digit }));
      await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
    }
    await waitFor(() => {
      expect(screen.queryByRole('checkbox', { name: /Eggs/ })).toBeNull();
    });
    expect(server.writes).toEqual(['DELETE done']);
    expect(server.pins).toEqual(pins);
  });

  it('keeps them when the question is turned down', async () => {
    const server = groceryServer();
    show(server.api);
    await userEvent.click(await screen.findByRole('button', { name: 'Clear ticked' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Keep them' }));
    expect(server.writes).toEqual([]);
    expect(screen.getByRole('checkbox', { name: /Eggs/ })).toBeVisible();
  });

  it('is not offered to a kid', async () => {
    show(groceryServer().api, 'kid');
    await screen.findByRole('checkbox', { name: /Eggs/ });
    expect(screen.queryByRole('button', { name: 'Clear ticked' })).toBeNull();
  });
});

async function closePad() {
  const pad = await screen.findByRole('dialog', { name: /PIN/ });
  // The pad's cross: Mantine draws it with no name of its own.
  const cross = pad.querySelector<HTMLButtonElement>('.mantine-Modal-close');
  if (!cross) throw new Error('the pad has no cross');
  await userEvent.click(cross);
  await waitFor(() => {
    expect(screen.queryByRole('dialog', { name: /PIN/ })).toBeNull();
  });
}

describe('when the server says no', () => {
  it.each([
    {
      name: 'a tick that is refused',
      route: 'PUT /lists/{id}/items/{itemId}/done' as const,
      answer: () => refuse(409, 'That already changed.'),
      item: /Milk/,
      isTicked: false,
      words: 'That already changed.',
      hasPad: false,
    },
    {
      name: 'an untick that is refused',
      route: 'DELETE /lists/{id}/items/{itemId}/done' as const,
      answer: () => refuse(409, 'That already changed.'),
      item: /Eggs/,
      isTicked: true,
      words: 'That already changed.',
      hasPad: false,
    },
    {
      name: 'a tick on a locked screen, the pad put away',
      route: 'PUT /lists/{id}/items/{itemId}/done' as const,
      answer: () => refuse(423, "This screen is locked. It needs a parent's PIN."),
      item: /Milk/,
      isTicked: false,
      words: undefined,
      hasPad: true,
    },
  ])(
    "$name shows the server's words, or none for a closed pad, and leaves the row as it was",
    async (row) => {
      const { api } = groceryServer();
      show({ ...api, [row.route]: row.answer }, row.hasPad ? 'wall' : 'kid');
      await userEvent.click(await screen.findByRole('checkbox', { name: row.item }));
      if (row.hasPad) await closePad();
      if (row.words === undefined) {
        expect(screen.queryByText(/needs a parent/)).toBeNull();
      } else expect(await screen.findByText(row.words)).toBeVisible();
      const box = screen.getByRole('checkbox', { name: row.item });
      if (row.isTicked) expect(box).toBeChecked();
      else expect(box).not.toBeChecked();
    },
  );

  it('refuses a name the server will not take, with the form kept open', async () => {
    const { api } = groceryServer();
    show({ ...api, 'POST /lists/{id}/items': () => refuse(422, 'Give it a name.') }, 'kid');
    await openAdd();
    const form = await screen.findByRole('dialog', { name: 'Add something' });
    await userEvent.type(within(form).getByRole('textbox', { name: /Name/ }), 'Bread');
    await userEvent.click(within(form).getByRole('button', { name: 'Add something' }));
    expect(await within(form).findByText('Give it a name.')).toBeVisible();
    expect(screen.queryByRole('checkbox', { name: /Bread/ })).toBeNull();
  });

  it('holds back a zero and a long name before anything is sent', async () => {
    const server = groceryServer();
    show(server.api, 'kid');
    await openAdd();
    const form = await screen.findByRole('dialog', { name: 'Add something' });
    await userEvent.type(within(form).getByRole('textbox', { name: /Name/ }), 'x'.repeat(90));
    expect(within(form).getByRole('textbox', { name: /Name/ })).toHaveValue('x'.repeat(80));
    await userEvent.type(within(form).getByRole('textbox', { name: /How many/ }), '0');
    await userEvent.click(within(form).getByRole('button', { name: 'Add something' }));
    expect(await within(form).findByText('Use a number above 0, like 2 or 1.5.')).toBeVisible();
    expect(server.writes).toEqual([]);
  });

  it('clears nothing on a wrong PIN and a closed pad, and says nothing more', async () => {
    const server = groceryServer({ needsPin: true });
    show(server.api, 'wall');
    await userEvent.click(await screen.findByRole('button', { name: 'Clear ticked' }));
    const ask = await screen.findByRole('dialog', { name: 'Clear everything that is ticked?' });
    await userEvent.click(within(ask).getByRole('button', { name: 'Clear ticked' }));
    const pad = await screen.findByRole('dialog', { name: "A parent's PIN" });
    for (const digit of '1111')
      await userEvent.click(within(pad).getByRole('button', { name: digit }));
    await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
    expect(await within(pad).findByText('Wrong PIN. 3 tries left.')).toBeVisible();
    await closePad();
    expect(within(ask).queryByText('This needs a parent.')).toBeNull();
    expect(server.writes).toEqual([]);
    expect(screen.getByRole('checkbox', { name: /Eggs/ })).toBeVisible();
    await userEvent.click(within(ask).getByRole('button', { name: 'Keep them' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Clear ticked' }));
    const again = await screen.findByRole('dialog', { name: 'Clear everything that is ticked?' });
    expect(within(again).queryByText('This needs a parent.')).toBeNull();
  });

  it('shows only the latest failure: a tap that works takes the old words away', async () => {
    const { api } = groceryServer();
    let isFirst = true;
    show(
      {
        ...api,
        'PUT /lists/{id}/items/{itemId}/done': ({ path }) => {
          if (isFirst) {
            isFirst = false;
            return refuse(409, 'That already changed.');
          }
          return api['PUT /lists/{id}/items/{itemId}/done']?.({ path } as never) ?? undefined;
        },
      },
      'kid',
    );
    await userEvent.click(await screen.findByRole('checkbox', { name: /Milk/ }));
    expect(await screen.findByText('That already changed.')).toBeVisible();
    await userEvent.click(screen.getByRole('checkbox', { name: /Milk/ }));
    await waitFor(() => {
      expect(screen.queryByText('That already changed.')).toBeNull();
    });
  });
});
