import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { StarPrice } from './StarPrice';

describe('StarPrice', () => {
  it('shows the price and reads it in stars', () => {
    renderUi(<StarPrice price={15} />);
    expect(screen.getByRole('img', { name: '15 stars' })).toHaveTextContent('15');
  });

  it('reads one star as one star', () => {
    renderUi(<StarPrice price={1} size="sm" />);
    expect(screen.getByRole('img', { name: '1 star' })).toBeInTheDocument();
  });
});
