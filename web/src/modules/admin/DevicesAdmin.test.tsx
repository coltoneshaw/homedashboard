import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DevicesAdmin } from './DevicesAdmin';

describe('DevicesAdmin', () => {
  it('adds a device and revokes one after a confirm', async () => {
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(screen.getByRole('button', { name: 'Add a device' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a device' });
    await userEvent.type(
      within(dialog).getByRole('textbox', { name: 'Device name' }),
      'Hall tablet',
    );
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Kind' }), 'Phone');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('row', { name: /Hall tablet.*Phone.*Never.*Active/ })).toBeVisible();

    expect(screen.queryByRole('button', { name: 'Revoke Old tablet' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Revoke Kitchen wall' }));
    const confirm = await screen.findByRole('dialog', { name: 'Revoke Kitchen wall?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Revoke' }));
    expect(screen.getByRole('row', { name: /Kitchen wall.*Revoked/ })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Revoke Kitchen wall' })).not.toBeInTheDocument();
  });
});
