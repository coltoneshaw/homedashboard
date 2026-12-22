import { screen, within } from '@testing-library/react';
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
        isStacking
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
