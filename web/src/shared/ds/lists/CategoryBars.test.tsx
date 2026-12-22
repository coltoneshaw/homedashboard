import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { barState } from './barState';
import { CategoryBars } from './CategoryBars';

describe('barState', () => {
  it.each([
    [99, 85, 'close'],
    [100, 85, 'over'],
    [140, 85, 'over'],
    [84, 85, 'normal'],
    [85, 85, 'close'],
    [70, 70, 'close'],
    [69, 70, 'normal'],
  ] as const)('%i percent with close at %i is %s', (percent, closeAt, state) => {
    expect(barState(percent, closeAt)).toBe(state);
  });
});

describe('CategoryBars', () => {
  it('colours each bar by its state and draws amounts only when given', () => {
    renderUi(
      <CategoryBars
        label="Limits"
        categories={[
          { id: 'a', name: 'Alpha', percent: 99, amount: '$9' },
          { id: 'b', name: 'Beta', percent: 100 },
          { id: 'c', name: 'Gamma', percent: 40 },
        ]}
      />,
    );
    const bar = (name: string) => screen.getByRole('img', { name }).firstElementChild;
    expect(bar('Alpha: 99 percent used')).toHaveAttribute('data-state', 'close');
    expect(bar('Beta: 100 percent used')).toHaveAttribute('data-state', 'over');
    expect(bar('Gamma: 40 percent used')).toHaveAttribute('data-state', 'normal');
    expect(screen.getByText('$9')).toBeVisible();
    expect(screen.getAllByRole('listitem')).toHaveLength(3);
    expect(screen.queryByText('$')).toBeNull();
  });

  it('moves the close threshold with the prop', () => {
    renderUi(
      <CategoryBars
        label="Limits"
        closeAt={50}
        categories={[{ id: 'a', name: 'A', percent: 60 }]}
      />,
    );
    expect(
      screen.getByRole('img', { name: 'A: 60 percent used' }).firstElementChild,
    ).toHaveAttribute('data-state', 'close');
  });
});
