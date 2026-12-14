import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { goalSlice } from '@/test/wireFixtures';
import { GoalSliceStrip } from './GoalSliceStrip';

describe('GoalSliceStrip', () => {
  it('shows the caption over the boxes and links to the goal', () => {
    renderUi(<GoalSliceStrip slice={goalSlice()} to="/goals/4" />);
    const link = screen.getByRole('link', { name: /1 of 3 this week/ });
    expect(link).toHaveAttribute('href', '/goals/4');
    expect(screen.getByRole('img', { name: '1 of 3' })).toBeInTheDocument();
  });
});
