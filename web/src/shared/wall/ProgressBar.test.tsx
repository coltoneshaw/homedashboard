import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ProgressBar } from './ProgressBar';

describe('ProgressBar', () => {
  it('reads as a percentage', () => {
    renderUi(<ProgressBar value={0.5} personColor="#9be7b8" />);
    const bar = screen.getByRole('progressbar');
    expect(bar).toHaveAttribute('aria-valuenow', '50');
    expect(bar.style.getPropertyValue('--person')).toBe('#9be7b8');
    expect(bar.firstElementChild).toHaveStyle({ width: '50%' });
  });

  it.each([
    [-1, '0'],
    [3, '100'],
  ])('keeps %s inside the bar', (value, shown) => {
    renderUi(<ProgressBar value={value} personColor="#9be7b8" />);
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', shown);
  });
});
