import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyAccounts, moneyAccountsHidden, session } from '@/test/wireFixtures';
import { AccountsTile } from './AccountsTile';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

describe('Accounts', () => {
  it('shows a parent the net figure and every balance, owed money below zero', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/accounts': () => moneyAccounts() });
    renderUi(<AccountsTile settings={undefined} size="2x2" />);
    expect(await screen.findByText('Credit card')).toBeInTheDocument();
    expect(screen.getByText(/13,360/)).toBeInTheDocument();
    expect(screen.getByText(/640/)).toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'Share of each account' })).toBeInTheDocument();
  });

  it('shows anyone else names and kinds, no figures and no count of what is kept', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/accounts': () => moneyAccountsHidden() });
    renderUi(<AccountsTile settings={undefined} size="2x2" />);
    const found = await screen.findAllByText('Checking');
    expect(found.length).toBeGreaterThan(1);
    expect(screen.getAllByText('Savings').length).toBeGreaterThan(0);
    expect(screen.queryByText(/\$/)).toBeNull();
    expect(screen.queryByText('net')).toBeNull();
    expect(screen.queryByRole('img', { name: 'Share of each account' })).toBeNull();
    expect(screen.queryByText(/\d+ more/)).toBeNull();
  });
});
