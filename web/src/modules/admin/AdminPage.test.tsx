import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Route, Routes } from 'react-router';
import { renderUi } from '@/test/renderUi';
import { AdminPage } from './AdminPage';

function renderAdmin(route: string) {
  renderUi(
    <Routes>
      <Route path="/admin/*" element={<AdminPage />} />
    </Routes>,
    { route, surface: 'admin' },
  );
}

describe('AdminPage', () => {
  it('opens on an overview with a card and a menu entry for each of the fourteen sections', () => {
    renderAdmin('/admin');
    expect(screen.getByRole('heading', { name: 'Home dashboard admin' })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Back to the wall' })).toHaveAttribute(
      'href',
      '/today',
    );
    const menu = screen.getByRole('navigation', { name: 'Admin sections' });
    expect(within(menu).getAllByRole('link')).toHaveLength(14);
    // The family first, then what the modules bring, then the dashboard's own.
    expect(
      within(menu)
        .getAllByRole('link')
        .map((link) => link.textContent),
    ).toEqual([
      'People',
      'Calendar',
      'Chores',
      'Rewards',
      'Meals',
      'Goals',
      'Our year',
      'Tasks',
      'Modules',
      'Notices',
      'Themes',
      'Devices and tokens',
      'Webhooks',
      'Integrations',
    ]);
    expect(screen.getByRole('heading', { name: 'Our year' })).toBeVisible();
    expect(screen.getByText('Jobs, who does them, how often, and their stars.')).toBeVisible();
  });

  it('goes to a section from the menu and marks it as the current one', async () => {
    renderAdmin('/admin');
    const menu = screen.getByRole('navigation', { name: 'Admin sections' });
    await userEvent.click(within(menu).getByRole('link', { name: 'Devices and tokens' }));
    expect(screen.getByRole('heading', { name: 'Devices and tokens' })).toBeVisible();
    expect(screen.getByRole('row', { name: /Kitchen wall/ })).toBeVisible();
    await userEvent.click(within(menu).getByRole('link', { name: 'Integrations' }));
    expect(screen.getAllByText('Not connected')).toHaveLength(6);
    expect(screen.getByText(/as percentages and words/)).toBeVisible();
  });

  it('switches the theme that is showing', async () => {
    renderAdmin('/admin/themes');
    expect(screen.getByText('The wall is showing Everyday')).toBeVisible();
    expect(screen.getByRole('img', { name: 'Christmas colours' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Show Christmas now' }));
    expect(screen.getByText('The wall is showing Christmas')).toBeVisible();
    expect(
      within(screen.getByRole('row', { name: /Christmas/ })).getByText('Showing now'),
    ).toBeVisible();
    expect(screen.getByRole('button', { name: 'Show Everyday now' })).toBeVisible();
  });

  it('says so when the address is not a section', () => {
    renderAdmin('/admin/nowhere');
    expect(screen.getByText('There is no Admin page here.')).toBeVisible();
  });
});
