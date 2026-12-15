import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { CalendarPage } from './CalendarPage';

describe('CalendarPage', () => {
  it('shows today, the week and the month', () => {
    renderUi(<CalendarPage />, { route: '/calendar' });
    expect(screen.getByRole('heading', { name: 'Calendar · December 2026' })).toBeVisible();
    expect(screen.getByText('This week')).toBeVisible();
    expect(screen.getByText('This month')).toBeVisible();
    expect(screen.getAllByText('Colton away').length).toBeGreaterThan(0);
  });
});
