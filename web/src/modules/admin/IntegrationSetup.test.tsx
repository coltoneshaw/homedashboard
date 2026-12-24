import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  integration,
  integrationChoice,
  integrationField,
  integrationSecret,
  integrationTest,
  personList,
} from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

const TYPED = 'made-up-key-value';
const ENV_LINE = 'Set on the server.';
const OFF_LINE = 'Keys cannot be typed on this server yet.';
const noSeal = { canType: false, cannotTypeBecause: 'no_seal_key' as const };
const held = {
  isSet: true,
  source: 'environment' as const,
  canType: false,
  cannotTypeBecause: 'environment' as const,
};

// Every automatic check the screen ran after a save.
const tried: string[] = [];

function show(overrides: Parameters<typeof integration>[0], writes: unknown[] = []) {
  tried.length = 0;
  let kept = integration(overrides);
  stubApi({
    'GET /modules': () => ({ modules: [], widgets: [] }),
    'GET /people': () => personList(),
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
      return kept;
    },
    'POST /integrations/{key}/test': ({ path }) => {
      tried.push(path['key'] ?? '');
      return integrationTest();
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
      'GET /modules': () => ({ modules: [], widgets: [] }),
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
    // On its own field, not on the other.
    expect(await dialog.findByText('The service did not answer.')).toBeVisible();
    expect(await dialog.findByRole('option', { name: 'Only b' })).toBeVisible();
    expect(dialog.queryAllByText('The service did not answer.')).toHaveLength(1);
  });

  it('leaves a pick that the card owns out of the dialog, and a field a need points at', async () => {
    show({
      key: 'immich',
      name: 'Immich',
      state: 'needs_choice',
      fields: [
        integrationField({
          key: 'url',
          label: 'Address',
          value: 'https://a.test',
          isAddress: true,
        }),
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

  it('never hides a field named album on an integration that draws no album pick', async () => {
    show({
      state: 'connected',
      fields: [
        integrationField({
          key: 'url',
          label: 'Address',
          value: 'https://a.test',
          isAddress: true,
        }),
        integrationField({ key: 'album', label: 'Album name', value: 'Family' }),
      ],
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(await dialog.findByRole('textbox', { name: /Album name/ })).toHaveValue('Family');
  });

  it('keeps the link address behind a button until it differs from the address', async () => {
    show({
      state: 'ready',
      fields: [
        integrationField({
          key: 'address',
          label: 'Address',
          value: 'https://a.test',
          isAddress: true,
        }),
        integrationField({ key: 'publicUrl', label: 'Link address', value: '', isLink: true }),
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
        integrationField({
          key: 'address',
          label: 'Address',
          value: 'https://a.test',
          isAddress: true,
        }),
        integrationField({
          key: 'publicUrl',
          label: 'Link address',
          value: 'https://b.test',
          isLink: true,
        }),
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
      expect(dialog.queryByLabelText(/^(New )?API key/) !== null).toBe(input);
      // A key is never prefilled.
      if (input) expect(dialog.getByLabelText(/^(New )?API key/)).toHaveValue('');
    },
  );

  it('saves the settings and the typed key in one write, and leaves the key nowhere', async () => {
    const writes: unknown[] = [];
    const { client } = show(
      {
        state: 'needs_setup',
        fields: [integrationField({ value: '' })],
        secrets: [integrationSecret({ help: 'Find it under Profile.' })],
      },
      writes,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Set up' }));
    const dialog = within(await screen.findByRole('dialog'));
    await userEvent.type(dialog.getByRole('textbox', { name: /Address/ }), 'https://ha.test');
    expect(dialog.getByText('Find it under Profile.')).toBeVisible();
    const key = dialog.getByLabelText(/^(New )?API key/);
    expect(key).toHaveAttribute('type', 'password');
    expect(key).toHaveAttribute('autocomplete', 'off');
    expect(key).toHaveAttribute('maxlength', '4096');
    expect(key).toHaveAttribute('data-1p-ignore');
    expect(dialog.queryByRole('button', { name: /show|hide|visib/i })).toBeNull();
    await userEvent.type(key, TYPED);
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(writes).toEqual([['write', { url: 'https://ha.test' }, { API_KEY: TYPED }]]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(document.body.textContent).not.toContain(TYPED);
    // Nowhere in the page: no input holds it, and the finished write left the cache.
    const inputs = [...document.querySelectorAll('input')];
    expect(inputs.map((input) => input.value)).not.toContain(TYPED);
    expect(
      JSON.stringify(
        client
          .getMutationCache()
          .getAll()
          .map((m) => m.state.variables),
      ),
    ).not.toContain(TYPED);
  });

  it('says the server sentence when the one write is refused, and nothing is half saved', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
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
    await userEvent.type(dialog.getByLabelText(/^(New )?API key/), TYPED);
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
    await userEvent.type(dialog.getByLabelText(/^(New )?API key/), TYPED);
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
      'GET /modules': () => ({ modules: [], widgets: [] }),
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

describe('what the dialog keeps and sends', () => {
  it('sends every setting in one write, the hidden link address and a choice as they were', async () => {
    const writes: unknown[] = [];
    show(
      {
        state: 'connected',
        fields: [
          integrationField({
            key: 'address',
            label: 'Address',
            value: 'https://a.test',
            isAddress: true,
          }),
          integrationField({ key: 'publicUrl', label: 'Link address', value: '', isLink: true }),
          integrationField({
            key: 'pick',
            label: 'A pick',
            kind: 'choice',
            value: 'pick-2',
            valueName: 'Two of pick',
            isRequired: false,
          }),
        ],
        secrets: [],
      },
      writes,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog'));
    await dialog.findByRole('option', { name: 'One of pick' });
    const address = dialog.getByRole('textbox', { name: /Address/ });
    await userEvent.clear(address);
    await userEvent.type(address, 'https://b.test');
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(writes).toEqual([
        ['settings', { address: 'https://b.test', publicUrl: '', pick: 'pick-2' }],
      ]);
    });
  });

  it.each([
    {
      case: 'a typed key that no longer opens',
      secret: {
        source: 'typed' as const,
        isSet: true,
        failure: 'It can no longer be read. Type it again.',
      },
      says: 'API key: It can no longer be read. Type it again.',
    },
    {
      case: 'a key set by Alex on a day',
      secret: { source: 'typed' as const, isSet: true, setAt: '2026-12-23T16:05:00Z', setBy: 1 },
      says: 'API key: Set Dec 23 by Alex',
    },
    { case: 'a key the environment holds', secret: held, says: 'API key: Set on the server.' },
  ])('says where $case stands, on the card and in the dialog', async ({ secret, says }) => {
    show({ state: 'connected', secrets: [integrationSecret({ label: 'API key', ...secret })] });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(await dialog.findByText(new RegExp(says))).toBeVisible();
  });

  it('shows a key that no longer opens on the card too', async () => {
    show({
      state: 'needs_setup',
      secrets: [
        integrationSecret({
          label: 'API key',
          source: 'typed',
          failure: 'It can no longer be read. Type it again.',
        }),
      ],
    });
    const row = within(await screen.findByRole('listitem', { name: 'Home Assistant' }));
    expect(await row.findByText('API key: It can no longer be read. Type it again.')).toBeVisible();
  });

  it('asks for the PIN once and, when the pad is closed, leaves the dialog and the typed key where they are', async () => {
    const writes: unknown[] = [];
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            state: 'needs_setup',
            fields: [integrationField({ value: '' })],
            secrets: [integrationSecret({ label: 'API key' })],
          }),
        ],
      }),
      'PUT /integrations/{key}': ({ headers }) => {
        writes.push(headers.has('X-Parent-Pin') ? 'a pin' : 'no pin');
        return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Set up' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Set up Home Assistant' }));
    await userEvent.type(dialog.getByRole('textbox', { name: /Address/ }), 'https://ha.test');
    await userEvent.type(dialog.getByLabelText(/^(New )?API key/), TYPED);
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    const pad = await screen.findByRole('dialog', { name: "Parent's PIN" });
    const cross = pad.querySelector<HTMLButtonElement>('.mantine-Modal-close');
    expect(cross).not.toBeNull();
    if (cross) await userEvent.click(cross);
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).toBeNull();
    });
    // One write was tried, with no PIN; the dialog is still open with the key in its box.
    expect(writes).toEqual(['no pin']);
    expect(screen.getByRole('dialog', { name: 'Set up Home Assistant' })).toBeVisible();
    expect(screen.getByLabelText(/^(New )?API key/)).toHaveValue(TYPED);
  });
});

async function open() {
  await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
  return within(await screen.findByRole('dialog', { name: 'Edit Seerr' }));
}

describe('a pick the server wants saved alone', () => {
  const asks = [
    integrationField({
      key: 'address',
      label: 'Seerr address',
      value: 'https://a.test',
      isAddress: true,
    }),
    integrationField({
      key: 'request_user_id',
      isPickedAlone: true,
      label: 'Who files asks',
      kind: 'choice',
      value: '',
      isRequired: false,
    }),
  ];

  function seerr(
    state: 'connected' | 'needs_setup' | 'ready',
    refuseAt: 'none' | 'first' | 'second' = 'none',
  ) {
    const writes: { settings: Record<string, string>; secrets: unknown }[] = [];
    const pins: boolean[] = [];
    const choiceRequests: string[] = [];
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          integration({
            key: 'seerr',
            name: 'Seerr',
            state,
            fields: asks,
            secrets: [integrationSecret({ label: 'API key', isSet: true, source: 'typed' })],
          }),
        ],
      }),
      'GET /integrations/{key}/fields/{field}/choices': ({ path }) => {
        choiceRequests.push(path['field'] ?? '');
        return { choices: [integrationChoice({ value: 'u-2', label: 'Jo' })] };
      },
      'POST /integrations/{key}/test': () => integrationTest(),
      'PUT /integrations/{key}': ({ body, headers }) => {
        pins.push(headers.has('X-Parent-Pin'));
        writes.push({ settings: body.settings, secrets: body.secrets });
        if (refuseAt === 'first' && writes.length === 1) {
          return refuse(422, 'That key has a character it cannot have.');
        }
        if (refuseAt === 'second' && writes.length === 2) {
          return refuse(422, 'That user cannot file asks.');
        }
        return integration({ key: 'seerr', name: 'Seerr', state: 'connected', fields: asks });
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    return { writes, choiceRequests, pins };
  }

  it('is drawn but off until the connection is made, and asks for no list yet', async () => {
    const { choiceRequests } = seerr('needs_setup');
    await userEvent.click(await screen.findByRole('button', { name: 'Set up' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Set up Seerr' }));
    expect(dialog.getByRole('combobox', { name: 'Who files asks' })).toBeDisabled();
    expect(dialog.getByText('Save the address and key first.')).toBeVisible();
    expect(choiceRequests).toEqual([]);
  });

  it('is on while the card is ready or failing, not only connected', async () => {
    seerr('ready');
    const dialog = await open();
    expect(await dialog.findByRole('option', { name: 'Jo' })).toBeVisible();
    expect(dialog.getByRole('combobox', { name: 'Who files asks' })).toBeEnabled();
    expect(dialog.queryByText('Save the address and key first.')).toBeNull();
  });

  it('is one write when only the pick changed', async () => {
    const { writes } = seerr('connected');
    const dialog = await open();
    await dialog.findByRole('option', { name: 'Jo' });
    await userEvent.selectOptions(dialog.getByRole('combobox', { name: 'Who files asks' }), 'Jo');
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(writes).toEqual([
        { settings: { address: 'https://a.test', request_user_id: 'u-2' }, secrets: undefined },
      ]);
    });
  });

  it('is two writes, in order, when a key is typed beside the pick: the second has no keys', async () => {
    const { writes, pins } = seerr('connected');
    const dialog = await open();
    await dialog.findByRole('option', { name: 'Jo' });
    await userEvent.selectOptions(dialog.getByRole('combobox', { name: 'Who files asks' }), 'Jo');
    await userEvent.click(dialog.getByRole('button', { name: 'Replace API key' }));
    await userEvent.type(dialog.getByLabelText(/^(New )?API key/), TYPED);
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(writes).toHaveLength(2);
    });
    // No PIN rides on the second write.
    expect(pins[1]).toBe(false);
    // The keys go first, with the pick as it was; the pick alone goes second.
    expect(writes[0]).toEqual({
      settings: { address: 'https://a.test', request_user_id: '' },
      secrets: { API_KEY: TYPED },
    });
    expect(writes[1]).toEqual({
      settings: { address: 'https://a.test', request_user_id: 'u-2' },
      secrets: undefined,
    });
  });

  it('is two writes when the address changes beside the pick', async () => {
    const { writes } = seerr('connected');
    const dialog = await open();
    await dialog.findByRole('option', { name: 'Jo' });
    await userEvent.selectOptions(dialog.getByRole('combobox', { name: 'Who files asks' }), 'Jo');
    const address = dialog.getByRole('textbox', { name: /Seerr address/ });
    await userEvent.clear(address);
    await userEvent.type(address, 'https://b.test');
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(writes).toHaveLength(2);
    });
    expect(writes[0]?.settings).toEqual({ address: 'https://b.test', request_user_id: '' });
    expect(writes[1]?.settings).toEqual({ address: 'https://b.test', request_user_id: 'u-2' });
  });

  it('tries no second write when the first is refused', async () => {
    const { writes } = seerr('connected', 'first');
    const dialog = await open();
    await dialog.findByRole('option', { name: 'Jo' });
    await userEvent.selectOptions(dialog.getByRole('combobox', { name: 'Who files asks' }), 'Jo');
    await userEvent.click(dialog.getByRole('button', { name: 'Replace API key' }));
    await userEvent.type(dialog.getByLabelText(/^(New )?API key/), TYPED);
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await dialog.findByText('That key has a character it cannot have.')).toBeVisible();
    expect(writes).toHaveLength(1);
  });

  it('keeps the first save and says the pick was not saved when the second is refused', async () => {
    const { writes } = seerr('connected', 'second');
    const dialog = await open();
    await dialog.findByRole('option', { name: 'Jo' });
    await userEvent.selectOptions(dialog.getByRole('combobox', { name: 'Who files asks' }), 'Jo');
    await userEvent.click(dialog.getByRole('button', { name: 'Replace API key' }));
    await userEvent.type(dialog.getByLabelText(/^(New )?API key/), TYPED);
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await dialog.findByText('Saved. The pick was not.')).toBeVisible();
    // The server's sentence sits on the pick's own field, and the dialog stays open.
    expect(dialog.getByText('That user cannot file asks.')).toBeVisible();
    expect(writes).toHaveLength(2);
    // The key was saved: its box does not still hold it.
    expect(dialog.getByLabelText(/^(New )?API key/)).toHaveValue('');
  });
});

