import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { countOf } from './countOf';
import { ListRow } from './ListRow';
import { RowList } from './RowList';
import { rowsForSize } from './rowsForSize';

describe('countOf', () => {
  it('says one and many', () => {
    expect(countOf(1, 'transaction')).toBe('1 transaction');
    expect(countOf(3, 'transaction')).toBe('3 transactions');
    expect(countOf(0, 'goal')).toBe('0 goals');
    expect(countOf(2, 'person', 'people')).toBe('2 people');
  });
});

describe('rowsForSize', () => {
  it('goes by how many cells tall', () => {
    expect(rowsForSize('2x1', [3, 7, 11])).toBe(3);
    expect(rowsForSize('4x2', [3, 7, 11])).toBe(7);
    expect(rowsForSize('1x3', [3, 7, 11])).toBe(11);
    expect(rowsForSize('1x3', [3, 7])).toBe(7);
  });
});

describe('RowList', () => {
  it('lists the rows and says how many were left out', () => {
    renderUi(
      <RowList label="Pots" total={5}>
        <ListRow name="Holiday" detail="Half full" value="50%" />
        <ListRow name="Car" />
      </RowList>,
    );
    const list = screen.getByRole('list', { name: 'Pots' });
    expect(within(list).getAllByRole('listitem')).toHaveLength(2);
    expect(screen.getByText('Half full')).toBeVisible();
    expect(screen.getByText('And 3 more')).toBeVisible();
  });

  it('does not count a row left out by a condition', () => {
    const hasCar = Number('0') > 0;
    renderUi(
      <RowList label="Pots" total={3}>
        <ListRow name="Holiday" />
        {hasCar && <ListRow name="Car" />}
      </RowList>,
    );
    expect(screen.getByText('And 2 more')).toBeVisible();
  });

  it('says nothing more when every row is shown', () => {
    renderUi(
      <RowList label="Pots" total={1}>
        <ListRow name="Holiday" />
      </RowList>,
    );
    expect(screen.queryByText(/more/)).toBeNull();
  });
});
