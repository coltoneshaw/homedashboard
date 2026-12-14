import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ListRow } from './ListRow';
import { Pill } from './Pill';

describe('ListRow', () => {
  it('shows its title, the line under it and what trails it', () => {
    renderUi(
      <ListRow
        title="Read 20 books"
        sub="12 of 20"
        fill="surface"
        trailing={
          <Pill tone="surface" size="sm">
            On track
          </Pill>
        }
      />,
    );
    expect(screen.getByText('Read 20 books')).toBeInTheDocument();
    expect(screen.getByText('12 of 20')).toBeInTheDocument();
    expect(screen.getByText('On track')).toBeInTheDocument();
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });

  it('is a link when it goes somewhere', () => {
    renderUi(<ListRow title="Date night" sub="First Friday" to="/goals/7" />);
    expect(screen.getByRole('link', { name: /Date night/ })).toHaveAttribute('href', '/goals/7');
  });
});
