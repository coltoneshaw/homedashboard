import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { SectionLabel } from './SectionLabel';

describe('SectionLabel', () => {
  it("is the block's heading", () => {
    renderUi(<SectionLabel>Everyone's day</SectionLabel>);
    expect(screen.getByRole('heading', { level: 2, name: "Everyone's day" })).toBeInTheDocument();
  });

  it('shows a hint beside the heading', () => {
    renderUi(
      <SectionLabel hint="Tap to tick" tone="accent" size="sm">
        This week
      </SectionLabel>,
    );
    expect(screen.getByRole('heading', { name: 'This week' })).toBeInTheDocument();
    expect(screen.getByText('Tap to tick')).toBeInTheDocument();
  });
});
