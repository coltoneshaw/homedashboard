import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Device } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  device,
  deviceCreated,
  deviceList,
  pinLockedDevice,
  session,
  settings,
} from '@/test/wireFixtures';
import { DevicesAdmin } from './DevicesAdmin';

function serve(extra: Parameters<typeof stubApi>[0] = {}) {
  let rows: Device[] = deviceList().devices;
  const calls: string[] = [];
  stubApi({
    'GET /session': () => session({ kind: 'pin', canAdmin: true, deviceId: 1 }),
    'GET /settings': () => settings(),
    'GET /devices': () => ({ devices: rows }),
    'DELETE /devices/{id}': ({ path }) => {
      calls.push(`DELETE ${path['id'] ?? ''}`);
      rows = rows.filter((row) => String(row.id) !== path['id']);
      return undefined;
    },
    'PUT /devices/{id}': ({ path, body }) => {
      calls.push(`PUT ${path['id'] ?? ''} ${body.name}`);
      const found = rows.find((row) => String(row.id) === path['id']) ?? device();
      const renamed = { ...found, name: body.name };
      rows = rows.map((row) => (row.id === renamed.id ? renamed : row));
      return renamed;
    },
    ...extra,
  });
  return calls;
}

describe('DevicesAdmin', () => {
  it('lists what the server sends and marks this screen', async () => {
    serve();
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    expect(
      await screen.findByRole('row', { name: /Living room wall.*This screen.*Wall/ }),
    ).toBeVisible();
    expect(screen.getByRole('row', { name: /Jo's phone.*Browser.*Never/ })).toBeVisible();
    expect(screen.getAllByText('This screen')).toHaveLength(1);
  });

  it.each([
    {
      case: 'another screen',
      name: "Jo's phone",
      warns: false,
    },
    {
      case: 'this screen',
      name: 'Living room wall',
      warns: true,
    },
  ])(
    'revokes $case after a confirm, and says so once the server answers',
    async ({ name, warns }) => {
      const calls = serve();
      renderUi(<DevicesAdmin />, { surface: 'admin' });
      await userEvent.click(await screen.findByRole('button', { name: `Revoke ${name}` }));
      const confirm = await screen.findByRole('dialog', { name: `Revoke ${name}?` });
      expect(within(confirm).queryByText(/screen you are on/) !== null).toBe(warns);
      expect(calls).toEqual([]);
      await userEvent.click(within(confirm).getByRole('button', { name: 'Revoke' }));
      expect(await screen.findByText(`${name} is revoked.`)).toBeVisible();
      expect(calls).toHaveLength(1);
      expect(screen.queryByRole('row', { name: new RegExp(name) })).not.toBeInTheDocument();
    },
  );

  it('sends one revoke on a double tap', async () => {
    const calls = serve();
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: "Revoke Jo's phone" }));
    const confirm = await screen.findByRole('dialog', { name: "Revoke Jo's phone?" });
    await userEvent.dblClick(within(confirm).getByRole('button', { name: 'Revoke' }));
    await screen.findByText("Jo's phone is revoked.");
    expect(calls).toEqual(['DELETE 2']);
  });

  it('says what the server said when it refuses, and claims nothing', async () => {
    serve({ 'DELETE /devices/{id}': () => refuse(403, 'Only a parent can revoke a screen.') });
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: "Revoke Jo's phone" }));
    const confirm = await screen.findByRole('dialog', { name: "Revoke Jo's phone?" });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Revoke' }));
    expect(await screen.findByText('Only a parent can revoke a screen.')).toBeVisible();
    expect(screen.queryByText(/is revoked/)).not.toBeInTheDocument();
    expect(screen.getByRole('row', { name: /Jo's phone/ })).toBeVisible();
  });

  it('renames, and sends the other settings as they were', async () => {
    const calls = serve();
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: "Rename Jo's phone" }));
    const dialog = await screen.findByRole('dialog', { name: "Rename Jo's phone" });
    const field = within(dialog).getByRole('textbox', { name: /Device name/ });
    await userEvent.clear(field);
    await userEvent.type(field, 'Jo tablet');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await screen.findByRole('row', { name: /Jo tablet/ })).toBeVisible();
    expect(calls).toEqual(['PUT 2 Jo tablet']);
  });

  it('shows the new link once after the server answers, copies it, and drops it on close', async () => {
    const user = userEvent.setup();
    serve({
      'POST /devices/{id}/rotate': () =>
        deviceCreated({ enrollUrl: 'https://home.example/enroll#abc' }),
    });
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await user.click(await screen.findByRole('button', { name: "New link for Jo's phone" }));
    const confirm = await screen.findByRole('dialog', { name: "New link for Jo's phone?" });
    await user.click(within(confirm).getByRole('button', { name: 'New link' }));
    const link = await screen.findByRole('dialog', { name: "New link for Jo's phone" });
    expect(within(link).getByText('https://home.example/enroll#abc')).toBeVisible();
    expect(within(link).getByText('Open it on the screen. It works once.')).toBeVisible();
    await user.click(within(link).getByRole('button', { name: 'Copy link' }));
    expect(await within(link).findByText('Copied')).toBeVisible();
    expect(await navigator.clipboard.readText()).toBe('https://home.example/enroll#abc');
    await user.click(within(link).getByRole('button', { name: 'Close' }));
    await waitFor(() => {
      expect(screen.queryByText('https://home.example/enroll#abc')).not.toBeInTheDocument();
    });
  });

  it('warns before the screen you are on gets a new link', async () => {
    serve();
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(
      await screen.findByRole('button', { name: 'New link for Living room wall' }),
    );
    const confirm = await screen.findByRole('dialog', { name: 'New link for Living room wall?' });
    expect(within(confirm).getByText(/screen you are on. It signs out now/)).toBeVisible();
  });

  it('says what the server said when a new link is refused', async () => {
    serve({ 'POST /devices/{id}/rotate': () => refuse(403, 'Only a parent can do that.') });
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: "New link for Jo's phone" }));
    const confirm = await screen.findByRole('dialog', { name: "New link for Jo's phone?" });
    await userEvent.click(within(confirm).getByRole('button', { name: 'New link' }));
    expect(await screen.findByText('Only a parent can do that.')).toBeVisible();
    expect(
      screen.queryByRole('dialog', { name: "New link for Jo's phone" }),
    ).not.toBeInTheDocument();
  });

  it('clears an earlier refusal when a later change goes through', async () => {
    let isRefused = true;
    serve({
      'DELETE /devices/{id}': () => (isRefused ? refuse(403, 'Not now.') : undefined),
      'POST /devices/{id}/rotate': () =>
        deviceCreated({ enrollUrl: 'https://home.example/enroll#x' }),
    });
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: "Revoke Jo's phone" }));
    let confirm = await screen.findByRole('dialog', { name: "Revoke Jo's phone?" });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Revoke' }));
    expect(await screen.findByText('Not now.')).toBeVisible();
    isRefused = false;
    await userEvent.click(screen.getByRole('button', { name: "New link for Jo's phone" }));
    confirm = await screen.findByRole('dialog', { name: "New link for Jo's phone?" });
    await userEvent.click(within(confirm).getByRole('button', { name: 'New link' }));
    await screen.findByRole('dialog', { name: "New link for Jo's phone" });
    expect(screen.queryByText('Not now.')).not.toBeInTheDocument();
  });

  it('says so when the list cannot load', async () => {
    serve({ 'GET /devices': () => refuse(500, 'Could not read devices.') });
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    expect(await screen.findByText('Could not read devices.')).toBeVisible();
  });
});

