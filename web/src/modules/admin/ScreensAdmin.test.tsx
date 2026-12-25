import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { IdleSettings, SettingsInput } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { idleSettings, settings } from '@/test/wireFixtures';
import { ScreensAdmin } from './ScreensAdmin';

const LABEL = 'Seconds before a screen forgets who is here';
const DIM = 'Dim photos to (percent)';

/**
The household's settings as the server keeps them, and every change sent.
*/
function householdServer(refusing?: {
  route: 'PUT /settings' | 'PUT /idle/settings';
  status: number;
  sentence: string;
}) {
  let held = settings({
    timezone: 'Europe/Dublin',
    resetWeekday: 1,
    dinnerTime: '17:30',
    idleSeconds: 90,
  });
  let idle = idleSettings({ dimPercent: 40 });
  const sent: SettingsInput[] = [];
  const sentIdle: IdleSettings[] = [];
  stubApi({
    'GET /idle/settings': () => idle,
    'PUT /idle/settings': ({ body }) => {
      if (refusing?.route === 'PUT /idle/settings')
        return refuse(refusing.status, refusing.sentence);
      sentIdle.push(body);
      idle = body;
      return idle;
    },
    'GET /settings': () => held,
    'PUT /settings': ({ body }) => {
      if (refusing?.route === 'PUT /settings') return refuse(refusing.status, refusing.sentence);
      sent.push(body);
      held = { ...held, ...body };
      return held;
    },
  });
  return { sent, sentIdle };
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
      {
        householdName: 'The Alder House',
        timezone: 'Europe/Dublin',
        resetWeekday: 1,
        dinnerTime: '17:30',
        idleSeconds: 45,
      },
    ]);
    expect(server.sentIdle).toEqual([]);
  });

  it('dims the idle photos and keeps the other idle settings', async () => {
    const server = householdServer();
    renderUi(<ScreensAdmin />, { surface: 'admin', route: '/admin/screens' });
    const field = await screen.findByRole('textbox', { name: DIM });
    expect(field).toHaveValue('40');
    await userEvent.clear(field);
    await userEvent.type(field, '25');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved')).toBeVisible();
    expect(server.sentIdle).toEqual([idleSettings({ dimPercent: 25 })]);
    expect(server.sent).toEqual([]);
  });

  it.each([
    [LABEL, '5', 'A whole number from 15 to 3600'],
    [DIM, '9', 'A whole number from 10 to 100'],
    [DIM, '101', 'A whole number from 10 to 100'],
  ])('%s refuses %s', async (label, typed, message) => {
    const server = householdServer();
    renderUi(<ScreensAdmin />, { surface: 'admin', route: '/admin/screens' });
    const field = await screen.findByRole('textbox', { name: label });
    await userEvent.clear(field);
    await userEvent.type(field, typed);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText(message)).toBeVisible();
    expect(server.sent).toEqual([]);
    expect(server.sentIdle).toEqual([]);
  });

  it.each([
    ['PUT /settings', LABEL, '45', 403, 'This needs a parent.'],
    ['PUT /settings', LABEL, '45', 422, 'Idle seconds are out of range.'],
    ['PUT /idle/settings', DIM, '25', 403, 'This needs a parent.'],
    ['PUT /idle/settings', DIM, '25', 422, 'Dim must be from 10 to 100.'],
  ] as const)(
    'shows the server sentence when %s answers %s %i',
    async (route, label, typed, status, sentence) => {
      const server = householdServer({ route, status, sentence });
      renderUi(<ScreensAdmin />, { surface: 'admin', route: '/admin/screens' });
      const field = await screen.findByRole('textbox', { name: label });
      await userEvent.clear(field);
      await userEvent.type(field, typed);
      await userEvent.click(screen.getByRole('button', { name: 'Save' }));
      expect(await screen.findByText(sentence)).toBeVisible();
      expect(screen.queryByText('Saved')).toBeNull();
      expect(server.sent).toEqual([]);
      expect(server.sentIdle).toEqual([]);
    },
  );
});
