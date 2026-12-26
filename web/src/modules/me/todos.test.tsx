import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { personList, session, todo, todoList, todoResult } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { meModule } from './module';

// The seed family is Alex 1, Jo 2, Fi 3 and Wren 4. The page is Fi's card.
const PAGE = 3;

function Harness() {
  return (
    <BoardPage
      board="tilehost"
      title="Host"
      defaults={[
        { id: 'me.person:3', widget: 'me.person', size: '2x1', settings: { personId: PAGE } },
      ]}
    />
  );
}

function BothOwners() {
  return (
    <BoardPage
      board="shared"
      title="Shared"
      defaults={[
        { id: 'me.person:1', widget: 'me.person', size: '2x1', settings: { personId: 1 } },
        { id: 'me.person:2', widget: 'me.person', size: '2x1', settings: { personId: 2 } },
      ]}
    />
  );
}

const sharedHost = defineModule({
  id: 'shared',
  name: 'Shared',
  routes: [{ path: '/shared', Component: BothOwners }],
});

const host = defineModule({
  id: 'tilehost',
  name: 'Host',
  routes: [{ path: '/host', Component: Harness }],
});

const shared = (personId: number) =>
  todo({ source: 'goal', id: '7', title: 'Plan the surprise', personId, due: 'today' });

const items = [
  todo({ id: '11', title: 'Feed the dogs', personId: PAGE }),
  todo({ id: '12', title: 'Make my bed', personId: PAGE, done: true }),
];

interface Calls {
  ticks: { path: Record<string, string>; body: unknown }[];
  unticks: string[];
}

function serve(options: {
  who: 'parent' | 'kid' | 'wall';
  personId?: number;
  list?: ReturnType<typeof todoList>['items'];
  more?: Parameters<typeof renderModule>[1]['api'];
}): Calls {
  const { who, personId, list = items, more = {} } = options;
  const calls: Calls = { ticks: [], unticks: [] };
  renderModule(host, {
    at: '/host',
    beside: [meModule],
    who,
    ...(personId !== undefined && { personId }),
    api: {
      'GET /todos': () => todoList({ items: list }),
      'PUT /todos/{source}/{id}/done': ({ path, body }) => {
        calls.ticks.push({ path, body });
        return todoResult();
      },
      'DELETE /todos/{source}/{id}/done': ({ path }) => {
        calls.unticks.push(`${path['source'] ?? ''}:${path['id'] ?? ''}`);
        return todoResult();
      },
      ...more,
    },
  });
  return calls;
}

