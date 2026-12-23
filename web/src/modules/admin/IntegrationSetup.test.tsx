import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  integration,
  integrationChoice,
  integrationField,
  integrationSecret,
} from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

const TYPED = 'made-up-key-value';
const ENV_LINE = 'Set on the server. It cannot be changed here.';
const OFF_LINE = 'Keys cannot be typed on this server yet.';
const noSeal = { canType: false, cannotTypeBecause: 'no_seal_key' as const };
const held = {
  isSet: true,
  source: 'environment' as const,
  canType: false,
  cannotTypeBecause: 'environment' as const,
};

function show(overrides: Parameters<typeof integration>[0], writes: unknown[] = []) {
  let kept = integration(overrides);
  stubApi({
    'GET /modules': () => ({ modules: [] }),
    'GET /integrations': () => ({ integrations: [kept] }),
    'GET /integrations/{key}/fields/{field}/choices': ({ path }) => ({
      choices: [
        integrationChoice({ value: `${path['field']}-1`, label: `One of ${path['field']}` }),
        integrationChoice({ value: `${path['field']}-2`, label: `Two of ${path['field']}` }),
      ],
    }),
    'PUT /integrations/{key}': ({ body }) => {
      writes.push(
        body.secrets === undefined
          ? ['settings', body.settings]
          : ['write', body.settings, body.secrets],
      );
      kept = {
        ...kept,
        fields: kept.fields.map((f) => ({ ...f, value: body.settings[f.key] ?? f.value })),
      };
      return kept;
    },
    'DELETE /integrations/{key}/secrets/{name}': ({ path }) => {
      writes.push(['clear', path['name']]);
    },
  });
  return renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
}

describe('the card says what is missing once and offers one button', () => {
  it.each([
    {
      case: 'an address and a key missing',
      state: 'needs_setup' as const,
      fields: [integrationField({ value: '', label: 'Mealie address' })],
      secrets: [integrationSecret({ label: 'API token' })],
      says: 'Needs Mealie address and API token.',
      button: 'Set up',
    },
    {
      case: 'only the key missing',
      state: 'needs_setup' as const,
      fields: [integrationField({ label: 'Mealie address' })],
      secrets: [integrationSecret({ label: 'API token' })],
      says: 'Needs API token.',
      button: 'Set up',
    },
    {
      case: 'everything set',
      state: 'connected' as const,
      fields: [integrationField()],
      secrets: [integrationSecret({ isSet: true, source: 'typed' })],
      says: undefined,
      button: 'Edit',
    },
  ])('for $case', async ({ state, fields, secrets, says, button }) => {
    show({ state, fields, secrets });
    const row = within(await screen.findByRole('listitem', { name: 'Home Assistant' }));
    expect(await row.findByRole('button', { name: button })).toBeVisible();
    if (says) expect(row.getAllByText(says)).toHaveLength(1);
    else expect(row.queryByText(/^Needs /)).toBeNull();
    // No address row, no keys block and no box of names on the card.
    expect(row.queryByText('Keys')).toBeNull();
    expect(row.queryByRole('textbox')).toBeNull();
    expect(row.queryByText(/INTEGRATION_/)).toBeNull();
  });
});

describe('the sentence the module sends about what is not set yet', () => {
  it.each([
    { case: 'drawn as sent', hint: 'Asking is not set up. Pick who files asks.', shows: true },
    { case: 'left out when the server sends none', hint: undefined, shows: false },
  ])('is $case', async ({ hint, shows }) => {
    show({ state: 'connected', ...(hint !== undefined && { setupHint: hint }) });
    const row = within(await screen.findByRole('listitem', { name: 'Home Assistant' }));
    await row.findByRole('button', { name: 'Edit' });
    expect(row.queryAllByText('Asking is not set up. Pick who files asks.')).toHaveLength(
      shows ? 1 : 0,
    );
  });
});

