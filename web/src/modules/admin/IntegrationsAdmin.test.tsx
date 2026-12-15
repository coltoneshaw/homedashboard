import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  integration,
  integrationAccount,
  personList,
  plannedIntegration,
  session,
} from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

describe('IntegrationsAdmin', () => {
  it('says what each needs, never asks for a secret, and lists the planned ones apart', async () => {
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
    const list = within(await screen.findByRole('list', { name: 'Integrations' }));
    // Only what a module has built is a row to work in.
    expect(list.getAllByRole('listitem')).toHaveLength(1);
    const home = within(list.getByRole('listitem', { name: 'Home Assistant' }));
    expect(home.getByText('Needs setting up')).toBeVisible();
    expect(home.getByText('INTEGRATION_HOME_ASSISTANT_TOKEN')).toBeVisible();
    expect(home.getByRole('button', { name: 'Check now' })).toBeDisabled();
    expect(home.queryByRole('textbox')).toBeNull();

    const planned = screen.getByRole('rowheader', { name: 'Strava' }).closest('tr');
    expect(planned).toHaveTextContent('Phase 8: fitness.');
  });

  it('saves a setting from its dialog, then checks and shows why it is failing', async () => {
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
    await userEvent.click(await screen.findByRole('button', { name: 'Settings' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Home Assistant settings' }));
    const address = dialog.getByRole('textbox', { name: /Address/ });
    await userEvent.clear(address);
    await userEvent.type(address, 'https://ha.home:8123');
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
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

  it('offers one thing to do: nothing more to connect once my account is', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /people': () => personList(),
      'GET /session': () => session({ personId: 1 }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'google_calendar',
            name: 'Google Calendar',
            fields: [],
            isPerPerson: true,
            canSync: true,
            accounts: [integrationAccount({ personId: 1 })],
          }),
        ],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const card = within(await screen.findByRole('listitem', { name: 'Google Calendar' }));
    expect(card.getByRole('button', { name: 'Sync now' })).toBeEnabled();
    await waitFor(() => {
      expect(card.queryByRole('button', { name: /Connect my account/ })).toBeNull();
    });
    // A sync asks the same thing a check would, so there is one button.
    expect(card.queryByRole('button', { name: 'Check now' })).toBeNull();
    expect(card.getByRole('link', { name: 'Logs' })).toHaveAttribute(
      'href',
      '/admin/logs?integration=google_calendar',
    );
  });

  it('says how it has been doing and syncs on request', async () => {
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
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const card = within(await screen.findByRole('listitem', { name: 'Budget' }));
    expect(
      card.getByText(
        'Last answered Dec 14, 9:00 AM · Failed 3 times in a row · Read next Dec 14, 11:00 AM',
      ),
    ).toBeVisible();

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
