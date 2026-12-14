import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Session } from '@/lib/wire';
import { json, renderUi, stubApi } from '@/test/renderUi';
import {
  apiTokenCreated,
  apiTokenList,
  deviceCreated,
  deviceList,
  settings,
} from '@/test/wireFixtures';
import { DevicesAdminPage } from './DevicesAdminPage';

/**
Colton, signed in with his PIN on the living room wall (device 1).
*/
const AS_COLTON: Partial<Session> = { kind: 'pin', personId: 1, role: 'parent', canAdmin: true };

type Stubs = Parameters<typeof stubApi>[0];

/**
The page with all three of its lists answered, and whatever else a test adds
or replaces.
*/
function renderPage(stubs: Stubs = {}) {
  stubApi({
    'GET /api/v1/devices': () => json(deviceList()),
    'GET /api/v1/tokens': () => json(apiTokenList()),
    'GET /api/v1/settings': () => json(settings()),
    ...stubs,
  });
  return renderUi(<DevicesAdminPage />, { theme: 'admin', session: AS_COLTON });
}

function refusal(status: number, title: string, detail: string) {
  return json({ title, status, detail }, status);
}

function noContent() {
  return new Response(null, { status: 204 });
}

describe('DevicesAdminPage: screens', () => {
  it('lists the screens, marks this one, and says which have never been opened', async () => {
    renderPage();
    const wall = await screen.findByRole('row', { name: /Living room wall/ });
    expect(wall).toHaveTextContent('This screen');
    expect(wall).toHaveTextContent('Wall');
    expect(wall).toHaveTextContent('Household (90 s)');
    expect(wall).toHaveTextContent('Dec 14, 10:05 am');

    const phone = screen.getByRole('row', { name: /Haley's phone/ });
    expect(phone).not.toHaveTextContent('This screen');
    expect(phone).toHaveTextContent('Phone or laptop');
    expect(phone).toHaveTextContent('Stacked');
    expect(phone).toHaveTextContent('Dark');
    expect(phone).toHaveTextContent('600 s');
    expect(phone).toHaveTextContent('Not enrolled yet');
  });

  it('says so when there are no screens', async () => {
    renderPage({ 'GET /api/v1/devices': () => json({ devices: [] }) });
    expect(await screen.findByText('No screens yet. Add the first one.')).toBeInTheDocument();
  });

  it('shows the error when the screens cannot be loaded, and still shows the rest', async () => {
    renderPage({
      'GET /api/v1/devices': () => refusal(500, 'Internal Server Error', 'internal error'),
    });
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Could not load the screens');
    expect(await screen.findByRole('row', { name: /Home Assistant/ })).toBeInTheDocument();
  });

  it("shows the server's sentence when the PIN session has ended (403)", async () => {
    renderPage({
      'GET /api/v1/devices': () => refusal(403, 'Forbidden', 'This needs a parent.'),
      'GET /api/v1/tokens': () => refusal(403, 'Forbidden', 'This needs a parent.'),
    });
    const screens = await screen.findByRole('region', { name: 'Screens' });
    expect(await within(screens).findByRole('alert')).toHaveTextContent('This needs a parent.');
    const tokens = screen.getByRole('region', { name: 'Service tokens' });
    expect(await within(tokens).findByRole('alert')).toHaveTextContent('This needs a parent.');
  });

  it('adds a screen and shows its enrol link once, as a code and as text', async () => {
    const sent: unknown[] = [];
    renderPage({
      'POST /api/v1/devices': ({ body }) => {
        sent.push(body);
        return json(deviceCreated(), 201);
      },
    });
    await screen.findByRole('row', { name: /Living room wall/ });
    await userEvent.click(screen.getByRole('button', { name: 'Add a screen' }));
    const form = await screen.findByRole('dialog', { name: 'Add a screen' });
    await userEvent.type(within(form).getByRole('textbox', { name: /^Name/ }), 'Kitchen tablet');
    await userEvent.click(within(form).getByRole('button', { name: 'Add screen' }));

    const link = await screen.findByRole('dialog', { name: 'Enrol Kitchen tablet' });
    expect(
      within(link).getByRole('img', { name: 'Enrol link for Kitchen tablet' }),
    ).toBeInTheDocument();
    expect(link).toHaveTextContent(deviceCreated().enrollUrl);
    expect(link).toHaveTextContent('This link is shown once.');
    // The household's idle time is used, so none is sent.
    expect(sent).toEqual([
      { name: 'Kitchen tablet', kind: 'browser', layoutMode: 'auto', colorScheme: 'auto' },
    ]);

    await userEvent.click(within(link).getByRole('button', { name: 'Done' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it("refuses a name that is taken with the server's sentence", async () => {
    renderPage({
      'POST /api/v1/devices': () => refusal(409, 'Conflict', 'That name is already taken'),
    });
    await screen.findByRole('row', { name: /Living room wall/ });
    await userEvent.click(screen.getByRole('button', { name: 'Add a screen' }));
    const form = await screen.findByRole('dialog', { name: 'Add a screen' });
    await userEvent.type(within(form).getByRole('textbox', { name: /^Name/ }), 'Living room wall');
    await userEvent.click(within(form).getByRole('button', { name: 'Add screen' }));
    expect(await within(form).findByRole('alert')).toHaveTextContent('That name is already taken');
  });

  it('changes a screen, sending an idle time of its own when the household one is switched off', async () => {
    const sent: unknown[] = [];
    renderPage({
      'PUT /api/v1/devices/1': ({ body }) => {
        sent.push(body);
        return json(deviceList().devices[0]);
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Change Living room wall' }));
    const form = await screen.findByRole('dialog', { name: 'Change Living room wall' });
    await userEvent.selectOptions(within(form).getByRole('combobox', { name: /^Colours/ }), 'dark');
    await userEvent.click(within(form).getByRole('switch', { name: /household idle time/ }));
    const idle = within(form).getByRole('textbox', { name: /^Idle time/ });
    await userEvent.clear(idle);
    await userEvent.type(idle, '120');
    await userEvent.click(within(form).getByRole('button', { name: 'Save' }));

    await screen.findByRole('row', { name: /Living room wall/ });
    expect(sent).toEqual([
      {
        name: 'Living room wall',
        kind: 'wall',
        layoutMode: 'auto',
        colorScheme: 'dark',
        idleSeconds: 120,
      },
    ]);
  });

  it('makes a new link for this screen and enrols the browser again with it', async () => {
    const calls: unknown[] = [];
    const rotated = deviceCreated({ device: deviceList().devices[0] ?? deviceCreated().device });
    renderPage({
      'POST /api/v1/devices/1/rotate': () => {
        calls.push('rotate');
        return json(rotated);
      },
      'POST /api/v1/session/device': ({ body }) => {
        calls.push(body);
        return noContent();
      },
    });
    const wall = await screen.findByRole('row', { name: /Living room wall/ });
    await userEvent.click(within(wall).getByRole('button', { name: 'New link' }));
    const confirm = await screen.findByRole('dialog', {
      name: 'Make a new link for Living room wall?',
    });
    expect(confirm).toHaveTextContent('it stays signed in');
    await userEvent.click(within(confirm).getByRole('button', { name: 'New link' }));

    expect(
      await screen.findByRole('img', { name: 'Enrol link for Living room wall' }),
    ).toBeInTheDocument();
    expect(calls).toEqual(['rotate', { token: rotated.token }]);
  });

  it('makes a new link for another screen without touching this one', async () => {
    const calls: string[] = [];
    renderPage({
      'POST /api/v1/devices/2/rotate': () => {
        calls.push('rotate');
        return json(deviceCreated());
      },
    });
    const phone = await screen.findByRole('row', { name: /Haley's phone/ });
    await userEvent.click(within(phone).getByRole('button', { name: 'New link' }));
    const confirm = await screen.findByRole('dialog');
    expect(confirm).toHaveTextContent('signed out until the new link is opened on it');
    await userEvent.click(within(confirm).getByRole('button', { name: 'New link' }));
    expect(await screen.findByRole('img', { name: /Enrol link for/ })).toBeInTheDocument();
    // Nothing is stubbed for POST /session/device: enrolling again would fail by name.
    expect(calls).toEqual(['rotate']);
  });

  it('removes a screen after asking', async () => {
    const devices = deviceList().devices;
    renderPage({
      'GET /api/v1/devices': () => json({ devices }),
      'DELETE /api/v1/devices/2': () => {
        devices.pop();
        return noContent();
      },
    });
    const phone = await screen.findByRole('row', { name: /Haley's phone/ });
    await userEvent.click(within(phone).getByRole('button', { name: 'Remove' }));
    const confirm = await screen.findByRole('dialog', { name: "Remove Haley's phone?" });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Remove' }));
    await screen.findByRole('row', { name: /Living room wall/ });
    expect(screen.queryByRole('row', { name: /Haley's phone/ })).not.toBeInTheDocument();
  });
});

describe('DevicesAdminPage: service tokens', () => {
  it('lists the tokens with what each may do and when it was last used', async () => {
    renderPage();
    const ha = await screen.findByRole('row', { name: /Home Assistant/ });
    expect(ha).toHaveTextContent('Read and write');
    expect(ha).toHaveTextContent('Dec 14, 10:05 am');
    const backup = screen.getByRole('row', { name: /Backup script/ });
    expect(backup).toHaveTextContent('Read only');
    expect(backup).toHaveTextContent('Never');
  });

  it('says so when there are none', async () => {
    renderPage({ 'GET /api/v1/tokens': () => json({ tokens: [] }) });
    expect(await screen.findByText('No service tokens.')).toBeInTheDocument();
  });

  it('makes a token and shows its secret once', async () => {
    const sent: unknown[] = [];
    renderPage({
      'POST /api/v1/tokens': ({ body }) => {
        sent.push(body);
        return json(apiTokenCreated(), 201);
      },
    });
    await screen.findByRole('row', { name: /Home Assistant/ });
    await userEvent.click(screen.getByRole('button', { name: 'Add a token' }));
    const form = await screen.findByRole('dialog', { name: 'Add a token' });
    await userEvent.type(within(form).getByRole('textbox', { name: /^Name/ }), 'Home Assistant');
    await userEvent.selectOptions(
      within(form).getByRole('combobox', { name: /^What it may do/ }),
      'write',
    );
    await userEvent.click(within(form).getByRole('button', { name: 'Make the token' }));

    const shown = await screen.findByRole('dialog', { name: 'Token for Home Assistant' });
    expect(shown).toHaveTextContent(apiTokenCreated().secret);
    expect(shown).toHaveTextContent('It is shown once.');
    expect(sent).toEqual([{ name: 'Home Assistant', scope: 'write' }]);
  });

  it('revokes a token after asking', async () => {
    const calls: string[] = [];
    renderPage({
      'DELETE /api/v1/tokens/2': () => {
        calls.push('revoked');
        return noContent();
      },
    });
    const backup = await screen.findByRole('row', { name: /Backup script/ });
    await userEvent.click(within(backup).getByRole('button', { name: 'Revoke' }));
    const confirm = await screen.findByRole('dialog', { name: 'Revoke Backup script?' });
    expect(calls).toEqual([]);
    await userEvent.click(within(confirm).getByRole('button', { name: 'Revoke' }));
    await screen.findByRole('row', { name: /Home Assistant/ });
    expect(calls).toEqual(['revoked']);
  });
});

describe('DevicesAdminPage: household settings', () => {
  it('shows the settings and saves a change', async () => {
    const sent: unknown[] = [];
    renderPage({
      'PUT /api/v1/settings': ({ body }) => {
        sent.push(body);
        return json(settings({ resetWeekday: 6, idleSeconds: 120 }));
      },
    });
    const household = await screen.findByRole('region', { name: 'Household' });
    const timezone = await within(household).findByRole('combobox', { name: /^Timezone/ });
    expect(timezone).toHaveValue('America/Chicago');
    const save = within(household).getByRole('button', { name: 'Save settings' });
    // Nothing to save until something changes.
    expect(save).toBeDisabled();

    await userEvent.selectOptions(
      within(household).getByRole('combobox', { name: /^Weekly reset day/ }),
      'Saturday',
    );
    const idle = within(household).getByRole('textbox', { name: /^Idle time/ });
    await userEvent.clear(idle);
    await userEvent.type(idle, '120');
    await userEvent.click(save);

    expect(await within(household).findByRole('status')).toHaveTextContent('Saved');
    expect(sent).toEqual([
      { timezone: 'America/Chicago', resetWeekday: 6, dinnerTime: '18:00', idleSeconds: 120 },
    ]);
  });

  it("shows the server's sentence for a timezone it does not know", async () => {
    renderPage({
      'PUT /api/v1/settings': () =>
        refusal(
          422,
          'Unprocessable Entity',
          'timezone must be an IANA zone name, such as America/Chicago',
        ),
    });
    const household = await screen.findByRole('region', { name: 'Household' });
    const timezone = await within(household).findByRole('combobox', { name: /^Timezone/ });
    await userEvent.clear(timezone);
    await userEvent.type(timezone, 'Mars/Olympus');
    await userEvent.click(within(household).getByRole('button', { name: 'Save settings' }));
    expect(await within(household).findByRole('alert')).toHaveTextContent(
      'timezone must be an IANA zone name',
    );
  });

  it('shows the error when the settings cannot be loaded', async () => {
    renderPage({
      'GET /api/v1/settings': () => refusal(500, 'Internal Server Error', 'internal error'),
    });
    const household = await screen.findByRole('region', { name: 'Household' });
    expect(await within(household).findByRole('alert')).toHaveTextContent(
      'Could not load the settings',
    );
  });
});