describe('Test', () => {
  it('draws the server sentence when a test is refused for coming too soon', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [integration()] }),
      'POST /integrations/{key}/test': () => refuse(429, 'Tested a moment ago. Try again soon.'),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Test' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Tested a moment ago. Try again soon.',
    );
  });
});

describe('a key that is set', () => {
  const keptKey = integrationSecret({
    label: 'API key',
    isSet: true,
    source: 'typed',
    setAt: '2026-12-23T16:05:00Z',
    setBy: 1,
  });

  it('has its line and Replace, no empty box and no star', async () => {
    show({ state: 'connected', secrets: [keptKey] });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    expect(await dialog.findByText('API key: Set Dec 23 by Alex')).toBeVisible();
    expect(dialog.queryByLabelText(/^(New )?API key/)).toBeNull();
    expect(dialog.getByRole('button', { name: 'Clear API key' })).toBeVisible();
    await userEvent.click(dialog.getByRole('button', { name: 'Replace API key' }));
    const box = dialog.getByLabelText(/New API key/);
    expect(box).toHaveValue('');
    expect(box).not.toBeRequired();
    expect(dialog.queryByRole('button', { name: 'Replace API key' })).toBeNull();
  });

  it('shows the box for a key that is not set', async () => {
    show({ state: 'needs_setup', secrets: [integrationSecret({ label: 'API key' })] });
    await userEvent.click(await screen.findByRole('button', { name: 'Set up' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Set up Home Assistant' }));
    expect(dialog.getByLabelText(/^(New )?API key/)).toHaveValue('');
    expect(dialog.queryByRole('button', { name: 'Replace API key' })).toBeNull();
  });

  it('shows the box at once when the address changes', async () => {
    show({
      state: 'connected',
      fields: [
        integrationField({
          key: 'url',
          label: 'Address',
          value: 'https://a.test',
          isAddress: true,
        }),
      ],
      secrets: [keptKey],
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    await userEvent.type(dialog.getByRole('textbox', { name: /Address/ }), 'x');
    expect(await dialog.findByLabelText(/New API key/)).toBeVisible();
  });
});

function twoKeys(at: 'ready' | 'failing') {
  return {
    ...failedOr(at),
    secrets: [
      integrationSecret({ label: 'API key', isSet: true, source: 'typed' }),
      integrationSecret({ name: 'OTHER', label: 'Other key', isSet: true, source: 'typed' }),
    ],
  };
}

function failedOr(state: 'ready' | 'failing') {
  return state === 'failing'
    ? {
        state,
        failures: 1,
        failure: 'The service said no.',
        failureKind: 'wrong_key' as const,
        secrets: [integrationSecret({ label: 'API key', isSet: true, source: 'typed' as const })],
      }
    : { state, secrets: [integrationSecret({ label: 'API key' })] };
}

/**
A save the test holds open: the stub answers only when `release` is called, so
nothing depends on how long anything takes.
*/
const noop = () => undefined;

function deferred() {
  let release: () => void = noop;
  // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here has no withResolvers
  const held = new Promise<void>((resolve) => {
    release = resolve;
  });
  return { held, release };
}

describe('after a save', () => {
  const keptKey = integrationSecret({ label: 'API key', isSet: true, source: 'typed' });

  it.each([
    { case: 'a new key', change: 'key' },
    { case: 'a new address', change: 'address' },
    { case: 'a setting that is neither', change: 'choice' },
  ])('asks for no test of its own after $case: the server checks', async ({ change }) => {
    show({
      state: 'ready',
      fields: [
        integrationField({
          key: 'url',
          label: 'Address',
          value: 'https://a.test',
          isAddress: true,
        }),
        integrationField({ key: 'note', label: 'Note', value: 'a' }),
      ],
      secrets: [keptKey],
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    if (change === 'key') {
      await userEvent.click(dialog.getByRole('button', { name: 'Replace API key' }));
      await userEvent.type(dialog.getByLabelText(/New API key/), TYPED);
    } else if (change === 'address') {
      await userEvent.type(dialog.getByRole('textbox', { name: /Address/ }), 'x');
      await userEvent.type(dialog.getByLabelText(/New API key/), TYPED);
    } else {
      await userEvent.type(dialog.getByRole('textbox', { name: /Note/ }), 'b');
    }
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(tried).toEqual([]);
  });

  it('says Checking... while the save runs, takes one press, then draws the answer it sends', async () => {
    const save = deferred();
    let state: 'ready' | 'failing' = 'ready';
    const sent: string[] = [];
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [integration(failedOr(state))],
      }),
      'PUT /integrations/{key}': async () => {
        sent.push('put');
        // The server checks before it answers: the save stays open until the test lets it land.
        await save.held;
        state = 'failing';
        return integration(failedOr(state));
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    await userEvent.type(dialog.getByLabelText(/^(New )?API key/), TYPED);
    const saveButton = dialog.getByRole('button', { name: 'Save' });
    await userEvent.click(saveButton);
    await userEvent.click(saveButton);
    expect(await dialog.findByText('Checking...')).toBeVisible();
    save.release();
    const card = within(await screen.findByRole('listitem', { name: 'Home Assistant' }));
    expect(await card.findByText('Not answering')).toBeVisible();
    expect(card.queryByText('Not tried yet')).toBeNull();
    expect(
      await card.findByText('The key was refused. Type it again in Edit, or connect again.'),
    ).toBeVisible();
    expect(sent).toEqual(['put']);
    expect(tried).toEqual([]);
  });

  it.each([
    { press: 'Cancel' },
    { press: 'the cross' },
    { press: 'Escape' },
    { press: 'Clear' },
    { press: 'Replace' },
  ])('does nothing when $press is pressed while the save runs', async ({ press }) => {
    const save = deferred();
    let state: 'ready' | 'failing' = 'ready';
    const sent: string[] = [];
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [integration(twoKeys(state))] }),
      'PUT /integrations/{key}': async () => {
        sent.push('put');
        await save.held;
        state = 'failing';
        return integration(twoKeys(state));
      },
      'DELETE /integrations/{key}/secrets/{name}': () => {
        sent.push('delete');
        return integration(twoKeys(state));
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const open = await screen.findByRole('dialog', { name: 'Edit Home Assistant' });
    const dialog = within(open);
    await userEvent.click(dialog.getByRole('button', { name: 'Replace API key' }));
    await userEvent.type(dialog.getByLabelText(/New API key/), TYPED);
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await dialog.findByText('Checking...')).toBeVisible();
    // Everything beside Save waits for the save.
    expect(dialog.getByRole('button', { name: 'Cancel' })).toBeDisabled();
    expect(dialog.getByRole('button', { name: 'Clear Other key' })).toBeDisabled();
    expect(dialog.getByRole('button', { name: 'Replace Other key' })).toBeDisabled();
    switch (press) {
      case 'Cancel': {
        await userEvent.click(dialog.getByRole('button', { name: 'Cancel' }));
        break;
      }
      case 'the cross': {
        const cross = open.querySelector<HTMLButtonElement>('.mantine-Modal-close');
        expect(cross).not.toBeNull();
        if (cross) await userEvent.click(cross);
        break;
      }
      case 'Escape': {
        await userEvent.keyboard('{Escape}');
        break;
      }
      case 'Clear': {
        await userEvent.click(dialog.getByRole('button', { name: 'Clear Other key' }));
        break;
      }
      case 'Replace': {
        await userEvent.click(dialog.getByRole('button', { name: 'Replace Other key' }));

        break;
      }
      // No default
    }
    // Still the one dialog, still saving (the save is held open), and no other write went out.
    expect(screen.getByRole('dialog', { name: 'Edit Home Assistant' })).toBeVisible();
    expect(dialog.getByText('Checking...')).toBeVisible();
    expect(screen.queryByRole('dialog', { name: 'Clear the Other key?' })).toBeNull();
    expect(dialog.queryByLabelText(/New Other key/)).toBeNull();
    save.release();
    const card = within(await screen.findByRole('listitem', { name: 'Home Assistant' }));
    expect(await card.findByText('Not answering')).toBeVisible();
    expect(sent).toEqual(['put']);
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Edit Home Assistant' })).toBeNull();
    });
  });

  it('says Saved. once when the state did not change, and not before a save', async () => {
    show({
      state: 'connected',
      fields: [integrationField({ key: 'note', value: 'a' })],
      secrets: [],
    });
    const card = within(await screen.findByRole('listitem', { name: 'Home Assistant' }));
    expect(card.queryByText('Saved.')).toBeNull();
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    await userEvent.type(dialog.getByRole('textbox'), 'b');
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await card.findByText('Saved.')).toBeVisible();
    expect(card.getAllByText('Saved.')).toHaveLength(1);
    // It goes when the dialog is opened again.
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    await waitFor(() => {
      expect(card.queryByText('Saved.')).toBeNull();
    });
  });

  it('draws the setup hint on a connected card', async () => {
    show({ state: 'connected', setupHint: 'Nothing to read yet. Add a recipe.' });
    expect(await screen.findByText('Nothing to read yet. Add a recipe.')).toBeVisible();
  });
});

describe('a key box that goes away', () => {
  const kept = integrationSecret({ label: 'API key', isSet: true, source: 'typed' });

  it('sends no key that was typed in a box the address change brought and then took away', async () => {
    const writes: unknown[] = [];
    show(
      {
        state: 'connected',
        fields: [integrationField({ key: 'url', label: 'Address', value: 'https://a.test' })],
        secrets: [kept],
      },
      writes,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    const address = dialog.getByRole('textbox', { name: /Address/ });
    await userEvent.type(address, 'x');
    await userEvent.type(await dialog.findByLabelText(/New API key/), TYPED);
    await userEvent.clear(address);
    await userEvent.type(address, 'https://a.test');
    expect(dialog.queryByLabelText(/New API key/)).toBeNull();
    expect(dialog.queryByText('Checking...')).toBeNull();
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(writes).toEqual([['settings', { url: 'https://a.test' }]]);
    });
    expect(tried).toEqual([]);
  });

  it('leaves nothing behind when Replace is pressed and the dialog is cancelled', async () => {
    const writes: unknown[] = [];
    show({ state: 'connected', secrets: [kept] }, writes);
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    let dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    await userEvent.click(dialog.getByRole('button', { name: 'Replace API key' }));
    await userEvent.type(dialog.getByLabelText(/New API key/), TYPED);
    await userEvent.click(dialog.getByRole('button', { name: 'Cancel' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(writes).toEqual([]);
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    expect(dialog.getByRole('button', { name: 'Replace API key' })).toBeVisible();
    expect(dialog.queryByLabelText(/^(New )?API key/)).toBeNull();
  });

  it('names Replace and Clear by their key when there are two', async () => {
    show({
      state: 'connected',
      secrets: [
        kept,
        integrationSecret({ name: 'OTHER', label: 'Other key', isSet: true, source: 'typed' }),
      ],
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
    for (const label of ['API key', 'Other key']) {
      expect(dialog.getByRole('button', { name: `Replace ${label}` })).toBeVisible();
      expect(dialog.getByRole('button', { name: `Clear ${label}` })).toBeVisible();
    }
  });
});
