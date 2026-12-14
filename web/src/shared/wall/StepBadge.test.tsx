import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { StepBadge } from './StepBadge';

describe('StepBadge', () => {
  it('shows the number and reads as a step', () => {
    renderUi(<StepBadge n={2} />);
    expect(screen.getByRole('img', { name: 'Step 2' })).toHaveTextContent('2');
  });
});
