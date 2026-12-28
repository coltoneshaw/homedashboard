import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyAccounts } from '@/test/wireFixtures';
import { AccountsSettingsPanel } from './AccountsSettingsPanel';

describe('Accounts settings', () => {
  it('saves the picked accounts by their lasting id', async () => {
    stubApi({ 'GET /money/accounts': () => moneyAccounts() });
    const onChange = vi.fn();
    renderUi(<AccountsSettingsPanel settings={{ shown: ['a-card'] }} onChange={onChange} />);
    expect(await screen.findByRole('checkbox', { name: 'Credit card' })).toBeChecked();
    expect(screen.getByRole('checkbox', { name: 'Savings' })).not.toBeChecked();
    await userEvent.click(screen.getByRole('checkbox', { name: 'Savings' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onChange).toHaveBeenCalledWith({ shown: ['a-savings', 'a-card'] });
  });
});
