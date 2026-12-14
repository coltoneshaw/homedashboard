import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { LinkPill } from './LinkPill';

describe('LinkPill', () => {
  it('is a link to where it goes', () => {
    renderUi(<LinkPill to="/goals/year">Our year</LinkPill>);
    expect(screen.getByRole('link', { name: 'Our year' })).toHaveAttribute('href', '/goals/year');
  });

  it('goes there when tapped', async () => {
    renderUi(
      <LinkPill to="/goals/reset" tone="dark">
        Sunday reset
      </LinkPill>,
      { route: '/goals', path: '/goals' },
    );
    await userEvent.click(screen.getByRole('link', { name: 'Sunday reset' }));
    expect(screen.getByText('Went to /goals/reset')).toBeInTheDocument();
  });
});
