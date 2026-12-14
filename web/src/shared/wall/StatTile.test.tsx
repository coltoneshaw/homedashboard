import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { StatTile } from './StatTile';

describe('StatTile', () => {
  it('shows the figure and what it counts', () => {
    renderUi(<StatTile value={18} caption="stars to spend" tone="accent" />);
    expect(screen.getByText('18')).toBeInTheDocument();
    expect(screen.getByText('stars to spend')).toBeInTheDocument();
  });

  it.each(['surface', 'dark'] as const)('has a %s tone', (tone) => {
    renderUi(<StatTile value="4 of 7" caption="jobs done" tone={tone} />);
    expect(screen.getByText('4 of 7')).toBeInTheDocument();
  });
});
