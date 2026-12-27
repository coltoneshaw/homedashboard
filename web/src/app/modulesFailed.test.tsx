import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { board, moduleEntry, moduleList, personList, session, themes } from '@/test/wireFixtures';
import { App } from './App';

/**
A kid's screen whose list of modules fails until `heal` is called.
*/
function failing() {
  const server = { isDown: true };
  stubApi({
    'GET /session': () => session({ kind: 'pin', canAdmin: false, personId: 3, role: 'kid' }),
    'GET /modules': () =>
      server.isDown
        ? refuse(500, 'Something went wrong.')
        : moduleList({
            modules: [
              moduleEntry({
                id: 'today',
                name: 'Today',
                about: '',
                isEnabled: true,
                isCore: true,
                pages: ['/today'],
              }),
            ],
          }),
    'GET /people': () => personList(),
    'GET /themes': () => themes({ themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /boards/{key}': () => board(),
  });
  return {
    heal: () => {
      server.isDown = false;
    },
  };
}

describe('a screen whose list of modules fails', () => {
  it('draws no tile and no page in the dock, only the error and Try again', async () => {
    const server = failing();
    // A real screen: a failed list is never read as "no server, so everything".
    renderUi(<App />, { route: '/today', isServerless: false });
    expect(await screen.findByText('Could not load the screens')).toBeVisible();
    expect(screen.queryByRole('navigation')).toBeNull();
    expect(screen.queryByRole('button', { name: /full screen/ })).toBeNull();
    server.heal();
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByRole('navigation', { name: 'Screens' })).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByText('Could not load the screens')).toBeNull();
    });
  });
});
