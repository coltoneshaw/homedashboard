import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ModuleSettings, PushType, SettingsInput } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { moduleList, phoneQuietHours, session, settings } from '@/test/wireFixtures';
import { PhoneQuietHours } from './PhoneQuietHours';
import { PhoneTypes } from './PhoneTypes';

const LEAVE: PushType = {
  type: 'calendar.leave',
  module: 'calendar',
  line: 'Time to leave',
  phone: true,
};

describe('PhoneQuietHours', () => {
  it.each([
    {
      name: 'turns quiet hours on with the times typed',
      from: phoneQuietHours({ enabled: false }),
      act: async () => {
        await userEvent.click(screen.getByRole('switch', { name: 'Quiet hours' }));
        await userEvent.clear(screen.getByLabelText(/From/));
        await userEvent.type(screen.getByLabelText(/From/), '21:30');
      },
      sent: { enabled: true, start: '21:30', end: '06:00' },
    },
    {
      name: 'turns quiet hours off',
      from: phoneQuietHours({ enabled: true, start: '23:00', end: '07:00' }),
      act: async () => {
        await userEvent.click(screen.getByRole('switch', { name: 'Quiet hours' }));
      },
      sent: { enabled: false, start: '23:00', end: '07:00' },
    },
  ])('$name, and sends the other settings back as read', async ({ from, act, sent }) => {
    const put: SettingsInput[] = [];
    const held = settings({ phoneQuietHours: from });
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true }),
      'GET /settings': () => held,
      'PUT /settings': ({ body }) => {
        put.push(body);
        return held;
      },
    });
    renderUi(<PhoneQuietHours settings={held} hours={from} />, { surface: 'admin' });
    const save = screen.getByRole('button', { name: 'Save' });
    expect(save).toBeDisabled();
    await act();
    await userEvent.click(save);
    await waitFor(() => {
      expect(put).toHaveLength(1);
    });
    expect(put[0]).toEqual({
      householdName: held.householdName,
      timezone: held.timezone,
      resetWeekday: held.resetWeekday,
      dinnerTime: held.dinnerTime,
      idleSeconds: held.idleSeconds,
      phoneQuietHours: sent,
    });
  });

  it('keeps the times while quiet hours are off, and does not let them be typed', () => {
    stubApi({ 'GET /session': () => session({ kind: 'pin', canAdmin: true }) });
    renderUi(
      <PhoneQuietHours settings={settings()} hours={phoneQuietHours({ enabled: false })} />,
      {
        surface: 'admin',
      },
    );
    expect(screen.getByLabelText(/From/)).toBeDisabled();
    expect(screen.getByLabelText(/From/)).toHaveValue('22:00');
    expect(screen.getByLabelText(/To/)).toHaveValue('06:00');
  });
});

function serve(stored: unknown, isReadFailing = false) {
  const put: ModuleSettings[] = [];
  stubApi({
    'GET /session': () => session({ kind: 'pin', canAdmin: true }),
    'GET /modules': () =>
      moduleList({
        modules: [
          {
            id: 'calendar',
            name: 'Calendar',
            about: '',
            isEnabled: true,
            isCore: false,
            pages: [],
          },
        ],
      }),
    'GET /modules/{id}/settings': () =>
      isReadFailing ? refuse(500, 'Could not read.') : { settings: stored },
    'PUT /modules/{id}/settings': ({ body }) => {
      put.push(body);
      return body;
    },
  });
  return put;
}

describe('PhoneTypes', () => {
  it.each([
    {
      name: 'keeps the module’s other settings and its other switches',
      stored: { lead: 15, phone: { 'calendar.other': false } },
      type: LEAVE,
      sent: { lead: 15, phone: { 'calendar.other': false, 'calendar.leave': false } },
    },
    {
      name: 'starts the switches when the module has none',
      stored: null,
      type: LEAVE,
      sent: { phone: { 'calendar.leave': false } },
    },
    {
      name: 'turns a type back on',
      stored: { phone: { 'calendar.leave': false } },
      type: { ...LEAVE, phone: false },
      sent: { phone: { 'calendar.leave': true } },
    },
  ])('$name', async ({ stored, type, sent }) => {
    const put = serve(stored);
    renderUi(<PhoneTypes types={[type]} />, { surface: 'admin' });
    expect(await screen.findByText('Calendar')).toBeVisible();
    await userEvent.click(screen.getByRole('switch', { name: 'Time to leave' }));
    await waitFor(() => {
      expect(put).toEqual([{ settings: sent }]);
    });
  });

  it('says so and sends nothing when it cannot read the module’s settings', async () => {
    const put = serve(null, true);
    renderUi(<PhoneTypes types={[LEAVE]} />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('switch', { name: 'Time to leave' }));
    expect(await screen.findByText('Could not read.')).toBeVisible();
    expect(put).toEqual([]);
  });

  it('draws nothing when no type reaches a phone', () => {
    serve(null);
    renderUi(<PhoneTypes types={[]} />, { surface: 'admin' });
    expect(screen.queryByText('Sent to phones')).toBeNull();
    expect(screen.queryByRole('switch')).toBeNull();
  });
});
