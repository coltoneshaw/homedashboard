import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { PushPhone, PushPhones } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { phoneQuietHours, session, settings } from '@/test/wireFixtures';
import { PhonesAdmin } from './PhonesAdmin';

function phone(over: Partial<PushPhone> = {}): PushPhone {
  return {
    id: 1,
    personId: 1,
    person: 'Sam',
    deviceId: 4,
    device: 'Red phone',
    service: 'apple',
    needsTurningOnAgain: false,
    createdAt: '2026-12-20T10:00:00Z',
    updatedAt: '2026-12-20T10:00:00Z',
    ...over,
  };
}

function serve(answer: Partial<PushPhones> = {}) {
  let rows = answer.phones ?? [phone()];
  const removed: string[] = [];
  stubApi({
    'GET /session': () => session({ kind: 'pin', canAdmin: true, deviceId: 1 }),
    'GET /settings': () => settings(),
    'GET /push/subscriptions': () => ({
      enabled: true,
      missing: [],
      types: [],
      ...answer,
      phones: rows,
    }),
    'DELETE /push/subscriptions/{id}': ({ path }) => {
      removed.push(String(path['id']));
      rows = rows.filter((row) => String(row.id) !== String(path['id']));
      return undefined;
    },
  });
  return removed;
}

describe('PhonesAdmin', () => {
  it.each([
    {
      name: 'a phone that gets notices',
      row: phone(),
      enabled: true,
      seen: /Sam.*Red phone.*Apple.*On.*Never/,
    },
    {
      name: 'a phone its service turned away',
      row: phone({ service: 'google', needsTurningOnAgain: true }),
      enabled: true,
      seen: /Google.*Needs turning on again/,
    },
    {
      name: 'a phone while the server cannot send',
      row: phone({ service: 'mozilla' }),
      enabled: false,
      seen: /Firefox.*Off/,
    },
  ])('says whether $name gets notices', async ({ row, enabled, seen }) => {
    serve({ phones: [row], enabled });
    renderUi(<PhonesAdmin />, { surface: 'admin' });
    expect(await screen.findByRole('row', { name: seen })).toBeVisible();
  });

  it('says what the server still needs before any phone gets notices', async () => {
    serve({ enabled: false, missing: ['Set the push keys.', 'Set the contact address.'] });
    renderUi(<PhonesAdmin />, { surface: 'admin' });
    expect(await screen.findByText('Phones get no notices yet')).toBeVisible();
    expect(screen.getByText('Set the push keys.')).toBeVisible();
    expect(screen.getByText('Set the contact address.')).toBeVisible();
  });

  it('shows no warning when phones can get notices', async () => {
    serve();
    renderUi(<PhonesAdmin />, { surface: 'admin' });
    await screen.findByRole('row', { name: /Red phone/ });
    expect(screen.queryByText('Phones get no notices yet')).toBeNull();
  });

  it('says so when no phone gets notices', async () => {
    serve({ phones: [] });
    renderUi(<PhonesAdmin />, { surface: 'admin' });
    expect(await screen.findByText('No phone gets notices yet.')).toBeVisible();
  });

  it('removes a phone only after it asks', async () => {
    const removed = serve();
    renderUi(<PhonesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Red phone' }));
    const dialog = await screen.findByRole('dialog', { name: 'Remove Red phone?' });
    expect(within(dialog).getByText(/Sam gets no notices on it/)).toBeVisible();
    expect(removed).toEqual([]);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(removed).toEqual(['1']);
    });
    expect(await screen.findByText('No phone gets notices yet.')).toBeVisible();
  });
});

describe('PhonesAdmin settings', () => {
  it('shows the quiet hours and the kinds of notice sent to phones', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true, deviceId: 1 }),
      'GET /settings': () => settings({ phoneQuietHours: phoneQuietHours() }),
      'GET /push/subscriptions': () => ({
        enabled: true,
        missing: [],
        phones: [],
        types: [{ type: 'calendar.leave', module: 'calendar', line: 'Time to leave', phone: true }],
      }),
    });
    renderUi(<PhonesAdmin />, { surface: 'admin' });
    expect(await screen.findByRole('switch', { name: 'Quiet hours' })).toBeChecked();
    expect(screen.getByRole('switch', { name: 'Time to leave' })).toBeChecked();
  });

  it('turns quiet hours off, then shows the usual night grayed and nothing to save', async () => {
    let held = settings({ phoneQuietHours: phoneQuietHours({ start: '23:00', end: '07:00' }) });
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true, deviceId: 1 }),
      'GET /settings': () => held,
      'PUT /settings': () => {
        held = settings({ phoneQuietHours: phoneQuietHours({ enabled: false }) });
        return held;
      },
      'GET /push/subscriptions': () => ({ enabled: true, missing: [], phones: [], types: [] }),
    });
    renderUi(<PhonesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('switch', { name: 'Quiet hours' }));
    expect(screen.getByLabelText(/From/)).toHaveValue('22:00');
    expect(screen.getByLabelText(/To/)).toHaveValue('06:00');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    });
    expect(screen.getByRole('switch', { name: 'Quiet hours' })).not.toBeChecked();
    expect(screen.getByLabelText(/From/)).toBeDisabled();
  });
});