describe('DevicesAdmin, PIN sign-in lock', () => {
  const tablet = /Kitchen tablet/;

  function serveLocked(
    until: string | null | undefined,
    extra: Parameters<typeof stubApi>[0] = {},
  ) {
    const calls: string[] = [];
    let row = pinLockedDevice();
    if (until === undefined) delete row.pinLockedUntil;
    else row = { ...row, pinLockedUntil: until } as Device;
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true, deviceId: 1 }),
      'GET /settings': () => settings(),
      'GET /devices': () => ({ devices: [device(), row] }),
      'POST /devices/{id}/pin-unlock': ({ path }) => {
        calls.push(`UNLOCK ${path['id'] ?? ''}`);
        row = { ...row };
        delete row.pinLockedUntil;
        return row;
      },
      ...extra,
    });
    return calls;
  }

  it.each([
    {
      case: 'later today',
      until: '2026-12-14T18:40:00Z',
      says: 'PIN sign-in locked until 12:40 PM',
    },
    {
      case: 'another day',
      until: '2026-12-15T16:05:00Z',
      says: 'PIN sign-in locked until Dec 15, 10:05 AM',
    },
  ])('says a screen is locked, $case', async ({ until, says }) => {
    serveLocked(until);
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    expect(await screen.findByRole('row', { name: new RegExp(says) })).toBeVisible();
    expect(screen.getAllByRole('button', { name: /^Unlock PIN sign-in on/ })).toHaveLength(1);
  });

  it.each([
    { case: 'absent', until: undefined },
    { case: 'null', until: null },
    // The server may not have read the row again yet: a time gone by is open.
    { case: 'already past', until: '2026-12-14T16:00:00Z' },
  ])('shows nothing new when pinLockedUntil is $case', async ({ until }) => {
    serveLocked(until);
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await screen.findByRole('row', { name: tablet });
    expect(screen.queryByText(/PIN sign-in locked/)).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Unlock PIN sign-in/ })).not.toBeInTheDocument();
  });

  it('asks first, unlocks once, and the row opens again', async () => {
    const calls = serveLocked('2026-12-14T18:40:00Z');
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Unlock PIN sign-in on Kitchen tablet' }),
    );
    const confirm = await screen.findByRole('dialog', {
      name: 'Unlock PIN sign-in on Kitchen tablet?',
    });
    expect(calls).toEqual([]);
    await userEvent.dblClick(within(confirm).getByRole('button', { name: 'Unlock PIN sign-in' }));
    expect(await screen.findByText('PIN sign-in is open on Kitchen tablet.')).toBeVisible();
    expect(calls).toEqual(['UNLOCK 3']);
    await waitFor(() => {
      expect(screen.queryByText(/PIN sign-in locked/)).not.toBeInTheDocument();
    });
  });

  it('says what the server said when it refuses, and the row stays locked', async () => {
    serveLocked('2026-12-14T18:40:00Z', {
      'POST /devices/{id}/pin-unlock': () => refuse(403, 'Only a parent can unlock a screen.'),
    });
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Unlock PIN sign-in on Kitchen tablet' }),
    );
    const confirm = await screen.findByRole('dialog');
    await userEvent.click(within(confirm).getByRole('button', { name: 'Unlock PIN sign-in' }));
    expect(await screen.findByText('Only a parent can unlock a screen.')).toBeVisible();
    expect(screen.getByText(/PIN sign-in locked until 12:40 PM/)).toBeVisible();
  });
});
