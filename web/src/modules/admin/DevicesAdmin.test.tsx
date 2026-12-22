import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DevicesAdmin } from './DevicesAdmin';

describe('DevicesAdmin', () => {
  it('revokes one after a confirm', async () => {
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    expect(screen.queryByRole('button', { name: 'Revoke Old tablet' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Revoke Kitchen wall' }));
    const confirm = await screen.findByRole('dialog', { name: 'Revoke Kitchen wall?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Revoke' }));
    expect(screen.getByRole('row', { name: /Kitchen wall.*Revoked/ })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Revoke Kitchen wall' })).not.toBeInTheDocument();
  });
});
