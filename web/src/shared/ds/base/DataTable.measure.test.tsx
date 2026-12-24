import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DataTable } from './DataTable';

const columns = [
  { header: 'Device', cell: (row: { id: number; name: string }) => row.name },
  { header: 'Kind', cell: () => 'Big' },
];
const rows = [{ id: 1, name: 'Wall' }];

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('DataTable, measuring its own box', () => {
  it('reads the width before the first paint: cards at once, before any observer fires', () => {
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
      width: 300,
    } as DOMRect);
    renderUi(<DataTable columns={columns} rows={rows} rowKey={(row) => row.id} minWidth={520} />);
    expect(screen.getByRole('listitem', { name: 'Wall' })).toBeVisible();
  });

  it('when no measure ever arrives, the rows are still shown', () => {
    renderUi(<DataTable columns={columns} rows={rows} rowKey={(row) => row.id} minWidth={520} />);
    expect(screen.getByRole('row', { name: /Wall/ })).toBeVisible();
  });

  it('follows the observer to a later width', async () => {
    const watchers: (() => void)[] = [];
    let width = 800;
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(
      () => ({ width }) as DOMRect,
    );
    vi.stubGlobal(
      'ResizeObserver',
      class {
        observe = vi.fn();
        unobserve = vi.fn();
        disconnect = vi.fn();
        constructor(callback: () => void) {
          watchers.push(callback);
        }
      },
    );
    renderUi(<DataTable columns={columns} rows={rows} rowKey={(row) => row.id} minWidth={520} />);
    expect(screen.getByRole('row', { name: /Wall/ })).toBeVisible();
    width = 300;
    const { act } = await import('@testing-library/react');
    act(() => {
      for (const watcher of watchers) watcher();
    });
    expect(screen.getByRole('listitem', { name: 'Wall' })).toBeVisible();
  });
});
