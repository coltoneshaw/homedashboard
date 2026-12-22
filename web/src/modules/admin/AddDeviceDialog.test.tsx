import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { DevicesAdmin } from './DevicesAdmin';

const preview = (isSame: boolean) => ({
  browser: 'Chrome on Android',
  askedAt: '2026-12-22T18:00:00Z',
  expiresAt: '2026-12-22T18:10:00Z',
  sameNetwork: isSame,
});

const device = {
  id: 9,
  name: 'Kitchen tablet',
  kind: 'wall' as const,
  layoutMode: 'auto' as const,
  colorScheme: 'auto' as const,
  createdAt: '2026-12-22T18:05:00Z',
};

async function openDialog() {
  renderUi(<DevicesAdmin />, { surface: 'admin' });
  await userEvent.click(screen.getByRole('button', { name: 'Add a device' }));
  const dialog = await screen.findByRole('dialog', { name: 'Add a device' });
  await userEvent.type(
    within(dialog).getByRole('textbox', { name: /Code on the screen/ }),
    'k7qm 3xpd',
  );
  await userEvent.click(within(dialog).getByRole('button', { name: 'Next' }));
  return dialog;
}

describe('Add a device', () => {
  it.each([
    { case: 'on the parent network', same: true, button: 'Add', warning: false },
    { case: 'on another network', same: false, button: 'Add anyway', warning: true },
  ])('checks the code and names the screen, $case', async ({ same, button, warning }) => {
    let sent: unknown;
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true }),
      'POST /devices/claims/check': () => preview(same),
      'POST /devices/claims': ({ body }) => {
        sent = body;
        return device;
      },
    });
    const dialog = await openDialog();
    expect(await within(dialog).findByText('Chrome on Android')).toBeVisible();
    expect(within(dialog).queryByText('Not on your network') !== null).toBe(warning);
    await userEvent.type(within(dialog).getByRole('textbox', { name: /Name/ }), 'Kitchen tablet');
    await userEvent.click(within(dialog).getByRole('button', { name: button }));
    expect(await screen.findByText('Kitchen tablet added')).toBeVisible();
    expect(sent).toEqual({ code: 'k7qm 3xpd', name: 'Kitchen tablet', kind: 'wall' });
  });

  it.each([
    {
      case: 'the one 404',
      answer: () => refuse(404, 'That code does not work. Check the screen.'),
      says: 'That code does not work. Check the screen.',
    },
    {
      case: 'a 429 with the wait',
      answer: () =>
        Response.json({ detail: 'Slow down.' }, { status: 429, headers: { 'Retry-After': '900' } }),
      says: 'Too many tries. Try again in 15 min.',
    },
  ])('says $case in plain words', async ({ answer, says }) => {
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true }),
      'POST /devices/claims/check': answer,
    });
    const dialog = await openDialog();
    expect(await within(dialog).findByText(says)).toBeVisible();
  });

  it('says when another screen has the name', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true }),
      'POST /devices/claims/check': () => preview(true),
      'POST /devices/claims': () => refuse(409, 'Another screen has that name.'),
    });
    const dialog = await openDialog();
    await userEvent.type(await within(dialog).findByRole('textbox', { name: /Name/ }), 'Wall');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add' }));
    expect(await within(dialog).findByText('Another screen has that name.')).toBeVisible();
  });

  it('sends a double submit once, and the second tap cannot spend the code', async () => {
    let sent = 0;
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true }),
      'POST /devices/claims/check': () => preview(true),
      'POST /devices/claims': () => {
        sent += 1;
        return device;
      },
    });
    const dialog = await openDialog();
    await userEvent.type(
      await within(dialog).findByRole('textbox', { name: /Name/ }),
      'Kitchen tablet',
    );
    const add = within(dialog).getByRole('button', { name: 'Add' });
    await userEvent.dblClick(add);
    expect(await screen.findByText('Kitchen tablet added')).toBeVisible();
    expect(sent).toBe(1);
  });
});
