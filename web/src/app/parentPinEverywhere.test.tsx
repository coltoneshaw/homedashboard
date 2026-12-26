import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { lockAskHolders } from '@/lib/lock';
import { parentAskHolders } from '@/lib/parentPin';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  idlePhotos,
  integration,
  integrationSecret,
  moduleList,
  personList,
  session,
} from '@/test/wireFixtures';
import { App } from './App';
import { modules } from './modules';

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
  // What the server did, in order.
  const log: string[] = [];
  const server = { isSignedIn: false };
  stubApi({
    'GET /session': () => parent(),
    // Every page of every module, so each route draws its own shell.
    'GET /modules': () =>
      moduleList({
        modules: modules.map((module) => ({
          id: module.id,
          name: module.name,
          about: '',
          isEnabled: true,
          isCore: true,
          pages: (module.routes ?? []).map((each) => each.path),
        })),
      }),
    'GET /people': () => personList(),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /idle/photos': () => idlePhotos({ state: 'notFound', photos: [] }),
    'GET /integrations': () => ({ integrations: [ready()] }),
    'POST /session/pin': () => {
      server.isSignedIn = true;
      log.push('pin');
      return parent();
    },
    'DELETE /session/pin': () => {
      server.isSignedIn = false;
      log.push('left');
      return new Response(null, { status: 204 });
    },
    // One write carries the settings and the key, and it is the one that
    // asks for the PIN.
    'PUT /integrations/{key}': ({ headers }) => {
      const pin = headers.get('X-Parent-Pin');
      sent.push({ pin, name: 'API_KEY' });
      if (pin === null && !server.isSignedIn) {
        log.push('refused');
        return refusal();
      }
      if (pin !== null && pin !== PIN) return refuse(403, 'That PIN is not right.');
      log.push('saved');
      return { ...ready(), secretsCleared: [] };
    },
  });
  renderUi(<App />, { route });
  return { sent, log };
}

async function openDialog() {
  await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
  return within(await screen.findByRole('dialog', { name: 'Edit Home Assistant' }));
}

async function saveKey() {
  const dialog = await openDialog();
  await userEvent.type(dialog.getByLabelText(/API key/), KEY);
  await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
  return dialog;
}

async function tap(pin: string) {
  const pad = within(await screen.findByRole('dialog', { name: "Parent's PIN" }));
  for (const digit of pin) await userEvent.click(pad.getByRole('button', { name: digit }));
  await userEvent.click(pad.getByRole('button', { name: 'OK' }));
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

  it('opens the pad above the dialog, and Escape closes only the pad', async () => {
    const { sent } = serve();
    await saveKey();
    expect(await screen.findByRole('dialog', { name: "Parent's PIN" })).toBeVisible();
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).not.toBeInTheDocument();
    });
    // The dialog stays, the key is still in its box, and the write was sent once.
    const dialog = within(screen.getByRole('dialog', { name: 'Edit Home Assistant' }));
    // A closed pad is a choice: no sentence, and the key is still in its box.
    expect(dialog.queryByText('This needs a parent.')).toBeNull();
    expect(dialog.getByLabelText(/API key/)).toHaveValue(KEY);
    expect(sent).toEqual([{ pin: null, name: 'API_KEY' }]);
  });

  it('asks the same way when a locked screen refuses the write', async () => {
    const { log } = serve(() => refuse(423, "This screen is locked. It needs a parent's PIN."));
    await saveKey();
    // The kid lock's pad: a parent is signed in for the change, then out again.
    const gate = within(
      await screen.findByRole('dialog', {
        name: "Parent's PIN",
      }),
    );
    for (const digit of PIN)
      await userEvent.click(await gate.findByRole('button', { name: digit }));
    await userEvent.click(await gate.findByRole('button', { name: 'OK' }));
    await waitFor(() => {
      expect(log).toEqual(['refused', 'pin', 'saved', 'left']);
    });
    expect(screen.queryByText(/This screen is locked/)).not.toBeInTheDocument();
  });
});

/**
An address for a route: a part like `:id` or `:id?` filled in, a trailing
`/*` dropped.
*/
const addressOf = (path: string) => path.replaceAll(/:[a-zA-Z]+\??/g, '1').replace(/\/\*$/, '');

/**
Every page a reader can open, by the shell that draws it. The design pages
are left out by name: a gallery with its own Mantine that makes no writes.
*/
const shells = [
  ...modules
    .filter((module) => module.id !== 'design')
    .flatMap((module) => (module.routes ?? []).map((each) => addressOf(each.path))),
  '/status',
  '/enroll',
  '/nowhere',
];

describe('every shell holds the PIN pad once, so a write always has someone to ask', () => {
  it.each(shells)('%s', async (address) => {
    serve(needed, address);
    await waitFor(() => {
      expect([parentAskHolders(), lockAskHolders()]).toEqual([1, 1]);
    });
    // Still one each once the page has settled.
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 50));
    });
    expect([parentAskHolders(), lockAskHolders()]).toEqual([1, 1]);
  });
});
