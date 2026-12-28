import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { fitLayout as layout } from '@/test/fitLayout';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { personTodoList, task, taskList, todo, todoList, todoResult } from '@/test/wireFixtures';
import type { Task, TaskChange, TaskInput, Todo } from '@/lib/wire';
import { BoardPage, defineModule } from '@/shared/board';
import { meModule } from './module';

// The seed family is Alex 1 and Jo 2, the parents, and Fi 3 and Wren 4, the kids.
// Alex's PIN is 4821 when the server asks a parent for one write.
const FI = 3;

type Who = 'parent' | 'kid' | 'wall';

interface Sent {
  added: TaskInput[];
  changed: { id: string; body: TaskChange; pin: string | null }[];
  removed: { id: string; pin: string | null }[];
  taskReads: string[];
}

type Answer = Response | Task | Promise<Response | Task>;

interface Server {
  who: Who;
  me?: number;
  at?: string;
  add?: (body: TaskInput) => Answer;
  change?: (pin: string | null) => Response | Task;
  remove?: (pin: string | null) => Response | undefined;
  listed?: Todo[];
}

// Fi's list: a chore, and a task Alex gave her.
function listFor(personId: number, added: readonly TaskInput[]): Todo[] {
  return [
    todo({ id: '11', title: 'Feed the dogs', personId }),
    todo({
      source: 'task',
      id: '5',
      title: 'Pack the library books',
      personId,
      stars: 0,
    }),
    ...added.map((each, index) =>
      todo({ source: 'task', id: String(50 + index), title: each.title, personId, stars: 0 }),
    ),
  ];
}

// A person's page with their To do sheet open: where whoever may add does it.
function sheetOf(personId: number): string {
  return `/me/${String(personId)}?sheet=me.todo&subject=${String(personId)}`;
}

function serve({ who, me, at = sheetOf(FI), add, change, remove, listed }: Server): Sent {
  const sent: Sent = { added: [], changed: [], removed: [], taskReads: [] };
  // Room for one row and the "+N more" line: the rest opens the whole list.
  if (at === '/cards') layout(40 + 8 + 24);
  const kept: TaskInput[] = [];
  renderModule(meModule, {
    at,
    beside: [host],
    who,
    ...(me !== undefined && { personId: me }),
    api: {
      'GET /todos': ({ query }) => {
        const personId = Number(new URLSearchParams(String(query)).get('personId'));
        const items = listed ?? listFor(personId, kept);
        return todoList({ items, list: personTodoList({ left: items.length, today: items }) });
      },
      'PUT /todos/{source}/{id}/done': () => todoResult(),
      'GET /tasks': ({ query }) => {
        sent.taskReads.push(String(query));
        return taskList({ items: [task({ due: '2026-12-28', note: 'Blue bag' })] });
      },
      'POST /tasks': async ({ body }) => {
        sent.added.push(body);
        const answer = await (add?.(body) ?? task({ title: body.title }));
        if (!(answer instanceof Response)) kept.push(body);
        return answer;
      },
      'PATCH /tasks/{id}': ({ path, body, headers }) => {
        const pin = headers.get('X-Parent-Pin');
        sent.changed.push({ id: path['id'] ?? '', body, pin });
        return change?.(pin) ?? task();
      },
      'DELETE /tasks/{id}': ({ path, headers }) => {
        const pin = headers.get('X-Parent-Pin');
        sent.removed.push({ id: path['id'] ?? '', pin });
        return remove?.(pin) ?? new Response(null, { status: 204 });
      },
    },
  });
  return sent;
}

// Fi's card on a board, for adding from the whole list behind her name.
function Card() {
  return (
    <BoardPage
      board="cards"
      title="Cards"
      defaults={[
        { id: 'me.person:3', widget: 'me.person', size: '2x1', settings: { personId: FI } },
      ]}
    />
  );
}

const host = defineModule({
  id: 'cards',
  name: 'Cards',
  routes: [{ path: '/cards', Component: Card }],
});

async function typeAndAdd(title: string, within_ = within(document.body)) {
  const field = await within_.findByRole('textbox', { name: 'New to-do' });
  await userEvent.type(field, title);
  await userEvent.click(within_.getByRole('button', { name: 'Add' }));
  return field;
}

function needed() {
  return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
}

async function tap(pin: string) {
  const pad = await screen.findByRole('dialog', { name: "A parent's PIN" });
  for (const digit of pin) {
    await userEvent.click(within(pad).getByRole('button', { name: digit }));
  }
  await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
}