describe("a person's to-dos from the server", () => {
  it('draws the list the server sent, and says so when there is nothing', async () => {
    serve({ who: 'parent', list: [] });
    expect(await screen.findByText('Nothing to do today')).toBeVisible();
  });

  it.each([
    {
      name: "a parent on someone else's card names that person",
      who: 'parent' as const,
      personId: 1,
      sent: { personId: PAGE },
    },
    { name: 'a kid names no one', who: 'kid' as const, personId: PAGE, sent: {} },
  ])('$name', async ({ who, personId, sent }) => {
    const calls = serve({ who, personId });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    await waitFor(() => {
      expect(calls.ticks).toEqual([{ path: { source: 'chore', id: '11' }, body: sent }]);
    });
  });

  it("sends nothing from a sibling's card until its owner or a parent is here, then names the owner", async () => {
    // Wren (4) is here; the card is Fi's.
    let here = session({ kind: 'pin', personId: 4, role: 'kid' });
    const calls = serve({
      who: 'kid',
      personId: 4,
      more: {
        'GET /session': () => here,
        'POST /session/pin': () => {
          here = session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
          return here;
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    expect(calls.ticks).toEqual([]);
    expect(within(question).getByText('Fi')).toBeVisible();
    await userEvent.click(within(question).getByText('Alex'));
    const pad = await screen.findByRole('dialog', { name: "Alex's PIN" });
    for (const digit of '1234') {
      await userEvent.click(within(pad).getByRole('button', { name: digit }));
    }
    await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
    await waitFor(() => {
      expect(calls.ticks).toHaveLength(1);
    });
    expect(calls.ticks[0]?.body).toEqual({ personId: PAGE });
  });

  it('names no one on an untick', async () => {
    const calls = serve({ who: 'parent', personId: 1 });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Make my bed/ }));
    await waitFor(() => {
      expect(calls.unticks).toEqual(['chore:12']);
    });
    expect(calls.ticks).toEqual([]);
  });

  it('asks who it is at the bare wall before anything is sent, and a kid names no one', async () => {
    let here = session({ kind: 'device', canAdmin: false });
    const calls = serve({
      who: 'wall',
      more: {
        'GET /session': () => here,
        'POST /session/face': () => {
          here = session({ kind: 'pin', personId: PAGE, role: 'kid' });
          return here;
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    expect(calls.ticks).toEqual([]);
    await userEvent.click(within(question).getByText('Fi'));
    await waitFor(() => {
      expect(calls.ticks).toHaveLength(1);
    });
    expect(calls.ticks[0]?.body).toEqual({});
  });

  it("names the card's person when a parent gives their PIN at the bare wall", async () => {
    let here = session({ kind: 'device', canAdmin: false });
    const calls = serve({
      who: 'wall',
      more: {
        'GET /session': () => here,
        'POST /session/pin': () => {
          here = session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
          return here;
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    await userEvent.click(within(question).getByText('Alex'));
    const pad = await screen.findByRole('dialog', { name: "Alex's PIN" });
    for (const digit of '1234') {
      await userEvent.click(within(pad).getByRole('button', { name: digit }));
    }
    await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
    await waitFor(() => {
      expect(calls.ticks).toHaveLength(1);
    });
    expect(calls.ticks[0]?.body).toEqual({ personId: PAGE });
  });

  it("says the server's sentence when an untick is refused, keeps the row done and does not retry", async () => {
    let asked = 0;
    serve({
      who: 'parent',
      personId: 1,
      more: {
        'DELETE /todos/{source}/{id}/done': () => {
          asked += 1;
          return refuse(409, 'Someone logged this on the goal itself. Void it there.');
        },
      },
    });
    const done = await screen.findByRole('checkbox', { name: /Make my bed/ });
    await userEvent.click(done);
    expect(
      await screen.findByText('Someone logged this on the goal itself. Void it there.'),
    ).toBeVisible();
    expect(screen.getByRole('dialog', { name: 'Not changed' })).toBeVisible();
    expect(screen.getByRole('checkbox', { name: /Make my bed/ })).toBeChecked();
    expect(asked).toBe(1);
  });

  it("says the server's refusal in its words", async () => {
    serve({
      who: 'kid',
      personId: PAGE,
      more: {
        'PUT /todos/{source}/{id}/done': () => refuse(403, 'That job is not yours to tick.'),
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    expect(await screen.findByText('That job is not yours to tick.')).toBeVisible();
    expect(screen.getByRole('dialog', { name: 'Not changed' })).toBeVisible();
  });

  it("shows one shared goal item on each owner's list and ticks it for the list it is on", async () => {
    // One number shared by Alex and Jo: the same id on both lists, done as one.
    const ticks: unknown[] = [];
    let isDone = false;
    renderModule(sharedHost, {
      at: '/shared',
      beside: [meModule],
      who: 'parent',
      personId: 1,
      api: {
        'GET /todos': ({ query }) => {
          const person = Number(new URLSearchParams(String(query)).get('personId'));
          return todoList({ items: [{ ...shared(person), done: isDone }] });
        },
        'PUT /todos/{source}/{id}/done': ({ body }) => {
          ticks.push(body);
          // The number is done for every owner once one tick is in.
          isDone = true;
          return todoResult();
        },
      },
    });
    // Each owner's tile draws once the board has answered: wait for both.
    await waitFor(() => {
      expect(screen.getAllByRole('checkbox', { name: /Plan the surprise/ })).toHaveLength(2);
    });
    const [, jos] = screen.getAllByRole('checkbox', { name: /Plan the surprise/ });
    if (!jos) throw new Error("no row on Jo's list");
    await userEvent.click(jos);
    await waitFor(() => {
      expect(ticks).toEqual([{ personId: 2 }]);
    });
    await waitFor(() => {
      const rows = screen.getAllByRole('checkbox', { name: /Plan the surprise/ });
      for (const row of rows) expect(row).toBeChecked();
    });
    expect(screen.getAllByRole('checkbox', { name: /Plan the surprise/ })).toHaveLength(2);
  });
});

describe("a card's number is the dock's", () => {
  it('reads the people again after a tick, so the number left changes without a reload', async () => {
    let left = 2;
    let reads = 0;
    serve({
      who: 'parent',
      more: {
        'GET /people': () => {
          reads += 1;
          return personList({
            people: personList().people.map((each) =>
              each.id === PAGE ? { ...each, leftCount: left } : each,
            ),
          });
        },
        'PUT /todos/{source}/{id}/done': () => {
          left = 1;
          return todoResult();
        },
      },
    });
    expect(await screen.findByText(/^2 of \d+ left$/)).toBeVisible();
    const before = reads;
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    expect(await screen.findByText(/^1 of \d+ left$/)).toBeVisible();
    expect(reads).toBeGreaterThan(before);
  });

  it("shows the server's number for the person, and lists every row", async () => {
    serve({
      who: 'parent',
      list: [
        todo({ id: '1', title: 'Due today', personId: PAGE, due: 'today' }),
        todo({ id: '2', title: 'Overdue', personId: PAGE, due: 'late' }),
        todo({ id: '3', title: 'Due Friday', personId: PAGE, due: 'later' }),
      ],
      more: {
        'GET /people': () =>
          personList({
            people: personList().people.map((each) =>
              each.id === PAGE ? { ...each, leftCount: 2 } : each,
            ),
          }),
      },
    });
    expect(await screen.findByText(/^2 of \d+ left$/)).toBeVisible();
    expect(screen.getByRole('checkbox', { name: /Due Friday/ })).toBeVisible();
  });
});
