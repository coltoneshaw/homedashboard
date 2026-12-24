import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { moduleList } from '@/test/wireFixtures';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { AdminPage } from './AdminPage';

const list = moduleList({
  modules: [
    {
      id: 'today',
      name: 'Today',
      about: 'The main page.',
      isEnabled: true,
      isCore: true,
      pages: ['/today'],
    },
    {
      id: 'chores',
      name: 'Chores',
      about: 'Jobs and stars.',
      isEnabled: true,
      isCore: false,
      pages: ['/chores'],
    },
    {
      id: 'movies',
      name: 'Movies',
      about: 'Family night.',
      isEnabled: true,
      isCore: false,
      pages: ['/movies'],
    },
  ],
});

describe('ModulesAdmin', () => {
  it('switches a module off, and its Admin sections go with it', async () => {
    let isChoresOn = true;
    const kept = () =>
      moduleList({
        modules: list.modules.map((module) =>
          module.id === 'chores' ? { ...module, isEnabled: isChoresOn } : module,
        ),
      });
    stubApi({
      'GET /modules': kept,
      'PUT /modules/{id}': () => {
        isChoresOn = false;
        return kept();
      },
    });
    renderUi(<AdminPage />, { route: '/modules', surface: 'admin' });
    expect(await screen.findByRole('switch', { name: 'Chores' })).toBeChecked();
    // The wall itself cannot be switched off.
    expect(screen.getByRole('switch', { name: 'Today' })).toBeDisabled();
    expect(screen.getAllByRole('link', { name: /Chores/ }).length).toBeGreaterThan(0);

    await userEvent.click(screen.getByRole('switch', { name: 'Chores' }));
    expect(await screen.findByRole('switch', { name: 'Chores' })).not.toBeChecked();
    expect(isChoresOn).toBe(false);
    expect(screen.queryByRole('link', { name: /Chores/ })).not.toBeInTheDocument();
  });

  it('says so when the server refuses', async () => {
    stubApi({
      'GET /modules': () => list,
      'PUT /modules/{id}': () => refuse(403, 'Needs a parent.'),
    });
    renderUi(<AdminPage />, { route: '/modules', surface: 'admin' });
    await userEvent.click(await screen.findByRole('switch', { name: 'Movies' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Needs a parent.');
    expect(screen.getByRole('switch', { name: 'Movies' })).toBeChecked();
  });
});
