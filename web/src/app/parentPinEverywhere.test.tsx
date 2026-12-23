import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { isLockAskHeld } from '@/lib/lock';
import { isParentAskHeld } from '@/lib/parentPin';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  idlePhotos,
  integration,
  integrationSecret,
  personList,
  session,
} from '@/test/wireFixtures';
import { App } from './App';

const PIN = '1234';
const KEY = 'typed-key';

const parent = () =>
  session({ kind: 'pin', deviceKind: 'wall', canAdmin: true, personId: 1, role: 'parent' });

const ready = () => integration({ state: 'ready', secrets: [integrationSecret()] });

const needed = () => refuse(403, 'This needs a parent.', { type: 'parent_needed' });

/**
A wall with a parent signed in by PIN, in Admin, whose server takes a key
only with a parent's PIN on that write (`kit.NeedsPIN`), as the real one
does. `refusal` is how it says no to a write with no PIN.
*/
function serve(refusal: () => Response = needed, route = '/admin/integrations') {
  const sent: { pin: string | null; name: string }[] = [];
  const settings: (string | null)[] = [];
  stubApi({
    'GET /session': () => parent(),
    'GET /modules': () => ({ modules: [] }),
    'GET /people': () => personList(),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /idle/photos': () => idlePhotos({ state: 'notFound', photos: [] }),
    'GET /integrations': () => ({ integrations: [ready()] }),
    'POST /session/pin': () => parent(),
    'DELETE /session/pin': () => new Response(null, { status: 204 }),
    'PUT /integrations/{key}/secrets/{name}': ({ path, headers }) => {
      const pin = headers.get('X-Parent-Pin');
      sent.push({ pin, name: path['name'] ?? '' });
      if (pin === null) return refusal();
      if (pin !== PIN) return refuse(403, 'That PIN is not right.');
      return new Response(null, { status: 204 });
    },
    'PUT /integrations/{key}': ({ headers }) => {
      const pin = headers.get('X-Parent-Pin');
      settings.push(pin);
      return pin === PIN ? ready() : needed();
    },
  });
  renderUi(<App />, { route });
  return { sent, settings };
}

async function saveKey() {
  const row = within(await screen.findByRole('group', { name: 'API key' }));
  await userEvent.type(row.getByLabelText(/API key/), KEY);
  await userEvent.click(row.getByRole('button', { name: 'Save' }));
}

async function tap(pin: string) {
  const pad = within(await screen.findByRole('dialog', { name: "Parent's PIN" }));
  for (const digit of pin) await userEvent.click(pad.getByRole('button', { name: digit }));
}

describe("a parent in Admin saves what needs a parent's PIN", () => {
  it('asks for the PIN, sends it with the write again, and the save goes through', async () => {
    const { sent } = serve();
    await saveKey();
    await tap(PIN);
    await waitFor(() => {
      expect(sent).toEqual([
        { pin: null, name: 'API_KEY' },
        { pin: PIN, name: 'API_KEY' },
      ]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).not.toBeInTheDocument();
    });
    expect(screen.queryByText('This needs a parent.')).not.toBeInTheDocument();
  });

  it("shows the server's sentence for a wrong PIN, and takes another", async () => {
    const { sent } = serve();
    await saveKey();
    await tap('9999');
    const pad = within(await screen.findByRole('dialog', { name: "Parent's PIN" }));
    expect(await pad.findByText('That PIN is not right.')).toBeVisible();
    await tap(PIN);
    await waitFor(() => {
      expect(sent.map((each) => each.pin)).toEqual([null, '9999', PIN]);
    });
  });

  it('opens the pad above a dialog, and Escape closes only the pad', async () => {
    const { settings } = serve();
    await userEvent.click(await screen.findByRole('button', { name: 'Settings' }));
    const dialog = await screen.findByRole('dialog', { name: 'Home Assistant settings' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await screen.findByRole('dialog', { name: "Parent's PIN" })).toBeVisible();
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).not.toBeInTheDocument();
    });
    expect(screen.getByRole('dialog', { name: 'Home Assistant settings' })).toBeVisible();
    expect(settings).toEqual([null]);
  });

  it('asks the same way when a locked screen refuses the write', async () => {
    const { sent } = serve(() => refuse(423, "This screen is locked. It needs a parent's PIN."));
    await saveKey();
    // The kid lock's pad: the change is made with a parent signed in for it.
    const gate = within(await screen.findByRole('dialog'));
    for (const digit of PIN)
      await userEvent.click(await gate.findByRole('button', { name: digit }));
    await waitFor(() => {
      expect(sent.length).toBeGreaterThan(1);
    });
  });
});

describe('every shell holds the PIN pad, so a write always has someone to ask', () => {
  it.each([
    {
      shell: "the wall's own screen",
      route: '/today',
      shows: { role: 'navigation', name: 'Screens' },
    },
    { shell: 'Admin', route: '/admin', shows: { role: 'heading', name: 'Home dashboard admin' } },
    {
      shell: 'the plain shell: status',
      route: '/status',
      shows: { role: 'heading', name: 'Home dashboard' },
    },
    {
      shell: 'the plain shell: Page not found',
      route: '/nowhere',
      shows: { role: 'heading', name: 'Page not found' },
    },
  ] as const)('$shell', async ({ route, shows }) => {
    serve(needed, route);
    const shown = await screen.findAllByRole(shows.role, { name: shows.name });
    expect(shown[0]).toBeVisible();
    expect(isParentAskHeld()).toBe(true);
    expect(isLockAskHeld()).toBe(true);
  });
});
