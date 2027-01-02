import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Route, Routes } from 'react-router';
import { renderUi } from '@/test/renderUi';
import { refuse, stubApi } from '@/test/stubApi';
import { deviceList, moduleList, personList, session, settings } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

function renderAdmin(route: string) {
  renderUi(
    <Routes>
      <Route path="/admin/*" element={<AdminPage />} />
    </Routes>,
    { route, surface: 'admin' },
  );
}

function parent() {
  return session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
}

describe('AdminPage', () => {
  it('opens on what needs a parent, with Admin home and five folds in the menu', async () => {
    renderAdmin('/admin');
    expect(screen.getByRole('heading', { name: 'Home dashboard admin' })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Back to the wall' })).toHaveAttribute(
      'href',
      '/today',
    );
    expect(screen.getByRole('heading', { name: 'Needs you' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Health' })).toBeVisible();
    const menu = screen.getByRole('navigation', { name: 'Admin sections' });
    expect(within(menu).getByRole('link', { name: 'Admin home' })).toHaveAttribute(
      'data-active',
      'true',
    );
    const folds = ['Family', 'Every day', 'Goals', 'Wall', 'System'];
    expect(
      within(menu)
        .getAllByRole('button')
        .map((fold) => fold.textContent),
    ).toEqual(folds);
    for (const fold of folds)
      await userEvent.click(within(menu).getByRole('button', { name: fold }));
    // Every section sits in exactly one fold, in the order the owner set (q1066).
    const pagesOf = async (fold: string) => {
      const links = await within(
        within(menu).getByRole('button', { name: fold }).nextElementSibling as HTMLElement,
      ).findAllByRole('link');
      return links.map((link) => link.textContent);
    };
    const pages = Object.fromEntries(
      await Promise.all(folds.map(async (fold) => [fold, await pagesOf(fold)] as const)),
    );
    expect(pages).toEqual({
      Family: ['Household', 'People', 'Visibility'],
      'Every day': ['Calendar', 'Sounds', 'Chores', 'Rewards', 'Meals', 'Tasks', 'Projects'],
      Goals: ['Goals', 'Our year', 'Fitness', 'Money'],
      Wall: [
        'Themes',
        'Screens',
        'Devices',
        'Plus button',
        'Modules',
        'Needs a PIN',
        'Talk',
        'Vacuum rooms',
      ],
      System: ['Integrations', 'Seerr users', 'Notices', 'Phones', 'Logs'],
    });
    expect(within(menu).getAllByRole('link')).toHaveLength(28);
  });

  it('opens the fold of the page that is open, and goes to a section from the menu', async () => {
    stubApi({
      'GET /session': parent,
      'GET /settings': () => settings(),
      'GET /devices': () => deviceList(),
    });
    renderAdmin('/admin/devices');
    const menu = screen.getByRole('navigation', { name: 'Admin sections' });
    expect(within(menu).getByRole('link', { name: 'Devices' })).toHaveAttribute(
      'data-active',
      'true',
    );
    expect(within(menu).queryByRole('link', { name: 'Integrations' })).not.toBeInTheDocument();
    expect(await screen.findByRole('row', { name: /Living room wall/ })).toBeVisible();
    await userEvent.click(within(menu).getByRole('button', { name: 'System' }));
    await userEvent.click(await within(menu).findByRole('link', { name: 'Integrations' }));
    expect(screen.getByRole('heading', { name: 'Integrations' })).toBeVisible();
    expect(within(menu).getByRole('link', { name: 'Integrations' })).toHaveAttribute(
      'data-active',
      'true',
    );
  });

  it('offers no Webhooks section, since nothing sends one', () => {
    renderAdmin('/admin');
    const menu = screen.getByRole('navigation', { name: 'Admin sections' });
    expect(within(menu).queryByRole('link', { name: 'Webhooks' })).not.toBeInTheDocument();
  });

  it('says so when the address is not a section', () => {
    renderAdmin('/admin/nowhere');
    expect(screen.getByText('There is no Admin page here.')).toBeVisible();
  });

  it('asks for a PIN when no parent is signed in, and opens once one is given', async () => {
    let isParent = false;
    stubApi({
      'GET /session': () => (isParent ? parent() : session({ kind: 'device', canAdmin: false })),
      'POST /session/pin': () => {
        isParent = true;
        return parent();
      },
    });
    renderAdmin('/admin');
    expect(await screen.findByRole('heading', { name: 'Admin needs a parent' })).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Admin' })).not.toBeInTheDocument();
    for (const digit of ['1', '2', '3', '4']) {
      await userEvent.click(screen.getByRole('button', { name: digit }));
    }
    await userEvent.click(screen.getByRole('button', { name: 'OK' }));
    expect(await screen.findByRole('heading', { name: 'Admin' })).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Admin needs a parent' })).not.toBeInTheDocument();
  });

  it('asks for the PIN again when a parent sign-in has run out under an open page', async () => {
    let isParent = true;
    stubApi({
      'GET /session': () => (isParent ? parent() : session({ kind: 'device', canAdmin: false })),
      'GET /people': () => personList(),
      'GET /modules': () => moduleList(),
      'GET /integrations': () => {
        // The server is the first to know.
        isParent = false;
        return refuse(403, 'This needs a parent.');
      },
    });
    renderAdmin('/admin/integrations');
    expect(await screen.findByRole('heading', { name: 'Admin needs a parent' })).toBeVisible();
  });
});