const who = [
  { name: "a parent on a kid's page adds for the kid", who: 'parent', me: 1, page: FI, sends: FI },
  {
    name: 'a parent on their own page adds for themselves',
    who: 'parent',
    me: 1,
    page: 1,
    sends: 1,
  },
  { name: 'a kid on their own page adds for themselves', who: 'kid', me: FI, page: FI, sends: FI },
  { name: "a kid on a sibling's page has no Add", who: 'kid', me: 4, page: FI, sends: undefined },
  { name: 'the bare wall has no Add', who: 'wall', me: undefined, page: FI, sends: undefined },
] as const;

describe("adding a to-do on a person's page", () => {
  it.each(who)('$name', async ({ who, me, page, sends }) => {
    const sent = serve({ who, ...(me !== undefined && { me }), at: sheetOf(page) });
    // The sheet is drawn again once the family is named: take it once its rows are in.
    const sheet = await waitFor(() => {
      const open = screen.getByRole('dialog');
      within(open).getByRole('checkbox', { name: /Feed the dogs/ });
      return open;
    });
    if (sends === undefined) {
      expect(within(sheet).queryByRole('textbox', { name: 'New to-do' })).not.toBeInTheDocument();
      expect(
        within(sheet).queryByRole('button', { name: 'Edit Pack the library books' }),
      ).not.toBeInTheDocument();
      return;
    }
    const field = await typeAndAdd('Water the plants', within(sheet));
    expect(await within(sheet).findByRole('checkbox', { name: /Water the plants/ })).toBeVisible();
    expect(sent.added).toEqual([{ title: 'Water the plants', personId: sends }]);
    expect(field).toHaveValue('');
  });
});

