import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { AdminColumns } from './AdminColumns';
import { NewestRows } from './NewestRows';

function columnOf(text: string) {
  const column = screen.getByText(text).closest<HTMLElement>('[data-column]');
  return column?.dataset['column'];
}

describe('AdminColumns', () => {
  it('puts lists in the wide column and settings in the narrow one, lists first', () => {
    renderUi(
      <AdminColumns aside={<p>Settings</p>}>
        <p>List</p>
      </AdminColumns>,
    );
    expect(columnOf('List')).toBe('wide');
    expect(columnOf('Settings')).toBe('narrow');
    const [list, settings] = [screen.getByText('List'), screen.getByText('Settings')];
    expect(list.compareDocumentPosition(settings) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it.each([
    { name: 'only settings', node: <AdminColumns aside={<p>Only</p>} />, column: 'narrow' },
    {
      name: 'only a list',
      node: (
        <AdminColumns>
          <p>Only</p>
        </AdminColumns>
      ),
      column: 'wide',
    },
  ])('draws $name in one column', ({ node, column }) => {
    const { container } = renderUi(node);
    expect(columnOf('Only')).toBe(column);
    expect(container.querySelectorAll('[data-column]')).toHaveLength(1);
  });
});

const days = Array.from({ length: 14 }, (_, index) => `Row ${String(index + 1)}`);

function showRows(rows: readonly string[]) {
  renderUi(
    <NewestRows rows={rows}>
      {(shown) => (
        <ul>
          {shown.map((row) => (
            <li key={row}>{row}</li>
          ))}
        </ul>
      )}
    </NewestRows>,
  );
}

describe('NewestRows', () => {
  it.each([
    { name: 'ten or fewer', rows: days.slice(0, 10), listed: 10, hasMore: false },
    { name: 'more than ten', rows: days, listed: 10, hasMore: true },
    { name: 'none', rows: [], listed: 0, hasMore: false },
  ])('with $name rows lists the newest and offers the rest', ({ rows, listed, hasMore }) => {
    showRows(rows);
    expect(screen.queryAllByRole('listitem')).toHaveLength(listed);
    expect(screen.queryByRole('button', { name: 'Show all' }) !== null).toBe(hasMore);
  });

  it('shows every row after Show all', async () => {
    showRows(days);
    expect(screen.queryByText('Row 11')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Show all' }));
    expect(screen.getAllByRole('listitem')).toHaveLength(14);
    expect(screen.queryByRole('button', { name: 'Show all' })).toBeNull();
  });
});
