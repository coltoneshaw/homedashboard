import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { goalUse, moduleEntry, moduleList, uses } from '@/test/wireFixtures';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { AdminPage } from './AdminPage';

const unused = () => uses();

const list = moduleList({
  modules: [
    moduleEntry({
      id: 'today',
      name: 'Today',
      about: 'The main page.',
      isCore: true,
      pages: ['/today'],
    }),
    moduleEntry({ about: 'Jobs and stars.' }),
    moduleEntry({
      id: 'movies',
      name: 'Movies',
      about: 'Family night.',
      pages: ['/movies'],
    }),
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
      'GET /modules/{id}/uses': unused,
      'PUT /modules/{id}': () => {
        isChoresOn = false;
        return kept();
      },
    });
    renderUi(<AdminPage />, { route: '/modules', surface: 'admin' });
    expect(await screen.findByRole('switch', { name: 'Chores' })).toBeChecked();
    // The wall itself cannot be switched off.
    expect(screen.getByRole('switch', { name: 'Today' })).toBeDisabled();
    // Chores' sections are in the Every day fold of the menu.
    await userEvent.click(screen.getByRole('button', { name: 'Every day' }));
    const choresLinks = await screen.findAllByRole('link', { name: /Chores/ });
    expect(choresLinks.length).toBeGreaterThan(0);

    await userEvent.click(screen.getByRole('switch', { name: 'Chores' }));
    expect(await screen.findByRole('switch', { name: 'Chores' })).not.toBeChecked();
    expect(isChoresOn).toBe(false);
    expect(screen.queryByRole('link', { name: /Chores/ })).not.toBeInTheDocument();
  });

  it('says so when the server refuses', async () => {
    stubApi({
      'GET /modules': () => list,
      'GET /modules/{id}/uses': unused,
      'PUT /modules/{id}': () => refuse(403, 'Needs a parent.'),
    });
    renderUi(<AdminPage />, { route: '/modules', surface: 'admin' });
    await userEvent.click(await screen.findByRole('switch', { name: 'Movies' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Needs a parent.');
    expect(screen.getByRole('switch', { name: 'Movies' })).toBeChecked();
  });

  it.each([
    { button: 'Cancel', isOff: false },
    { button: 'Switch off', isOff: true },
  ])('asks first when goals and tiles use it, then $button', async ({ button, isOff }) => {
    const asked: string[] = [];
    let switched: boolean | undefined;
    stubApi({
      'GET /modules': () => list,
      'GET /modules/{id}/uses': ({ path }) => {
        asked.push(path['id'] ?? '');
        return uses({
          goals: [goalUse({ id: 1, title: 'Run 100 miles' })],
          hiddenGoals: 2,
          tiles: 2,
        });
      },
      'PUT /modules/{id}': ({ body }) => {
        switched = body.isEnabled;
        return list;
      },
    });
    renderUi(<AdminPage />, { route: '/modules', surface: 'admin' });
    await userEvent.click(await screen.findByRole('switch', { name: 'Movies' }));
    const dialog = await screen.findByRole('dialog', { name: 'Switch off Movies?' });
    expect(dialog).toHaveTextContent('3 goals and 2 tiles use this');
    expect(dialog).toHaveTextContent('Run 100 miles');
    expect(dialog).toHaveTextContent('and 2 more');
    expect(dialog).toHaveTextContent('Goals pause. Tiles keep their place and say it is off.');
    expect(asked).toEqual(['movies']);
    await userEvent.click(screen.getByRole('button', { name: button }));
    expect(await screen.findByRole('switch', { name: 'Movies' })).toBeInTheDocument();
    expect(switched).toBe(isOff ? false : undefined);
  });

  it('switches a module on without asking', async () => {
    const asked: string[] = [];
    let switched: boolean | undefined;
    stubApi({
      'GET /modules': () =>
        moduleList({
          modules: list.modules.map((module) =>
            module.id === 'movies' ? { ...module, isEnabled: false } : module,
          ),
        }),
      'GET /modules/{id}/uses': ({ path }) => {
        asked.push(path['id'] ?? '');
        return unused();
      },
      'PUT /modules/{id}': ({ body }) => {
        switched = body.isEnabled;
        return list;
      },
    });
    renderUi(<AdminPage />, { route: '/modules', surface: 'admin' });
    await userEvent.click(await screen.findByRole('switch', { name: 'Movies' }));
    await waitFor(() => {
      expect(switched).toBe(true);
    });
    expect(asked).toEqual([]);
  });
});