describe("adding a to-do from a person's card", () => {
  it.each(who.filter((row) => row.page === FI))('$name', async ({ who, me, sends }) => {
    const sent = serve({ who, ...(me !== undefined && { me }), at: '/cards' });
    await userEvent.click(await screen.findByRole('button', { name: /^Show all \d+ to-dos/ }));
    const dialog = await screen.findByRole('dialog', { name: /Fi's day/ });
    if (sends === undefined) {
      expect(within(dialog).queryByRole('textbox', { name: 'New to-do' })).not.toBeInTheDocument();
      return;
    }
    await typeAndAdd('Water the plants', within(dialog));
    await waitFor(() => {
      expect(sent.added).toEqual([{ title: 'Water the plants', personId: sends }]);
    });
  });
});

describe("the server's refusals", () => {
  it.each([
    {
      name: 'fifty open',
      typed: 'One more',
      title: 'One more',
      answer: refuse(409, 'That person has 50 to-dos open. Finish some first.'),
      sentence: 'That person has 50 to-dos open. Finish some first.',
    },
    {
      name: 'an empty title',
      typed: ' '.repeat(3),
      title: '',
      answer: refuse(422, 'Give it a title.'),
      sentence: 'Give it a title.',
    },
    {
      name: 'a kid adding for someone else',
      typed: 'Sneaky',
      title: 'Sneaky',
      answer: refuse(403, 'That is not yours to change.'),
      sentence: 'That is not yours to change.',
    },
  ])(
    'shows $name in its words and keeps what was typed',
    async ({ typed, title, answer, sentence }) => {
      const sent = serve({ who: 'parent', me: 1, add: () => answer.clone() });
      const field = await typeAndAdd(typed);
      expect(await screen.findByText(sentence)).toBeVisible();
      expect(field).toHaveValue(typed);
      expect(sent.added).toEqual([{ title, personId: FI }]);
    },
  );

  it('sends one write for a held Enter and a double tap, and clears only once it is in', async () => {
    let answer: ((value: Task) => void) | undefined;
    // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
    const held = new Promise<Task>((resolve) => {
      answer = resolve;
    });
    const sent = serve({ who: 'parent', me: 1, add: () => held });
    const field = await screen.findByRole('textbox', { name: 'New to-do' });
    await userEvent.type(field, 'Call the vet{Enter}{Enter}{Enter}');
    await userEvent.dblClick(screen.getByRole('button', { name: 'Add' }));
    expect(sent.added).toHaveLength(1);
    expect(field).toHaveValue('Call the vet');
    answer?.(task({ title: 'Call the vet' }));
    await waitFor(() => {
      expect(field).toHaveValue('');
    });
    expect(sent.added).toHaveLength(1);
  });
});

describe('changing and removing a task', () => {
  it('opens a task in a form with its real due day and note, and sends only what changed', async () => {
    const sent = serve({ who: 'parent', me: 1 });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Edit Pack the library books' }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Edit to-do' });
    const title = await within(dialog).findByRole('textbox', { name: 'To-do' });
    expect(sent.taskReads).toEqual(['personId=3']);
    expect(within(dialog).getByRole('textbox', { name: 'Note' })).toHaveValue('Blue bag');
    await userEvent.clear(title);
    await userEvent.type(title, 'Pack the books');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Edit to-do' })).not.toBeInTheDocument();
    });
    expect(sent.changed).toEqual([{ id: '5', body: { title: 'Pack the books' }, pin: null }]);
  });

  it('removes a task only after Delete is confirmed', async () => {
    const sent = serve({ who: 'parent', me: 1 });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Edit Pack the library books' }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Edit to-do' });
    await userEvent.click(await within(dialog).findByRole('button', { name: 'Delete' }));
    const ask = await screen.findByRole('dialog', { name: 'Delete Pack the library books?' });
    expect(sent.removed).toEqual([]);
    await userEvent.click(within(ask).getByRole('button', { name: 'Delete' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Edit to-do' })).not.toBeInTheDocument();
    });
    expect(sent.removed).toEqual([{ id: '5', pin: null }]);
  });

  it("says the server's sentence when a change is refused", async () => {
    serve({ who: 'parent', me: 1, change: () => refuse(409, 'Un-tick it first.') });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Edit Pack the library books' }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Edit to-do' });
    await userEvent.type(await within(dialog).findByRole('textbox', { name: 'Note' }), '!');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('Un-tick it first.')).toBeVisible();
  });

  // A kid may not change or remove a task a parent gave them: the server asks for a parent,
  // lib/api puts up the pad and sends the same write once more with the PIN.
  it.each([
    {
      name: 'a change',
      act: async (dialog: HTMLElement) => {
        await userEvent.type(await within(dialog).findByRole('textbox', { name: 'Note' }), '!');
        await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
      },
      sent: (got: Sent) => got.changed.map((each) => each.pin),
    },
    {
      name: 'a removal',
      act: async (dialog: HTMLElement) => {
        await userEvent.click(await within(dialog).findByRole('button', { name: 'Delete' }));
        const ask = await screen.findByRole('dialog', { name: 'Delete Pack the library books?' });
        await userEvent.click(within(ask).getByRole('button', { name: 'Delete' }));
      },
      sent: (got: Sent) => got.removed.map((each) => each.pin),
    },
  ])("asks for a parent's PIN when a kid makes $name to a parent's task", async ({ act, sent }) => {
    const got = serve({
      who: 'kid',
      me: FI,
      change: (pin) => (pin === '4821' ? task() : needed()),
      remove: (pin) => (pin === '4821' ? undefined : needed()),
    });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Edit Pack the library books' }),
    );
    await act(await screen.findByRole('dialog', { name: 'Edit to-do' }));
    await tap('4821');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Edit to-do' })).not.toBeInTheDocument();
    });
    expect(sent(got)).toEqual([null, '4821']);
  });
});

