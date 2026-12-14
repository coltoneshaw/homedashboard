import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { LinkPill } from './LinkPill';
import { Pill } from './Pill';
import { TopBar } from './TopBar';

describe('TopBar', () => {
  it("names the screen with the page's one heading", () => {
    renderUi(<TopBar title="Our goals" />);
    expect(screen.getByRole('heading', { level: 1, name: 'Our goals' })).toBeInTheDocument();
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });

  it('offers the way back, and shows what is put either side', () => {
    renderUi(
      <TopBar
        title="Read 20 books"
        back={{ to: '/goals', label: 'Goals' }}
        left={
          <Pill tone="surface" size="lg">
            Reach a number
          </Pill>
        }
        right={<LinkPill to="/goals/new?edit=4">Edit</LinkPill>}
      />,
    );
    const bar = screen.getByRole('banner');
    expect(within(bar).getByRole('link', { name: 'Goals' })).toHaveAttribute('href', '/goals');
    expect(within(bar).getByText('Reach a number')).toBeInTheDocument();
    expect(within(bar).getByRole('link', { name: 'Edit' })).toBeInTheDocument();
  });
});
