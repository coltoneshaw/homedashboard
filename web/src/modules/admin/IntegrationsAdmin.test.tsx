import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { integration, plannedIntegration } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

describe('IntegrationsAdmin', () => {
  it('says what each needs, and never asks for a secret', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({ state: 'needs_setup', missingEnv: ['INTEGRATION_HOME_ASSISTANT_TOKEN'] }),
          plannedIntegration(),
        ],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const list = await screen.findByRole('list', { name: 'Integrations' });
    const home = within(within(list).getByRole('listitem', { name: 'Home Assistant' }));
    expect(home.getByText('Needs setting up')).toBeVisible();
    expect(home.getByText('INTEGRATION_HOME_ASSISTANT_TOKEN')).toBeVisible();
    expect(home.getByRole('button', { name: 'Check now' })).toBeDisabled();
    // The only thing to type is the address.
    expect(home.getAllByRole('textbox')).toHaveLength(1);

    const strava = within(within(list).getByRole('listitem', { name: 'Strava' }));
    expect(strava.getByText('Planned')).toBeVisible();
    expect(strava.queryByRole('button')).toBeNull();
  });

  it('saves a field, then checks and shows why it is failing', async () => {
    let kept = integration({ state: 'ready' });
    const saved: unknown[] = [];
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /integrations': () => ({ integrations: [kept] }),
      'PUT /integrations/{key}': ({ path, body }) => {
        saved.push([path['key'], body.settings]);
        const address = body.settings['url'] ?? '';
        kept = integration({
          state: 'ready',
          fields: kept.fields.map((field) => ({ ...field, value: address })),
        });
        return kept;
      },
      'POST /integrations/{key}/check': () => {
        kept = { ...kept, state: 'failing', failure: 'It did not answer.' };
        return kept;
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const address = await screen.findByRole('textbox', { name: /Address/ });
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    await userEvent.clear(address);
    await userEvent.type(address, 'https://ha.home:8123');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByDisplayValue('https://ha.home:8123')).toBeVisible();
    expect(saved).toEqual([['home_assistant', { url: 'https://ha.home:8123' }]]);

    await userEvent.click(screen.getByRole('button', { name: 'Check now' }));
    expect(await screen.findByText('Not answering')).toBeVisible();
    expect(screen.getByText('It did not answer.')).toBeVisible();
  });
});