describe("a person's whole list", () => {
  it.each([
    { name: 'a parent', who: 'parent', me: 1, canEdit: true },
    { name: 'the kid it is for', who: 'kid', me: FI, canEdit: true },
    { name: 'a sibling', who: 'kid', me: 4, canEdit: false },
    { name: 'the bare wall', who: 'wall', me: undefined, canEdit: false },
  ] as const)(
    'shows every row to $name, and the task pencil only to who may change it',
    async ({ who, me, canEdit }) => {
      const sent = serve({ who, ...(me !== undefined && { me }), at: '/cards' });
      await userEvent.click(await screen.findByRole('button', { name: /^Show all \d+ to-dos/ }));
      const dialog = await screen.findByRole('dialog', { name: /Fi's day/ });
      for (const title of [/Feed the dogs/, /Pack the library books/]) {
        expect(within(dialog).getByRole('checkbox', { name: title })).toBeVisible();
      }
      const pencil = within(dialog).queryByRole('button', { name: 'Edit Pack the library books' });
      if (!canEdit) {
        expect(pencil).not.toBeInTheDocument();
        return;
      }
      if (!pencil) throw new Error('no pencil');
      await userEvent.click(pencil);
      expect(await screen.findByRole('dialog', { name: 'Edit to-do' })).toBeVisible();
      expect(sent.taskReads).toEqual(['personId=3']);
    },
  );
});

describe("a person's whole list, grouped by when it is due", () => {
  it('says what the number counts, and sets the rows that are not counted apart', async () => {
    serve({
      who: 'parent',
      me: 1,
      at: '/cards',
      listed: [
        todo({ id: '1', title: 'Feed the dogs', personId: FI, due: 'today' }),
        todo({ id: '2', title: 'Vacuum the stairs', personId: FI, due: 'later' }),
        todo({ id: '3', title: 'Tidy the toy bins', personId: FI, due: 'month' }),
        todo({ id: '4', title: 'Return the book', personId: FI, due: 'late', source: 'task' }),
      ],
    });
    await userEvent.click(await screen.findByRole('button', { name: /^Show all \d+ to-dos/ }));
    const dialog = await screen.findByRole('dialog', { name: /Fi's day/ });
    // The number is the server's (7 for Fi), not a count of the four rows listed.
    expect(within(dialog).getByText('7 of 7 left today')).toBeVisible();
    const sections = within(dialog).getAllByRole('region');
    expect(sections.map((each) => each.getAttribute('aria-label'))).toEqual([
      'Overdue',
      'Today',
      'This week',
      'This month',
    ]);
    expect(sections.map((each) => within(each).queryByText(/, not counted$/) !== null)).toEqual([
      false,
      false,
      true,
      true,
    ]);
    expect(within(sections[2] ?? dialog).getByRole('checkbox', { name: /Vacuum/ })).toBeVisible();
  });

  it('folds what was done before it opened, and keeps a row ticked while open', async () => {
    serve({
      who: 'parent',
      me: 1,
      at: '/cards',
      listed: [
        todo({ id: '1', title: 'Feed the dogs', personId: FI, due: 'today', done: true }),
        todo({ id: '2', title: 'Make my bed', personId: FI, due: 'today' }),
      ],
    });
    await userEvent.click(await screen.findByRole('button', { name: /^Show all \d+ to-dos/ }));
    const dialog = await screen.findByRole('dialog', { name: /Fi's day/ });
    await userEvent.click(await within(dialog).findByRole('checkbox', { name: /Make my bed/ }));
    expect(within(dialog).getByRole('checkbox', { name: /Make my bed/ })).toBeVisible();
    expect(
      within(dialog).queryByRole('checkbox', { name: /Feed the dogs/ }),
    ).not.toBeInTheDocument();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Done today (1)' }));
    expect(within(dialog).getByRole('checkbox', { name: /Feed the dogs/ })).toBeVisible();
  });

  it('leaves out a group with no rows', async () => {
    serve({
      who: 'parent',
      me: 1,
      at: '/cards',
      listed: [
        todo({ id: '1', title: 'Feed the dogs', personId: FI, due: 'today' }),
        todo({ id: '2', title: 'Make my bed', personId: FI, due: 'today' }),
      ],
    });
    await userEvent.click(await screen.findByRole('button', { name: /^Show all \d+ to-dos/ }));
    const dialog = await screen.findByRole('dialog', { name: /Fi's day/ });
    await within(dialog).findByRole('checkbox', { name: /Feed the dogs/ });
    expect(within(dialog).getAllByRole('region')).toHaveLength(1);
  });
});

describe("the plus on a person's card", () => {
  it.each([
    { name: 'a parent has one on the card', who: 'parent', me: 1, pluses: 1 },
    { name: 'a kid has one on their own card', who: 'kid', me: FI, pluses: 1 },
    { name: 'the bare wall has one', who: 'wall', me: undefined, pluses: 1 },
  ] as const)('$name', async ({ who, me, pluses }) => {
    serve({ who, ...(me !== undefined && { me }), at: '/cards' });
    await screen.findByRole('button', { name: /^Show all \d+ to-dos/ });
    expect(screen.queryAllByRole('button', { name: /^Add a to-do for / })).toHaveLength(pluses);
  });

  it('opens the box with that person picked', async () => {
    const sent = serve({ who: 'parent', me: 1, at: '/cards' });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a to-do for Fi' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a to-do' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'To-do' }), 'Sweep');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add' }));
    await waitFor(() => {
      expect(sent.added).toEqual([{ title: 'Sweep', personId: FI }]);
    });
  });
});
