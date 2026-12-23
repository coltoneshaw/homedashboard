import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { CrudAdmin } from './CrudAdmin';

interface Row {
  id: string;
  name: string;
}

const rows: Row[] = [
  { id: '1', name: 'Ann' },
  { id: '2', name: 'Bo' },
];

function show(onAdd: (row: Row) => unknown, onSave: (row: Row) => unknown = vi.fn()) {
  renderUi(
    <CrudAdmin<Row>
      title="Things"
      about="Some things"
      addLabel="Add a thing"
      rows={rows}
      blank={{ id: '', name: '' }}
      columns={[{ header: 'Name', cell: (row) => row.name }]}
      fields={[{ kind: 'text', key: 'name', label: 'Name', isRequired: true }]}
      nameOf={(row) => row.name}
      onAdd={onAdd}
      onSave={onSave}
    />,
  );
}

async function openAdd(name: string) {
  await userEvent.click(screen.getByRole('button', { name: 'Add a thing' }));
  const dialog = await screen.findByRole('dialog', { name: 'Add a thing' });
  await userEvent.type(within(dialog).getByRole('textbox', { name: /Name/ }), name);
  return dialog;
}

describe('CrudAdmin submit', () => {
  it.each([
    { name: 'sends nothing back', answer: () => undefined },
    { name: 'a promise that resolves', answer: () => Promise.resolve() },
  ])('closes the dialog when the add is $name', async ({ answer }) => {
    show(answer);
    const dialog = await openAdd('Cy');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
  });

  it('keeps the dialog and the values when the add is refused', async () => {
    show(() => Promise.reject(new Error('Names are taken.')));
    const dialog = await openAdd('Cy');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('Names are taken.')).toBeVisible();
    expect(within(dialog).getByRole('textbox', { name: /Name/ })).toHaveValue('Cy');
  });

  it('forgets the sentence when another row is opened', async () => {
    show(vi.fn(), () => Promise.reject(new Error('That is closed.')));
    await userEvent.click(screen.getByRole('button', { name: 'Edit Ann' }));
    const first = await screen.findByRole('dialog', { name: 'Edit Ann' });
    await userEvent.type(within(first).getByRole('textbox', { name: /Name/ }), 'e');
    await userEvent.click(within(first).getByRole('button', { name: 'Save' }));
    expect(await within(first).findByText('That is closed.')).toBeVisible();
    await userEvent.click(within(first).getByRole('button', { name: 'Cancel' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    await userEvent.click(screen.getByRole('button', { name: 'Edit Bo' }));
    const second = await screen.findByRole('dialog', { name: 'Edit Bo' });
    expect(within(second).queryByText('That is closed.')).not.toBeInTheDocument();
  });

  it('sends once when Save is pressed twice while it is sending', async () => {
    let release: () => void = () => undefined;
    const onAdd = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          release = resolve;
        }),
    );
    show(onAdd);
    const dialog = await openAdd('Cy');
    const save = within(dialog).getByRole('button', { name: 'Save' });
    await userEvent.dblClick(save);
    expect(onAdd).toHaveBeenCalledTimes(1);
    release();
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
  });
});
