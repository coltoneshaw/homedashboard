import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Filling } from './Filling';

describe('Filling', () => {
  it.each([
    { asked: {}, want: 'standard' },
    { asked: { steps: 'standard' as const }, want: 'standard' },
    { asked: { steps: 'large' as const }, want: 'large' },
  ])('draws $want steps when asked for $asked', ({ asked, want }) => {
    renderUi(
      <Filling {...asked}>
        <span>drawing</span>
      </Filling>,
    );
    expect(screen.getByText('drawing').parentElement).toHaveAttribute('data-steps', want);
  });
});
