import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { Route, Routes } from 'react-router';
import { sampleYear } from '@/features/goals/goalsFixtures';
import { renderUi } from '@/test/renderUi';
import { AdminPage } from './AdminPage';
import { adminSections } from './adminSections';
import { resetAdmin } from './adminStore';

function renderAdmin(route: string) {
  renderUi(
    <Routes>
      <Route path="/admin/*" element={<AdminPage />} />
    </Routes>,
    { route, surface: 'admin' },
  );
}

describe('AdminPage', () => {
  beforeEach(() => {
    resetAdmin();
  });

  it('opens on an overview with a card and a menu entry for each of the twelve sections', () => {
    renderAdmin('/admin');
    expect(screen.getByRole('heading', { name: 'Home dashboard admin' })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Back to the wall' })).toHaveAttribute(
      'href',
      '/today',
    );
    const menu = screen.getByRole('navigation', { name: 'Admin sections' });
    expect(within(menu).getAllByRole('link')).toHaveLength(12);
    for (const section of adminSections) {
      expect(screen.getByRole('heading', { name: section.label })).toBeVisible();
      expect(screen.getByText(section.about)).toBeVisible();
    }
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

  it('saves the words for the year only when none is empty', async () => {
    renderAdmin('/admin/year');
    const word = screen.getByRole('textbox', { name: 'The year’s word' });
    expect(word).toHaveValue(sampleYear.word);
    await userEvent.clear(word);
    await userEvent.click(screen.getByRole('button', { name: 'Save our year' }));
    expect(screen.getByText('The word is needed')).toBeVisible();
    expect(screen.queryByText('Saved')).not.toBeInTheDocument();
    await userEvent.type(word, 'Steady');
    await userEvent.clear(screen.getByRole('textbox', { name: 'Third pillar' }));
    await userEvent.type(screen.getByRole('textbox', { name: 'Third pillar' }), 'Family');
    await userEvent.click(screen.getByRole('button', { name: 'Save our year' }));
    expect(screen.getByText('Saved')).toBeVisible();
  });

  it('says so when the address is not a section', () => {
    renderAdmin('/admin/nowhere');
    expect(screen.getByText('There is no Admin page here.')).toBeVisible();
  });
});
