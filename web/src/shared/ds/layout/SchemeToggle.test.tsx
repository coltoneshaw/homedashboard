import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { SchemeToggle } from './SchemeToggle';

describe('SchemeToggle', () => {
  it('offers dark by day and light after it is tapped', async () => {
    renderUi(<SchemeToggle />);
    await userEvent.click(screen.getByRole('button', { name: 'Switch to dark' }));
    expect(screen.getByRole('button', { name: 'Switch to light' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Switch to light' }));
    expect(screen.getByRole('button', { name: 'Switch to dark' })).toBeVisible();
  });
});
