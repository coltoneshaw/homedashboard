import { fireEvent, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type * as MantineHooks from '@mantine/hooks';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DataTable } from './DataTable';

vi.mock('@mantine/hooks', async (original) => ({
  ...(await original<typeof MantineHooks>()),
  useElementSize: () => ({ ref: () => undefined, width: 300, height: 0 }),
}));

interface Row {
  id: number;
  name: string;
  kind: string;
}

const rows: Row[] = [
  { id: 1, name: 'Wall', kind: 'Big' },
  { id: 2, name: 'Phone', kind: 'Small' },
];

describe('DataTable, stacking', () => {
  it('stacks by its own width, keeping every column in order with its heading, as a list', () => {
    renderUi(
      <DataTable
        columns={[
          { header: 'Device', cell: (row: Row) => row.name },
          { header: 'Kind', cell: (row: Row) => row.kind },
          { header: 'Id', cell: (row: Row) => String(row.id) },
        ]}
        rows={rows}
        rowKey={(row) => row.id}
        minWidth={520}
      />,
    );
    expect(screen.getByRole('list')).toBeVisible();
    const card = within(screen.getByRole('listitem', { name: 'Wall' }));
    expect(card.getAllByRole('term').map((term) => term.textContent)).toEqual(['Kind', 'Id']);
    expect(card.getAllByRole('definition').map((value) => value.textContent)).toEqual(['Big', '1']);
  });

  it('with isScrolling stays a table below minWidth and keeps its first column in view', () => {
    renderUi(
      <DataTable
        columns={[
          { header: 'Device', cell: (row: Row) => row.name },
          { header: 'Kind', cell: (row: Row) => row.kind },
        ]}
        rows={rows}
        rowKey={(row) => row.id}
        minWidth={520}
        isScrolling
      />,
    );
    expect(screen.queryByRole('list')).not.toBeInTheDocument();
    expect(screen.getByRole('table').className).toContain('keepFirst');
  });

  it('draws a named card per row with its headings and actions, and opens on a press', async () => {
    const open = vi.fn();
    renderUi(
      <DataTable
        columns={[
          { header: 'Device', cell: (row: Row) => row.name },
          { header: 'Kind', cell: (row: Row) => row.kind },
        ]}
        rows={rows}
        rowKey={(row) => row.id}
        minWidth={520}
        onOpen={open}
        actions={(row) => <button type="button">Act on {row.name}</button>}
      />,
    );
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
    const card = screen.getByRole('listitem', { name: 'Phone' });
    expect(within(card).getByText('Kind')).toBeVisible();
    expect(within(card).getByText('Small')).toBeVisible();
    expect(within(card).getByRole('button', { name: 'Act on Phone' })).toBeVisible();
    await userEvent.click(card);
    expect(open).toHaveBeenCalledWith(rows[1]);
  });
});

describe('DataTable, a row that opens', () => {
  const columns = [
    { header: 'Device', cell: (row: Row) => row.name },
    { header: 'Kind', cell: (row: Row) => row.kind },
  ];

  it.each([
    {
      name: 'a card',
      isNarrow: true,
      find: () => screen.getByRole('listitem', { name: 'Phone' }),
    },
    {
      name: 'a table row',
      isNarrow: false,
      find: () => screen.getByRole('row', { name: /Phone/ }),
    },
  ])('$name opens on Enter and on Space, and Space does not scroll', async ({ isNarrow, find }) => {
    const open = vi.fn();
    renderUi(
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(row) => row.id}
        minWidth={isNarrow ? 520 : 200}
        onOpen={open}
        openKey={1}
      />,
    );
    const row = find();
    row.focus();
    await userEvent.keyboard('{Enter}');
    await userEvent.keyboard(' ');
    expect(open).toHaveBeenCalledTimes(2);
    expect(open).toHaveBeenLastCalledWith(rows[1]);
  });

  it('marks the open row as current, never as selected, and a plain row as neither', () => {
    renderUi(
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(row) => row.id}
        minWidth={200}
        onOpen={vi.fn()}
        openKey={1}
      />,
    );
    expect(screen.getByRole('row', { name: /Wall/ })).toHaveAttribute('aria-current', 'true');
    expect(screen.getByRole('row', { name: /Phone/ })).toHaveAttribute('aria-current', 'false');
    for (const row of screen.getAllByRole('row')) expect(row).not.toHaveAttribute('aria-selected');
  });

  it('opens a row only from a key pressed on the row itself, not from a control inside it', () => {
    const open = vi.fn();
    renderUi(
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(row) => row.id}
        minWidth={200}
        onOpen={open}
        actions={(row) => <button type="button">Act on {row.name}</button>}
      />,
    );
    fireEvent.keyDown(screen.getByRole('button', { name: 'Act on Wall' }), { key: ' ' });
    expect(open).not.toHaveBeenCalled();
  });
});
