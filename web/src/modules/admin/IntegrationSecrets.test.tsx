import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { integration, integrationSecret, personList } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

const TYPED = 'sample-key';

interface Written {
  method: string;
  name: string;
  body?: unknown;
}

function open(secrets: ReturnType<typeof integrationSecret>[], written: Written[] = []) {
  // returns the render, for its query client
  stubApi({
    'GET /modules': () => ({ modules: [] }),
    'GET /people': () => personList(),
    'GET /integrations': () => ({ integrations: [integration({ state: 'ready', secrets })] }),
    'PUT /integrations/{key}/secrets/{name}': ({ path, body }) => {
      written.push({ method: 'PUT', name: path['name'] ?? '', body });
    },
    'DELETE /integrations/{key}/secrets/{name}': ({ path }) => {
      written.push({ method: 'DELETE', name: path['name'] ?? '' });
    },
  });
  return renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
}

describe('what Admin says about where keys come from', () => {
  const ENV_LINE = 'Set on the server. It cannot be changed here.';
  const OFF_LINE = 'Keys cannot be typed on this server yet.';
  const noSeal = { canType: false, cannotTypeBecause: 'no_seal_key' as const };
  const held = {
    isSet: true,
    source: 'environment' as const,
    canType: false,
    cannotTypeBecause: 'environment' as const,
  };

  it.each([
    { case: 'a key that can be typed', secrets: [{}], env: false, off: false },
    { case: 'a key the environment holds', secrets: [held], env: true, off: false },
    { case: 'no seal key on the server', secrets: [noSeal], env: false, off: true },
    {
      case: 'two keys and no seal key: said once',
      secrets: [noSeal, { name: 'OTHER', label: 'Other key', ...noSeal }],
      env: false,
      off: true,
    },
    {
      case: 'one key from the environment, one that cannot be typed',
      secrets: [held, { name: 'OTHER', label: 'Other key', ...noSeal }],
      env: true,
      off: true,
    },
  ])(
    'for $case: no box of variable names, the two lines only where true',
    async ({ secrets, env, off }) => {
      stubApi({
        'GET /modules': () => ({ modules: [] }),
        'GET /integrations': () => ({
          integrations: [
            integration({
              state: 'needs_setup',
              missingEnv: ['INTEGRATION_HOME_ASSISTANT_TOKEN'],
              secrets: secrets.map((each) => integrationSecret(each)),
            }),
          ],
        }),
      });
      renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
      await screen.findByRole('listitem', { name: 'Home Assistant' });
      expect(screen.queryByText('The server needs starting with')).toBeNull();
      expect(screen.queryByText(/INTEGRATION_/)).toBeNull();
      expect(screen.queryByText('Or type it under Keys.')).toBeNull();
      expect(screen.queryAllByText(ENV_LINE)).toHaveLength(env ? 1 : 0);
      expect(screen.queryAllByText(OFF_LINE)).toHaveLength(off ? 1 : 0);
    },
  );
});

