import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { SettingsInput } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { settings } from '@/test/wireFixtures';
import { ScreensAdmin } from './ScreensAdmin';

const LABEL = 'Seconds before a screen forgets who is here';

/**
The household's settings as the server keeps them, and every change sent.
*/
function householdServer() {
  let held = settings({
    timezone: 'Europe/Dublin',
    resetWeekday: 1,
    dinnerTime: '17:30',
    idleSeconds: 90,
  });
  const sent: SettingsInput[] = [];
  stubApi({
    'GET /settings': () => held,
    'PUT /settings': ({ body }) => {
      sent.push(body);
      held = { ...held, ...body };
      return held;
    },
  });
  return { sent };
}

describe('ScreensAdmin', () => {
  it('changes the idle seconds and keeps the other settings', async () => {
    const server = householdServer();
    renderUi(<ScreensAdmin />, { surface: 'admin', route: '/admin/screens' });
    const field = await screen.findByRole('textbox', { name: LABEL });
    expect(field).toHaveValue('90');
    await userEvent.clear(field);
    await userEvent.type(field, '45');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved')).toBeVisible();
    expect(server.sent).toEqual([
      { timezone: 'Europe/Dublin', resetWeekday: 1, dinnerTime: '17:30', idleSeconds: 45 },
    ]);
  });

  it('refuses a number outside 15 to 3600', async () => {
    const server = householdServer();
    renderUi(<ScreensAdmin />, { surface: 'admin', route: '/admin/screens' });
    const field = await screen.findByRole('textbox', { name: LABEL });
    await userEvent.clear(field);
    await userEvent.type(field, '5');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('A whole number from 15 to 3600')).toBeVisible();
    expect(server.sent).toEqual([]);
  });
});
