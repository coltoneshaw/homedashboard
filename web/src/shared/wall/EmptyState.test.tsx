import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { EmptyState } from './EmptyState';
import { LinkPill } from './LinkPill';

describe('EmptyState', () => {
  it('says what is missing and offers the next step', () => {
    renderUi(
      <EmptyState
        title="No goals yet"
        body="Add the first one together."
        action={<LinkPill to="/goals/new">Add a goal</LinkPill>}
      />,
    );
    expect(screen.getByText('No goals yet')).toBeInTheDocument();
    expect(screen.getByText('Add the first one together.')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Add a goal' })).toHaveAttribute('href', '/goals/new');
  });

  it('can be a title alone', () => {
    renderUi(<EmptyState title="Nothing left today" />);
    expect(screen.getByText('Nothing left today')).toBeInTheDocument();
  });
});
