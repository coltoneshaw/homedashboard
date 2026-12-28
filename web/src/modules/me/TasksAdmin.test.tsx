import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { PersonList, TaskChange, TaskInput } from '@/lib/wire';
import { refuse, renderAdmin } from '@/test/renderUi';
import { repeat, task, taskList } from '@/test/wireFixtures';
import { meModule } from './module';

// The seed family is Alex 1, Jo 2, Fi 3 and Wren 4.
interface Server {
  reads: string[];
  added: TaskInput[];
  changed: { id: string; body: TaskChange }[];
  removed: string[];
}

function serve({
  onWrite,
  isFamilyHeld = false,
}: { onWrite?: () => Response; isFamilyHeld?: boolean } = {}): Server {
  const sent: Server = { reads: [], added: [], changed: [], removed: [] };
  renderAdmin(meModule, 'tasks', {
    api: {
      ...(isFamilyHeld && { 'GET /people': () => new Promise<PersonList>(() => undefined) }),
      'GET /tasks': ({ query }) => {
        sent.reads.push(String(query));
        return taskList({
          items: [
            task({
              id: 5,
              title: 'Pack the library books',
              personId: 3,
              due: '2026-12-28',
              repeat: repeat(),
              repeatLabel: 'Every week on Thursday',
            }),
            task({ id: 6, title: 'Book the vet', personId: 1, doneOn: '2026-12-22' }),
          ],
        });
      },
      'POST /tasks': ({ body }) => {
        sent.added.push(body);
        return onWrite?.() ?? task({ id: 7, ...body });
      },
      'PATCH /tasks/{id}': ({ path, body }) => {
        sent.changed.push({ id: path['id'] ?? '', body });
        return onWrite?.() ?? task();
      },
      'DELETE /tasks/{id}': ({ path }) => {
        sent.removed.push(path['id'] ?? '');
        return onWrite?.() ?? new Response(null, { status: 204 });
      },
    },
  });
  return sent;
}

describe('Admin, Tasks', () => {
  it("lists everyone's tasks from the server, done and not", async () => {
    const sent = serve();
    expect(
      await screen.findByRole('row', {
        name: /Pack the library books.*Fi.*Dec 28.*Every week on Thursday.*To do/,
      }),
    ).toBeVisible();
    expect(screen.getByRole('row', { name: /Book the vet.*Alex.*Done/ })).toBeVisible();
    expect(sent.reads).toEqual(['']);
    expect(screen.queryByText(/Sample rows/)).not.toBeInTheDocument();
  });

  it('adds a task for the person picked, with no due day or note when none is given', async () => {
    const sent = serve();
    await userEvent.click(await screen.findByRole('button', { name: 'Add a task' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a task' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: /Task/ }), 'Water the plants');
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Who' }), 'Wren');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent.added).toEqual([{ title: 'Water the plants', personId: 4 }]);
    });
  });

  it('starts a new task on the first person, so nobody is never sent', async () => {
    const sent = serve();
    // The first person is the server's, once it has named the family.
    await screen.findByRole('row', { name: /Pack the library books.*Fi/ });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a task' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a task' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: /Task/ }), 'Call Gran');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent.added).toEqual([{ title: 'Call Gran', personId: 1 }]);
    });
  });

  it('sends no task while the family is still on its way', async () => {
    const sent = serve({ isFamilyHeld: true });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a task' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a task' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: /Task/ }), 'Call Gran');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('Pick who it is for.')).toBeVisible();
    expect(sent.added).toEqual([]);
  });

  it.each([
    {
      name: 'a new title',
      act: async (dialog: HTMLElement) => {
        await userEvent.type(within(dialog).getByRole('textbox', { name: /Task/ }), ' today');
      },
      body: { title: 'Pack the library books today' },
    },
    {
      name: 'a move to someone else',
      act: async (dialog: HTMLElement) => {
        await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Who' }), 'Jo');
      },
      body: { personId: 2 },
    },
    {
      name: 'a note',
      act: async (dialog: HTMLElement) => {
        await userEvent.type(within(dialog).getByRole('textbox', { name: 'Note' }), 'Blue bag');
      },
      body: { note: 'Blue bag' },
    },
  ])('sends only what changed: $name', async ({ act, body }) => {
    const sent = serve();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Edit Pack the library books' }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Edit Pack the library books' });
    await act(dialog);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent.changed).toEqual([{ id: '5', body }]);
    });
  });

  it('removes a task after the question', async () => {
    const sent = serve();
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Book the vet' }));
    const ask = await screen.findByRole('dialog', { name: 'Remove Book the vet?' });
    expect(sent.removed).toEqual([]);
    await userEvent.click(within(ask).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(sent.removed).toEqual(['6']);
    });
  });

  it.each([
    {
      name: 'an add',
      sentence: 'That person has 50 to-dos open. Finish some first.',
      act: async () => {
        await userEvent.click(await screen.findByRole('button', { name: 'Add a task' }));
        const dialog = await screen.findByRole('dialog', { name: 'Add a task' });
        await userEvent.type(within(dialog).getByRole('textbox', { name: /Task/ }), 'One more');
        await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
        return dialog;
      },
    },
    {
      name: 'a change to a done task',
      sentence: 'Un-tick it first.',
      act: async () => {
        await userEvent.click(await screen.findByRole('button', { name: 'Edit Book the vet' }));
        const dialog = await screen.findByRole('dialog', { name: 'Edit Book the vet' });
        await userEvent.type(within(dialog).getByRole('textbox', { name: 'Note' }), '!');
        await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
        return dialog;
      },
    },
  ])("keeps the form open with the server's sentence on $name", async ({ sentence, act }) => {
    serve({ onWrite: () => refuse(409, sentence) });
    const dialog = await act();
    expect(await within(dialog).findByText(sentence)).toBeVisible();
  });
});
