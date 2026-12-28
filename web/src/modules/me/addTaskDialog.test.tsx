import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { task } from '@/test/wireFixtures';
import type { TaskInput } from '@/lib/wire';
import { Button } from '@/shared/ds';
import { defineModule } from '@/shared/board';
import { AddTaskDialog } from './tasks/AddTaskDialog';

// The seed family is Alex 1 and Jo 2, the parents, and Fi 3 and Wren 4, the kids.
function Opener() {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        onClick={() => {
          setOpen(true);
        }}
      >
        Open
      </Button>
      <AddTaskDialog
        opened={open}
        onClose={() => {
          setOpen(false);
        }}
      />
    </>
  );
}

const host = defineModule({
  id: 'opener',
  name: 'Opener',
  routes: [{ path: '/opener', Component: Opener }],
});

function serve(who: 'parent' | 'kid' | 'wall', me: number | undefined, fail?: number) {
  const added: TaskInput[] = [];
  renderModule(host, {
    at: '/opener',
    who,
    ...(me !== undefined && { personId: me }),
    api: {
      'POST /tasks': ({ body }) => {
        added.push(body);
        return body.personId === fail
          ? refuse(500, 'Could not add that.')
          : task({ title: body.title });
      },
    },
  });
  return added;
}

async function open() {
  await userEvent.click(await screen.findByRole('button', { name: 'Open' }));
  return screen.findByRole('dialog', { name: 'Add a to-do' });
}

describe('Add a to-do', () => {
  it('a parent picks themself and adds for others too, one write each', async () => {
    const added = serve('parent', 1);
    const dialog = await open();
    expect(within(dialog).getByRole('button', { name: 'Alex' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Wren' }));
    await userEvent.type(
      within(dialog).getByRole('textbox', { name: /To-do/ }),
      'Water the plants',
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add' }));
    await waitFor(() => {
      expect(added).toEqual([
        { title: 'Water the plants', personId: 1 },
        { title: 'Water the plants', personId: 4 },
      ]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Add a to-do' })).toBeNull();
    });
  });

  it('sends the rule picked, counted from today', async () => {
    const added = serve('parent', 1);
    const dialog = await open();
    await userEvent.type(within(dialog).getByRole('textbox', { name: /To-do/ }), 'Trash out');
    await userEvent.click(within(dialog).getByRole('combobox', { name: 'How often' }));
    await userEvent.click(
      await screen.findByRole('option', { name: 'Every week on Monday', hidden: true }),
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add' }));
    await waitFor(() => {
      expect(added).toEqual([
        {
          title: 'Trash out',
          personId: 1,
          repeat: { every: 'week', interval: 1, weekdays: 1 },
        },
      ]);
    });
  });

  it('a kid is offered only their own face', async () => {
    const added = serve('kid', 3);
    const dialog = await open();
    expect(within(dialog).getByRole('button', { name: 'Fi' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    expect(within(dialog).queryByRole('button', { name: 'Wren' })).toBeNull();
    expect(within(dialog).queryByRole('button', { name: 'Alex' })).toBeNull();
    await userEvent.type(within(dialog).getByRole('textbox', { name: /To-do/ }), 'Pack bag');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add' }));
    await waitFor(() => {
      expect(added).toEqual([{ title: 'Pack bag', personId: 3 }]);
    });
  });

  it('the bare wall has nobody picked and Add waits for a face', async () => {
    const added = serve('wall', undefined);
    const dialog = await open();
    for (const name of ['Alex', 'Jo', 'Fi', 'Wren']) {
      expect(within(dialog).getByRole('button', { name })).toHaveAttribute('aria-pressed', 'false');
    }
    await userEvent.type(within(dialog).getByRole('textbox', { name: /To-do/ }), 'Sweep');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add' }));
    expect(await within(dialog).findByText(/For is needed/)).toBeVisible();
    expect(added).toEqual([]);
  });

  it('a failed write keeps the dialog, unpicks who was done and shows the words', async () => {
    const added = serve('parent', 1, 4);
    const dialog = await open();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Wren' }));
    await userEvent.type(within(dialog).getByRole('textbox', { name: /To-do/ }), 'Tidy');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add' }));
    expect(await within(dialog).findByText('Could not add that.')).toBeVisible();
    expect(within(dialog).getByRole('button', { name: 'Alex' })).toHaveAttribute(
      'aria-pressed',
      'false',
    );
    expect(within(dialog).getByRole('button', { name: 'Wren' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    expect(added.map((each) => each.personId)).toEqual([1, 4]);
  });
});
