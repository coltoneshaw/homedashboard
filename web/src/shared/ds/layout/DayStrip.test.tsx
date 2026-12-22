import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DayStrip } from './DayStrip';

describe('DayStrip', () => {
  it('paints each bar in its own tone, falling back to the next colour in turn', () => {
    renderUi(
      <DayStrip
        now={450}
        bars={[
          { id: 'a', label: 'Leave times', tone: 'sun', runs: [[6, 9]] },
          { id: 'b', label: 'Plan', tone: 'dark', runs: [[19, 22]] },
          { id: 'c', label: 'Other', runs: [[12, 13]] },
        ]}
      />,
    );
    expect(screen.getByRole('img', { name: 'Leave times, 6 to 9' })).toHaveAttribute(
      'data-tone',
      'sun',
    );
    expect(screen.getByRole('img', { name: 'Plan, 19 to 22' })).toHaveAttribute(
      'data-tone',
      'dark',
    );
    expect(screen.getByRole('img', { name: 'Other, 12 to 13' })).toHaveAttribute(
      'data-tone',
      'dark',
    );
  });
});
