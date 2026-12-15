import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  integration,
  integrationAccount,
  integrationRun,
  personList,
  plannedIntegration,
} from '@/test/wireFixtures';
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

  it('lets a parent connect their own account, and forget one', async () => {
    const asked: string[] = [];
    let google = integration({
      key: 'google_calendar',
      name: 'Google Calendar',
      fields: [],
      isPerPerson: true,
      canSync: true,
      accounts: [
        integrationAccount({
          personId: 2,
          state: 'failing',
          failure: 'It needs connecting again.',
        }),
      ],
    });
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /people': () => personList(),
      'GET /integrations': () => ({ integrations: [google] }),
      'POST /integrations/{key}/authorize': ({ path }) => {
        asked.push(path['key'] ?? '');
        // The browser leaves for Google with this; the test stays put.
        return { url: '#sent-to-google' };
      },
      'DELETE /integrations/{key}/accounts/{personId}': ({ path }) => {
        asked.push(`forget ${path['personId'] ?? ''}`);
        google = { ...google, state: 'needs_connecting', accounts: [] };
        return google;
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const accounts = within(
      await screen.findByRole('list', { name: 'Connected to Google Calendar' }),
    );
    expect(accounts.getByText('Haley')).toBeVisible();
    expect(accounts.getByText('It needs connecting again.')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Connect my account' }));
    await waitFor(() => {
      expect(location.hash).toBe('#sent-to-google');
    });

    await userEvent.click(accounts.getByRole('button', { name: 'Disconnect' }));
    await userEvent.click(
      within(await screen.findByRole('dialog')).getByRole('button', { name: 'Disconnect' }),
    );
    expect(await screen.findByText('Needs connecting')).toBeVisible();
    // Nothing to read until someone has connected.
    expect(screen.getByRole('button', { name: 'Sync now' })).toBeDisabled();
    expect(asked).toEqual(['google_calendar', 'forget 2']);
  });

  it('says how it has been doing, syncs on request and shows the fetch log', async () => {
    let budget = integration({
      key: 'budget',
      name: 'Budget',
      state: 'failing',
      failure: 'It did not answer.',
      failures: 3,
      fields: [],
      canSync: true,
      okAt: '2026-12-14T15:00:00Z',
      nextSyncAt: '2026-12-14T17:00:00Z',
    });
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /integrations': () => ({ integrations: [budget] }),
      'POST /integrations/{key}/sync': () => {
        budget = { ...budget, state: 'connected', failure: '', failures: 0 };
        return budget;
      },
      'GET /integrations/{key}/runs': () => ({
        runs: [
          integrationRun({
            id: 2,
            isOk: false,
            failure: 'It did not answer.',
            fetched: 0,
            changed: 0,
          }),
          integrationRun({ id: 1, cause: 'manual', fetched: 31, changed: 4 }),
        ],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const card = within(await screen.findByRole('listitem', { name: 'Budget' }));
    expect(card.getByText(/It has failed 3 times in a row\./)).toBeVisible();
    expect(card.getByText(/Last answered Dec 14, 9:00 AM\./)).toBeVisible();
    expect(card.getByText(/Read next Dec 14, 11:00 AM\./)).toBeVisible();

    await userEvent.click(card.getByRole('button', { name: 'Fetch log' }));
    const log = within(await screen.findByRole('dialog', { name: 'Fetch log: Budget' }));
    const rows = await log.findAllByRole('row');
    expect(rows).toHaveLength(3);
    expect(rows[1]).toHaveTextContent('On its timer');
    expect(rows[1]).toHaveTextContent('It did not answer.');
    expect(rows[2]).toHaveTextContent('Asked for');
    expect(rows[2]).toHaveTextContent('Worked');
    expect(rows[2]).toHaveTextContent('31');
    await userEvent.keyboard('{Escape}');

    await userEvent.click(card.getByRole('button', { name: 'Sync now' }));
    expect(await card.findByText('Connected')).toBeVisible();
    expect(card.queryByText('The last try failed')).toBeNull();
  });

  it('says what happened when a parent comes back from connecting', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /integrations': () => ({
        integrations: [integration({ key: 'budget', name: 'Budget', fields: [] })],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations?failed=budget', surface: 'admin' });
    expect(await screen.findByRole('alert')).toHaveTextContent('Budget was not connected');
  });
});
