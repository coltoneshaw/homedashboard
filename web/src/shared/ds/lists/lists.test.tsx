import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { phoneRoleClass } from '../theme/phoneRole';
import { ListRow } from './ListRow';
import { RowList } from './RowList';
import { rowsForSize } from './rowsForSize';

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
    expect(screen.getByText('+3 more')).toBeVisible();
  });

  it('does not count a row left out by a condition', () => {
    const hasCar = Number('0') > 0;
    renderUi(
      <RowList label="Pots" total={3}>
        <ListRow name="Holiday" />
        {hasCar && <ListRow name="Car" />}
      </RowList>,
    );
    expect(screen.getByText('+2 more')).toBeVisible();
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

describe('ListRow', () => {
  it.each([
    { secondLine: 'by Fri 2', shown: ['Taxes', 'by Fri 2', 'A'] },
    { secondLine: undefined, shown: ['Taxes', 'A'] },
  ])('draws the lead, the name and a second line of $secondLine', ({ secondLine, shown }) => {
    renderUi(
      <RowList label="Due">
        <ListRow lead={<span>A</span>} name="Taxes" {...(secondLine ? { secondLine } : {})} />
      </RowList>,
    );
    const row = screen.getByRole('listitem');
    for (const words of shown) expect(within(row).getByText(words)).toBeVisible();
    if (secondLine) expect(within(row).getByText(secondLine)).toHaveAttribute('title', secondLine);
    else expect(within(row).queryByText(/^by /)).toBeNull();
  });

  it.each([
    { nameSize: undefined, role: 'itemName' as const },
    { nameSize: 'item' as const, role: 'itemName' as const },
    { nameSize: 'regular' as const, role: 'body' as const },
  ])('draws the name at the $role size on a phone for $nameSize', ({ nameSize, role }) => {
    renderUi(
      <RowList label="Dates">
        <ListRow name="Trip" {...(nameSize ? { nameSize } : {})} />
      </RowList>,
    );
    expect(screen.getByText('Trip')).toHaveClass(phoneRoleClass(role));
  });
  it.each([
    { nameWraps: false, title: 'Call the dentist' },
    { nameWraps: true, title: null },
  ])('cuts the name with a title unless it wraps ($nameWraps)', ({ nameWraps, title }) => {
    renderUi(
      <RowList label="Log">
        <ListRow name="Call the dentist" nameWraps={nameWraps} />
      </RowList>,
    );
    const name = screen.getByText('Call the dentist');
    if (title) expect(name).toHaveAttribute('title', title);
    else expect(name).not.toHaveAttribute('title');
  });
});