describe('the keys of an integration', () => {
  it.each([
    {
      case: 'not set, and can be typed',
      secret: {},
      says: 'Not set',
      isOff: false,
      canClear: false,
    },
    {
      case: 'typed by a parent',
      secret: {
        isSet: true,
        source: 'typed' as const,
        setAt: '2026-12-23T16:05:00Z',
        setBy: 1,
        help: 'Find it under Profile in Home Assistant.',
      },
      says: 'Set Dec 23 by Alex',
      isOff: false,
      canClear: true,
    },
    {
      case: 'held by the environment',
      secret: {
        isSet: true,
        source: 'environment' as const,
        canType: false,
        cannotTypeBecause: 'environment' as const,
      },
      says: 'Set on the server. It cannot be changed here.',
      isOff: true,
      canClear: false,
    },
    {
      case: 'on a server with no seal key',
      secret: { canType: false, cannotTypeBecause: 'no_seal_key' as const },
      says: 'Not set',
      isOff: true,
      canClear: false,
    },
    {
      case: 'a typed key that no longer opens',
      secret: {
        source: 'typed' as const,
        failure: 'It can no longer be read. Type it again.',
      },
      says: 'It can no longer be read. Type it again.',
      isOff: false,
      canClear: true,
    },
  ])('shows a key $case', async ({ secret, says, isOff, canClear }) => {
    open([integrationSecret(secret)]);
    const row = within(await screen.findByRole('group', { name: 'API key' }));
    expect(row.getAllByText(says).length).toBeGreaterThan(0);
    const field = row.getByLabelText(/API key/);
    expect(field).toHaveAttribute('type', 'password');
    expect(field).toHaveAttribute('autocomplete', 'off');
    if (isOff) expect(field).toBeDisabled();
    else expect(field).toBeEnabled();
    expect(row.getByRole('button', { name: 'Save' })).toHaveProperty('disabled', isOff);
    expect(row.queryByRole('button', { name: 'Clear' }) !== null).toBe(canClear);
    // No show button, ever.
    expect(row.queryByRole('button', { name: /show|hide|visib/i })).toBeNull();
    if (secret.help) expect(row.getByText(secret.help)).toBeVisible();
  });

  it('sends the typed value once, empties the field, and leaves it nowhere in the page', async () => {
    const written: Written[] = [];
    const { client } = open([integrationSecret()], written);
    const row = within(await screen.findByRole('group', { name: 'API key' }));
    const field = row.getByLabelText(/API key/);
    expect(field).toHaveAttribute('maxlength', '4096');
    expect(field).toHaveAttribute('data-1p-ignore');
    await userEvent.type(field, TYPED);
    await userEvent.click(row.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(written).toEqual([{ method: 'PUT', name: 'API_KEY', body: { value: TYPED } }]);
    });
    await waitFor(() => {
      expect(field).toHaveValue('');
    });
    const held = [...document.querySelectorAll('input')].map((input) => input.value);
    expect(held.join(' ')).not.toContain(TYPED);
    expect(document.body.textContent).not.toContain(TYPED);
    // The write leaves nothing in the mutation cache, variables included.
    await waitFor(() => {
      const kept = client
        .getMutationCache()
        .getAll()
        .map((mutation) => JSON.stringify(mutation.state.variables ?? null));
      expect(kept.join(' ')).not.toContain(TYPED);
    });
  });

  it('asks before clearing a typed key, and clears it only on yes', async () => {
    const written: Written[] = [];
    open(
      [
        integrationSecret({
          isSet: true,
          source: 'typed',
          setAt: '2026-12-23T16:05:00Z',
          setBy: 1,
        }),
      ],
      written,
    );
    const row = within(await screen.findByRole('group', { name: 'API key' }));
    await userEvent.click(row.getByRole('button', { name: 'Clear' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Clear the API key?' }));
    expect(written).toEqual([]);
    await userEvent.click(dialog.getByRole('button', { name: 'Keep it' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(written).toEqual([]);
    await userEvent.click(row.getByRole('button', { name: 'Clear' }));
    await userEvent.click(
      within(await screen.findByRole('dialog', { name: 'Clear the API key?' })).getByRole(
        'button',
        { name: 'Clear' },
      ),
    );
    await waitFor(() => {
      expect(written).toEqual([{ method: 'DELETE', name: 'API_KEY' }]);
    });
  });

  it('says which keys an address change cleared', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /people': () => personList(),
      'GET /integrations': () => ({
        integrations: [integration({ state: 'ready', secrets: [integrationSecret()] })],
      }),
      'PUT /integrations/{key}': () => ({
        ...integration({ state: 'ready', secrets: [integrationSecret()] }),
        secretsCleared: ['API_KEY'],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Settings' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Home Assistant settings' }));
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(
      await screen.findByText('API key cleared. Type it again for the new address.'),
    ).toBeVisible();
  });
});
