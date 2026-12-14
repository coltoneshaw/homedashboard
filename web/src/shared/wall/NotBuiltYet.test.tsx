import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NotBuiltYet } from './NotBuiltYet';

describe('NotBuiltYet', () => {
  it('names the screen and says plainly that it is not built', () => {
    renderUi(<NotBuiltYet name="Calendar" />);
    expect(screen.getByRole('heading', { level: 1, name: 'Calendar' })).toBeInTheDocument();
    expect(screen.getByRole('main')).toHaveTextContent('Not built yet');
    expect(screen.getByText('Calendar arrives with its package.')).toBeInTheDocument();
  });

  it('is a plain Admin page when asked', () => {
    renderUi(<NotBuiltYet name="Webhooks" variant="admin" />, { theme: 'admin' });
    expect(screen.getByRole('heading', { name: 'Webhooks' })).toBeInTheDocument();
    expect(screen.getByText('Not built yet')).toBeInTheDocument();
  });
});
