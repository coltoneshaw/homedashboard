import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useLocation } from 'react-router';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  integration,
  integrationAccount,
  integrationField,
  integrationHeld,
  integrationOAuth,
  integrationTest,
  personList,
  plannedIntegration,
  session,
} from '@/test/wireFixtures';
import { holdWrites } from '@/test/holdWrites';
import { AdminPage } from './AdminPage';

/**
A budget whose server waits for a pick.
*/
const waitingBudget = () =>
  integration({
    key: 'budget',
    name: 'Budget',
    state: 'needs_choice',
    fields: [integrationField({ key: 'budget', label: 'Budget', value: '', kind: 'choice' })],
    needs: { field: 'budget', message: 'Pick which budget to use.' },
  });

function Where() {
  return <output aria-label="where">{useLocation().search}</output>;
}

describe('IntegrationsAdmin', () => {
  it('says what each needs, never asks for a secret, and lists the planned ones apart', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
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
    expect(home.queryByText(/INTEGRATION_/)).toBeNull();
    expect(home.queryByText('The server needs starting with')).toBeNull();
    expect(home.getByRole('button', { name: 'Check now' })).toBeDisabled();
    expect(home.queryByRole('textbox')).toBeNull();

    const planned = screen.getByRole('rowheader', { name: 'Strava' }).closest('tr');
    expect(planned).toHaveTextContent('Phase 8: fitness.');
  });

  it('saves a setting from its dialog, then checks and shows why it is failing', async () => {
    let kept = integration({ state: 'ready' });
    const saved: unknown[] = [];
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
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
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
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

  it('connects an account for whichever profile is picked, and forgets one', async () => {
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
          label: 'jo@example.test',
          state: 'failing',
          failure: 'It needs connecting again.',
        }),
      ],
    });
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /people': () => personList(),
      'GET /integrations': () => ({ integrations: [google] }),
      'POST /integrations/{key}/authorize': ({ path, body }) => {
        asked.push(`${path['key'] ?? ''} for ${String(body.personId)}`);
        // The browser leaves for Google with this; the test stays put.
        return { url: `#sent-to-google-${String(body.personId)}` };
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
    // Whose profile, and which account it turned out to be.
    expect(await accounts.findByText('Jo')).toBeVisible();
    expect(accounts.getByText('jo@example.test')).toBeVisible();
    expect(accounts.getByText('It needs connecting again.')).toBeVisible();

    // Another account is for whoever is picked, and only those without one
    // are offered.
    await userEvent.click(await screen.findByRole('button', { name: 'Connect another account' }));
    const who = within(
      await screen.findByRole('dialog', { name: 'Whose Google Calendar account is it?' }),
    );
    expect(who.queryByRole('button', { name: /Jo/ })).toBeNull();
    await userEvent.click(who.getByRole('button', { name: /Wren/ }));
    await waitFor(() => {
      expect(location.hash).toBe('#sent-to-google-4');
    });

    // One that is failing is connected again as the same profile.
    await userEvent.click(accounts.getByRole('button', { name: 'Connect Jo again' }));
    await waitFor(() => {
      expect(location.hash).toBe('#sent-to-google-2');
    });

    await userEvent.click(accounts.getByRole('button', { name: 'Disconnect Jo' }));
    await userEvent.click(
      within(await screen.findByRole('dialog')).getByRole('button', { name: 'Disconnect' }),
    );
    expect(await screen.findByText('Needs connecting')).toBeVisible();
    // Nothing to read until someone has connected.
    expect(screen.getByRole('button', { name: 'Sync now' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Connect an account' })).toBeEnabled();
    expect(asked).toEqual(['google_calendar for 4', 'google_calendar for 2', 'forget 2']);
  });

  it("connects the household's one account as whoever is asking, and picks from its list", async () => {
    const asked: unknown[] = [];
    let budget = integration({
      key: 'budget',
      name: 'Budget',
      state: 'needs_connecting',
      isPerPerson: true,
      isShared: true,
      canSync: true,
      fields: [
        integrationField({
          key: 'budget',
          label: 'Budget',
          help: 'Which of your YNAB budgets to read.',
          value: 'last-used',
          isRequired: false,
          kind: 'choice',
        }),
      ],
    });
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /people': () => personList(),
      'GET /session': () => session({ personId: 1, kind: 'pin', role: 'parent', canAdmin: true }),
      'GET /integrations': () => ({ integrations: [budget] }),
      'POST /integrations/{key}/authorize': ({ body }) => {
        asked.push(body.personId);
        budget = { ...budget, state: 'connected', accounts: [integrationAccount()] };
        return { url: '#sent-to-ynab' };
      },
      'GET /integrations/{key}/fields/{field}/choices': () => ({
        choices: [
          { value: 'last-used', label: 'Whichever was opened last' },
          { value: 'b-1', label: 'Family' },
        ],
      }),
      'PUT /integrations/{key}': ({ body }) => {
        asked.push(body.settings);
        return budget;
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    // Nobody is asked whose it is: it is the household's.
    await userEvent.click(await screen.findByRole('button', { name: 'Connect an account' }));
    await waitFor(() => {
      expect(location.hash).toBe('#sent-to-ynab');
    });
    expect(screen.queryByRole('dialog')).toBeNull();

    await userEvent.click(screen.getByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Budget' }));
    await dialog.findByRole('option', { name: 'Family' });
    await userEvent.selectOptions(dialog.getByRole('combobox', { name: 'Budget' }), 'Family');
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(asked).toEqual([1, { budget: 'b-1' }]);
    });
  });

  it('offers one thing to do next, and a way to its logs', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /people': () => personList(),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'budget',
            name: 'Budget',
            fields: [],
            isPerPerson: true,
            isShared: true,
            canSync: true,
            accounts: [integrationAccount({ personId: 1 })],
          }),
        ],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const card = within(await screen.findByRole('listitem', { name: 'Budget' }));
    expect(card.getByRole('button', { name: 'Sync now' })).toBeEnabled();
    // The household's account is connected: there is no second one to add.
    expect(card.queryByRole('button', { name: /Connect an/ })).toBeNull();
    // A sync asks the same thing a check would, so there is one button.
    expect(card.queryByRole('button', { name: 'Check now' })).toBeNull();
    expect(card.getByRole('link', { name: 'Logs' })).toHaveAttribute(
      'href',
      '/admin/logs?about=budget',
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
      'GET /modules': () => ({ modules: [], widgets: [] }),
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

  it.each([
    ['done', 'Connected.'],
    ['denied', 'Sign-in was refused.'],
    ['expired', 'That took too long. Try again.'],
    ['failed', 'Could not connect.'],
  ])('says how connecting ended when a parent comes back: %s', async (outcome, sentence) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'budget',
            name: 'Budget',
            fields: [],
            state: 'connected',
            accounts: [integrationAccount()],
          }),
        ],
      }),
    });
    renderUi(<AdminPage />, {
      route: `/integrations?connect=${outcome}&integration=budget`,
      surface: 'admin',
    });
    const row = within(await screen.findByRole('listitem', { name: 'Budget' }));
    expect(await row.findByText(sentence)).toBeVisible();
  });

  it.each([
    ['not connected', { state: 'needs_connecting' as const, accounts: [] }],
    ['connected with no account', { state: 'connected' as const, accounts: [] }],
    ['an account but failing', { state: 'failing' as const, accounts: [integrationAccount()] }],
  ])('shows no Connected. from a crafted link when the server says %s', async (_name, server) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [integration({ key: 'budget', name: 'Budget', fields: [], ...server })],
      }),
    });
    renderUi(<AdminPage />, {
      route: '/integrations?connect=done&integration=budget',
      surface: 'admin',
    });
    expect(await screen.findByRole('listitem', { name: 'Budget' })).toBeVisible();
    expect(screen.queryByText('Connected.')).toBeNull();
  });

  it('cleans the landing words from the address once they are read', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'budget',
            name: 'Budget',
            fields: [],
            accounts: [integrationAccount()],
          }),
        ],
      }),
    });
    renderUi(
      <>
        <AdminPage />
        <Where />
      </>,
      { route: '/integrations?connect=done&integration=budget', surface: 'admin' },
    );
    expect(await screen.findByText('Connected.')).toBeVisible();
    await waitFor(() => {
      expect(screen.getByLabelText('where')).toHaveTextContent('');
    });
  });

  it.each([
    ['no_seal_key', 'Set INTEGRATIONS_SEAL_KEY on the server, then restart it.'],
    ['no_public_url', 'Set PUBLIC_URL on the server to the address this site opens at.'],
    ['public_url_not_https', 'This service takes only https. Set PUBLIC_URL to an https address.'],
    ['missing_client', 'Type the client ID and client secret in Set up.'],
  ] as const)('shows the redirect address and offers no Connect when %s', async (why, sentence) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /people': () => personList(),
      'GET /session': () => session({ personId: 1, kind: 'pin', role: 'parent', canAdmin: true }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'ynab',
            name: 'YNAB',
            fields: [],
            state: 'needs_connecting',
            isPerPerson: true,
            oauth: integrationOAuth({ canConnect: false, cannotConnectBecause: why }),
          }),
        ],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'YNAB' }));
    expect(
      row.getByText('http://wall.test/api/v1/integrations/ynab/authorize/callback'),
    ).toBeVisible();
    expect(row.getByText(sentence)).toBeVisible();
    expect(row.queryByRole('button', { name: /Connect/ })).toBeNull();
    expect(row.getByRole('button', { name: 'Copy the YNAB redirect address' })).toBeVisible();
  });

  it('offers Connect when it can connect', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /people': () => personList(),
      'GET /session': () => session({ personId: 1, kind: 'pin', role: 'parent', canAdmin: true }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'ynab',
            name: 'YNAB',
            fields: [],
            state: 'needs_connecting',
            isPerPerson: true,
            oauth: integrationOAuth(),
          }),
        ],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    expect(await screen.findByRole('button', { name: 'Connect an account' })).toBeEnabled();
  });

  it.each([
    [{ state: 'connected' }, 'Answered.'],
    [{ state: 'not_set_up' }, 'Not set up yet. Set the address and keys first.'],
  ] as const)('tests the connection and says what came back: %j', async (answer, words) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [integration()] }),
      'POST /integrations/{key}/test': () => integrationTest({ ...answer }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Test' }));
    expect(await screen.findByText(words)).toBeVisible();
  });

  it.each([
    ['wrong_key', '', 'The key was refused. Type it again in Edit, or connect again.'],
    [
      'missing_permission',
      'items.read',
      'The key works but is not allowed to do this. Give it items.read.',
    ],
    ['unreachable', '', 'It did not answer. Check the address and that the service is running.'],
  ] as const)(
    'a failed test says what to do once, in the failure box: %s',
    async (kind, missing, words) => {
      let kept = integration();
      stubApi({
        'GET /modules': () => ({ modules: [], widgets: [] }),
        'GET /integrations': () => ({ integrations: [kept] }),
        'POST /integrations/{key}/test': () => {
          kept = integration({
            state: 'failing',
            failure: 'It did not work.',
            failureKind: kind,
            failureMissing: missing,
          });
          return integrationTest({ state: kind, missing });
        },
      });
      renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
      await userEvent.click(await screen.findByRole('button', { name: 'Test' }));
      expect(await screen.findByText('The last try failed')).toBeVisible();
      expect(screen.getAllByText(words)).toHaveLength(1);
      expect(screen.queryByText('It did not work.')).toBeNull();
    },
  );

  it.each([
    [422, 'That address is not valid.'],
    [403, 'This needs a parent.'],
  ])('shows the server sentence when a test is refused with %i', async (status, sentence) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [integration()] }),
      'POST /integrations/{key}/test': () => refuse(status, sentence),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Test' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(sentence);
  });

  it.each([
    ['wrong_key', '', 'The key was refused. Type it again in Edit, or connect again.'],
    [
      'missing_permission',
      'items.read',
      'The key works but is not allowed to do this. Give it items.read.',
    ],
    ['unreachable', '', 'It did not answer. Check the address and that the service is running.'],
  ] as const)('says what to do about a stored failure, once: %s', async (kind, missing, words) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            state: 'failing',
            failure: 'It did not work.',
            failureKind: kind,
            failureMissing: missing,
          }),
        ],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    expect(await screen.findAllByText(words)).toHaveLength(1);
  });

  it.each([
    ['an unknown connect value', 'connect=sideways&integration=budget'],
    ['an unknown integration key', 'connect=done&integration=whatever'],
    ['an unknown key and an unknown value', 'connect=sideways&integration=whatever'],
    ['no integration at all', 'connect=done'],
  ])('says nothing for %s', async (_name, query) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [integration({ key: 'budget', name: 'Budget', fields: [] })],
      }),
    });
    renderUi(<AdminPage />, { route: `/integrations?${query}`, surface: 'admin' });
    expect(await screen.findByRole('listitem', { name: 'Budget' })).toBeVisible();
    expect(
      screen.queryByText(/is connected|Not connected|took too long|Could not connect/),
    ).toBeNull();
  });

  it('shows a pick the server waits for, saves it, and the row reads connected', async () => {
    let kept = integration({
      key: 'budget',
      name: 'Budget',
      state: 'needs_choice',
      fields: [
        integrationField({ key: 'address', label: 'Address', value: 'https://budget.test' }),
        integrationField({ key: 'budget', label: 'Budget', value: '', kind: 'choice' }),
      ],
      needs: { field: 'budget', message: 'Pick which budget to use.' },
    });
    const saved: unknown[] = [];
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [kept] }),
      'GET /integrations/{key}/fields/{field}/choices': ({ path }) => {
        saved.push(`${path['key']}/${path['field']}`);
        return {
          choices: [
            { value: 'b-1', label: 'Family' },
            { value: 'b-2', label: 'Trips' },
          ],
        };
      },
      'PUT /integrations/{key}': ({ body }) => {
        saved.push(body.settings);
        kept = integration({
          key: 'budget',
          name: 'Budget',
          state: 'connected',
          fields: [
            integrationField({ key: 'budget', label: 'Budget', value: 'b-2', kind: 'choice' }),
          ],
        });
        return kept;
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Budget' }));
    expect(row.getByText('Needs a choice')).toBeVisible();
    expect(row.getByText('Pick which budget to use.')).toBeVisible();
    // A choice waiting is not a failure.
    expect(row.queryByText('The last try failed')).toBeNull();
    await row.findByRole('option', { name: 'Trips' });
    // Nothing picked: Save waits.
    expect(row.getByRole('button', { name: 'Save' })).toBeDisabled();
    await userEvent.selectOptions(row.getByRole('combobox'), 'Trips');
    await userEvent.click(row.getByRole('button', { name: 'Save' }));
    expect(await row.findByText('Connected')).toBeVisible();
    expect(row.queryByText('Pick which budget to use.')).toBeNull();
    expect(saved).toContain('budget/budget');
    // The other settings ride along: the server replaces them all.
    expect(saved).toContainEqual({ address: 'https://budget.test', budget: 'b-2' });
  });

  it.each([
    [422, 'That budget is not in this account.'],
    [403, 'This needs a parent.'],
  ])('shows the server sentence when a pick is refused with %i', async (status, sentence) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'budget',
            name: 'Budget',
            state: 'needs_choice',
            fields: [
              integrationField({ key: 'budget', label: 'Budget', value: '', kind: 'choice' }),
            ],
            needs: { field: 'budget', message: 'Pick which budget to use.' },
          }),
        ],
      }),
      'GET /integrations/{key}/fields/{field}/choices': () => ({
        choices: [{ value: 'b-1', label: 'Family' }],
      }),
      'PUT /integrations/{key}': () => refuse(status, sentence),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Budget' }));
    await row.findByRole('option', { name: 'Family' });
    await userEvent.selectOptions(row.getByRole('combobox'), 'Family');
    await userEvent.click(row.getByRole('button', { name: 'Save' }));
    expect(await row.findByText(sentence)).toBeVisible();
  });

  it.each([
    { walksAway: false, log: ['refused', 'pin', 'saved', 'left'] },
    { walksAway: true, log: ['refused'] },
  ])(
    "asks for a parent's PIN when a locked screen refuses a pick; walks away $walksAway",
    async ({ walksAway, log: expected }) => {
      const log: string[] = [];
      const server = { isSignedIn: false };
      let kept = waitingBudget();
      stubApi({
        'GET /modules': () => ({ modules: [], widgets: [] }),
        'GET /people': () => personList(),
        'GET /integrations': () => ({ integrations: [kept] }),
        'GET /integrations/{key}/fields/{field}/choices': () => ({
          choices: [{ value: 'b-1', label: 'Family' }],
        }),
        'POST /session/pin': () => {
          server.isSignedIn = true;
          log.push('pin');
          return session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
        },
        'DELETE /session/pin': () => {
          server.isSignedIn = false;
          log.push('left');
          return new Response(null, { status: 204 });
        },
        'PUT /integrations/{key}': () => {
          if (!server.isSignedIn) {
            log.push('refused');
            return refuse(423, 'This screen is locked.');
          }
          log.push('saved');
          kept = integration({
            key: 'budget',
            name: 'Budget',
            state: 'connected',
            fields: [
              integrationField({ key: 'budget', label: 'Budget', value: 'b-1', kind: 'choice' }),
            ],
          });
          return kept;
        },
      });
      renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
      const row = within(await screen.findByRole('listitem', { name: 'Budget' }));
      await row.findByRole('option', { name: 'Family' });
      await userEvent.selectOptions(row.getByRole('combobox'), 'Family');
      await userEvent.click(row.getByRole('button', { name: 'Save' }));
      // Admin asks as the wall does: a parent's PIN, then the pick again.
      const gate = await screen.findByRole('dialog', {
        name: "A parent's PIN, to change this on a locked screen",
      });
      if (walksAway) {
        await userEvent.keyboard('{Escape}');
        await waitFor(() => {
          expect(gate).not.toBeInTheDocument();
        });
        // Nothing stored: the pick still waits, and Save is there to try again.
        expect(row.getByText('Pick which budget to use.')).toBeVisible();
        expect(row.getByRole('button', { name: 'Save' })).toBeVisible();
      } else {
        for (const digit of '1234') {
          await userEvent.click(within(gate).getByRole('button', { name: digit }));
        }
        expect(await row.findByText('Connected')).toBeVisible();
      }
      await waitFor(() => {
        expect(log).toEqual(expected);
      });
    },
  );

  it('says so and keeps Save off when there is nothing to pick from', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'budget',
            name: 'Budget',
            state: 'needs_choice',
            fields: [
              integrationField({ key: 'budget', label: 'Budget', value: '', kind: 'choice' }),
            ],
            needs: { field: 'budget', message: 'Pick which budget to use.' },
          }),
        ],
      }),
      'GET /integrations/{key}/fields/{field}/choices': () => ({ choices: [] }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Budget' }));
    expect(await row.findByText('Nothing to pick from.')).toBeVisible();
    expect(row.getByRole('button', { name: 'Save' })).toBeDisabled();
  });

  it('picks from a long list of long names', async () => {
    const choices = Array.from({ length: 50 }, (_unused, index) => ({
      value: `b-${String(index)}`,
      label: `Household budget number ${String(index)} for the whole family and every trip we take`,
    }));
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'budget',
            name: 'Budget',
            state: 'needs_choice',
            fields: [
              integrationField({ key: 'budget', label: 'Budget', value: '', kind: 'choice' }),
            ],
            needs: { field: 'budget', message: 'Pick which budget to use.' },
          }),
        ],
      }),
      'GET /integrations/{key}/fields/{field}/choices': () => ({ choices }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Budget' }));
    const last = choices[49]?.label ?? '';
    // A long list is searchable: the options are there once it is opened.
    const search = await row.findByRole('combobox', { name: /Pick which budget/ });
    await userEvent.click(search);
    await userEvent.type(search, 'number 49 ');
    await userEvent.click(await screen.findByRole('option', { name: last, hidden: true }));
    expect(row.getByRole('button', { name: 'Save' })).toBeEnabled();
  });

  it('keeps Save on for the budget that is shown, and says why the list failed', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'budget',
            name: 'Budget',
            state: 'needs_choice',
            fields: [
              integrationField({
                key: 'budget',
                label: 'Budget',
                value: 'last-used',
                kind: 'choice',
              }),
            ],
            needs: { field: 'budget', message: 'Pick which budget to use.' },
          }),
        ],
      }),
      'GET /integrations/{key}/fields/{field}/choices': () => refuse(502, 'YNAB did not answer.'),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Budget' }));
    expect(await row.findByText('YNAB did not answer.')).toBeVisible();
    expect(row.getByRole('button', { name: 'Save' })).toBeEnabled();
  });

  it('shows no picker for an integration that waits for nothing', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [integration({ name: 'Budget' })] }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Budget' }));
    expect(row.queryByRole('combobox')).toBeNull();
    expect(row.queryByText('Needs a choice')).toBeNull();
  });

  it('folds what an integration has brought in under its name, and opens one onto what is inside', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /people': () => personList(),
      'GET /session': () => session({ personId: 1, kind: 'pin', role: 'parent', canAdmin: true }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'google_calendar',
            name: 'Google Calendar',
            module: 'calendar',
            holdsLabel: 'Calendars',
            canOpenHolds: true,
            holds: [
              integrationHeld({ id: '6', name: 'Family', detail: '88 events' }),
              { id: '7', name: 'Work', detail: 'Hidden' },
            ],
          }),
        ],
      }),
      'GET /integrations/{key}/holds/{id}': ({ path }) => ({
        items: [
          integrationHeld({
            id: `in-${path['id'] ?? ''}`,
            name: 'Soccer practice',
            detail: 'Tuesday, December 15, 5:00 to 6:00',
          }),
        ],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const heading = await screen.findByRole('button', { name: /Calendars\s*2/ });
    // It links to where its module is set up.
    expect(
      within(screen.getByRole('main')).getByRole('link', { name: 'Calendar' }),
    ).toHaveAttribute('href', '/admin/calendar');
    expect(heading).toHaveAttribute('aria-expanded', 'false');
    await userEvent.click(heading);
    const family = await screen.findByRole('row', { name: /Family/ });
    expect(family).toHaveTextContent('88 events');
    expect(screen.getByRole('row', { name: /Work/ })).toHaveTextContent('Hidden');
    await userEvent.click(within(family).getByText('Family'));
    const panel = within(await screen.findByRole('dialog', { name: 'Family' }));
    expect(await panel.findByRole('row', { name: /Soccer practice/ })).toHaveTextContent(
      'Tuesday, December 15, 5:00 to 6:00',
    );
  });

  it('two quick taps on Connect an account start one sign-in', async () => {
    let started = 0;
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /people': () => personList(),
      'GET /session': () => session({ personId: 1, kind: 'pin', role: 'parent', canAdmin: true }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'budget',
            name: 'Budget',
            state: 'needs_connecting',
            isPerPerson: true,
            isShared: true,
            fields: [],
          }),
        ],
      }),
      'POST /integrations/{key}/authorize': () => {
        started += 1;
        return { url: '#sent-again' };
      },
    });
    const { release } = holdWrites();
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const connect = await screen.findByRole('button', { name: 'Connect an account' });
    await userEvent.click(connect);
    await userEvent.click(connect);
    release();
    await waitFor(() => {
      expect(location.hash).toBe('#sent-again');
    });
    expect(started).toBe(1);
  });
});