describe('the one dialog', () => {
  it('draws every choice field with its own list, a None for an optional one, and a failed list on its own field', async () => {
    show({
      state: 'ready',
      fields: [
        integrationField({
          key: 'a',
          label: 'First pick',
          kind: 'choice',
          value: '',
          isRequired: false,
        }),
        integrationField({
          key: 'b',
          label: 'Second pick',
          kind: 'choice',
          value: 'b-2',
          valueName: 'Two of b',
          isRequired: false,
        }),
        integrationField({
          key: 'c',
          label: 'Third pick',
          kind: 'choice',
          value: '',
          isRequired: true,
        }),
      ],
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    for (const label of ['First pick', 'Second pick', 'Third pick']) {
      expect(await dialog.findByRole('combobox', { name: label })).toBeVisible();
    }
    expect(await dialog.findByRole('option', { name: 'One of a' })).toBeVisible();
    expect(dialog.getByRole('option', { name: 'One of c' })).toBeVisible();
    // An optional one can be put back to none; a required one cannot.
    expect(
      within(dialog.getByRole('combobox', { name: 'First pick' })).getByRole('option', {
        name: 'None',
      }),
    ).toBeVisible();
    expect(
      within(dialog.getByRole('combobox', { name: 'Third pick' })).queryByRole('option', {
        name: 'None',
      }),
    ).toBeNull();
    expect(dialog.getByRole('combobox', { name: 'Second pick' })).toHaveValue('b-2');
  });

  it('says on that field only that its list could not be had', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            state: 'ready',
            fields: [
              integrationField({ key: 'a', label: 'First pick', kind: 'choice', value: '' }),
              integrationField({ key: 'b', label: 'Second pick', kind: 'choice', value: '' }),
            ],
          }),
        ],
      }),
      'GET /integrations/{key}/fields/{field}/choices': ({ path }) =>
        path['field'] === 'a'
          ? refuse(502, 'The service did not answer.')
          : { choices: [integrationChoice({ value: 'b-1', label: 'Only b' })] },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(await dialog.findByText('First pick: The service did not answer.')).toBeVisible();
    expect(await dialog.findByRole('option', { name: 'Only b' })).toBeVisible();
    expect(dialog.queryByText(/Second pick:/)).toBeNull();
  });

  it('leaves a pick that the card owns out of the dialog, and a field a need points at', async () => {
    show({
      state: 'needs_choice',
      fields: [
        integrationField({ key: 'url', label: 'Address', value: 'https://a.test' }),
        integrationField({
          key: 'album',
          label: 'Album',
          kind: 'choice',
          value: 'a-1',
          valueName: 'Family',
        }),
        integrationField({ key: 'budget', label: 'Budget', kind: 'choice', value: '' }),
        integrationField({ key: 'other', label: 'Other pick', kind: 'choice', value: '' }),
      ],
      needs: { field: 'budget', message: 'Pick which budget to use.' },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(await dialog.findByRole('combobox', { name: 'Other pick' })).toBeVisible();
    expect(dialog.queryByRole('combobox', { name: 'Album' })).toBeNull();
    expect(dialog.queryByRole('combobox', { name: 'Budget' })).toBeNull();
  });

  it('keeps the link address behind a button until it differs from the address', async () => {
    show({
      state: 'ready',
      fields: [
        integrationField({ key: 'address', label: 'Address', value: 'https://a.test' }),
        integrationField({ key: 'publicUrl', label: 'Link address', value: '' }),
      ],
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(dialog.queryByRole('textbox', { name: /Link address/ })).toBeNull();
    await userEvent.click(dialog.getByRole('button', { name: 'Use a different link address' }));
    expect(await dialog.findByRole('textbox', { name: /Link address/ })).toBeVisible();
  });

  it('shows the link address when it differs', async () => {
    show({
      state: 'ready',
      fields: [
        integrationField({ key: 'address', label: 'Address', value: 'https://a.test' }),
        integrationField({ key: 'publicUrl', label: 'Link address', value: 'https://b.test' }),
      ],
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(await dialog.findByRole('textbox', { name: /Link address/ })).toHaveValue(
      'https://b.test',
    );
    expect(dialog.queryByRole('button', { name: 'Use a different link address' })).toBeNull();
  });

  it.each([
    {
      case: 'a key that can be typed, not set',
      secrets: [{}],
      env: false,
      off: false,
      input: true,
    },
    { case: 'a key the environment holds', secrets: [held], env: true, off: false, input: false },
    { case: 'no seal key on the server', secrets: [noSeal], env: false, off: true, input: false },
    {
      case: 'two keys and no seal key, said once',
      secrets: [noSeal, { name: 'OTHER', label: 'Other key', ...noSeal }],
      env: false,
      off: true,
      input: false,
    },
  ])(
    'for $case: no box of names, the lines only where true, an input only where typing works',
    async ({ secrets, env, off, input }) => {
      show({
        state: 'needs_setup',
        missingEnv: ['INTEGRATION_HOME_ASSISTANT_TOKEN'],
        canTypeSecrets: !off || env,
        secrets: secrets.map((each) => integrationSecret(each)),
      });
      await userEvent.click(await screen.findByRole('button', { name: 'Set up' }));
      const dialog = within(await screen.findByRole('dialog', { name: 'Set up Home Assistant' }));
      expect(screen.queryByText(/INTEGRATION_/)).toBeNull();
      expect(dialog.queryAllByText(new RegExp(ENV_LINE)).length > 0).toBe(env);
      expect(dialog.queryAllByText(OFF_LINE)).toHaveLength(off ? 1 : 0);
      expect(dialog.queryByLabelText(/API key/) !== null).toBe(input);
      // A key is never prefilled.
      if (input) expect(dialog.getByLabelText(/API key/)).toHaveValue('');
    },
  );

  it('saves the settings and the typed key in one write, and leaves the key nowhere', async () => {
    const writes: unknown[] = [];
    show(
      {
        state: 'needs_setup',
        fields: [integrationField({ value: '' })],
        secrets: [integrationSecret()],
      },
      writes,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Set up' }));
    const dialog = within(await screen.findByRole('dialog'));
    await userEvent.type(dialog.getByRole('textbox', { name: /Address/ }), 'https://ha.test');
    const key = dialog.getByLabelText(/API key/);
    expect(key).toHaveAttribute('type', 'password');
    await userEvent.type(key, TYPED);
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(writes).toEqual([['write', { url: 'https://ha.test' }, { API_KEY: TYPED }]]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(document.body.textContent).not.toContain(TYPED);
  });

  it('says the server sentence when the one write is refused, and nothing is half saved', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            state: 'needs_setup',
            fields: [integrationField({ value: '' })],
            secrets: [integrationSecret({ label: 'API key' })],
          }),
        ],
      }),
      'PUT /integrations/{key}': () => refuse(422, 'That key has a character it cannot have.'),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Set up' }));
    const dialog = within(await screen.findByRole('dialog'));
    await userEvent.type(dialog.getByRole('textbox', { name: /Address/ }), 'https://ha.test');
    await userEvent.type(dialog.getByLabelText(/API key/), TYPED);
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await dialog.findByText('That key has a character it cannot have.')).toBeVisible();
    expect(document.body.textContent).not.toContain(TYPED);
  });

  it('says before Save that a typed key must be typed again when the address changes', async () => {
    show({ secrets: [integrationSecret({ label: 'API key', isSet: true, source: 'typed' })] });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(dialog.queryByText(/The address changed/)).toBeNull();
    const address = dialog.getByRole('textbox', { name: /Address/ });
    await userEvent.clear(address);
    await userEvent.type(address, 'https://elsewhere.test');
    expect(
      await dialog.findByText('The address changed, so type the API key again.'),
    ).toBeVisible();
    await userEvent.type(dialog.getByLabelText(/API key/), TYPED);
    expect(dialog.queryByText(/The address changed/)).toBeNull();
  });

  it('asks before clearing a typed key, and clears it only on yes', async () => {
    const writes: unknown[] = [];
    show(
      { state: 'connected', secrets: [integrationSecret({ isSet: true, source: 'typed' })] },
      writes,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    await userEvent.click(dialog.getByRole('button', { name: 'Clear API key' }));
    const ask = within(await screen.findByRole('dialog', { name: 'Clear the API key?' }));
    await userEvent.click(ask.getByRole('button', { name: 'Keep it' }));
    expect(writes).toEqual([]);
    await userEvent.click(dialog.getByRole('button', { name: 'Clear API key' }));
    await userEvent.click(
      within(await screen.findByRole('dialog', { name: 'Clear the API key?' })).getByRole(
        'button',
        { name: 'Clear' },
      ),
    );
    await waitFor(() => {
      expect(writes).toEqual([['clear', 'API_KEY']]);
    });
  });

  it('says which keys an address change cleared', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            secrets: [integrationSecret({ label: 'API key', isSet: true, source: 'typed' })],
          }),
        ],
      }),
      'PUT /integrations/{key}': () => ({
        ...integration({ secrets: [integrationSecret({ label: 'API key' })] }),
        secretsCleared: ['API_KEY'],
      }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog'));
    const address = dialog.getByRole('textbox', { name: /Address/ });
    await userEvent.clear(address);
    await userEvent.type(address, 'https://elsewhere.test');
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Type the key again')).toBeVisible();
  });
});
