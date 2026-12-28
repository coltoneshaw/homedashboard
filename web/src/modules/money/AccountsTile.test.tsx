import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyAccounts, moneyAccountsHidden, session } from '@/test/wireFixtures';
import { AccountsTile } from './AccountsTile';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

describe('Accounts', () => {
  it('shows a parent the net figure and every balance, owed money below zero', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/accounts': () => moneyAccounts() });
    renderUi(<AccountsTile settings={{ shown: [] }} size="2x2" />);
    expect(await screen.findByText('Credit card')).toBeInTheDocument();
    expect(screen.getByText(/13,360/)).toBeInTheDocument();
    expect(screen.getByText(/640/)).toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'Share of each account' })).toBeInTheDocument();
  });

  it('shows anyone else names and kinds, no figures and no count of what is kept', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/accounts': () => moneyAccountsHidden() });
    renderUi(<AccountsTile settings={{ shown: [] }} size="2x2" />);
    const found = await screen.findAllByText('Checking');
    expect(found.length).toBeGreaterThan(1);
    expect(screen.getAllByText('Savings').length).toBeGreaterThan(0);
    expect(screen.queryByText(/\$/)).toBeNull();
    expect(screen.queryByText('net')).toBeNull();
    expect(screen.queryByRole('img', { name: 'Share of each account' })).toBeNull();
    expect(screen.queryByText(/\d+ more/)).toBeNull();
  });

  it('shows only the picked accounts and counts the net from them', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/accounts': () => moneyAccounts() });
    renderUi(<AccountsTile settings={{ shown: ['a-savings', 'a-card'] }} size="2x2" />);
    expect(await screen.findByText('Credit card')).toBeInTheDocument();
    expect(screen.queryByText('Checking')).toBeNull();
    expect(screen.getByText(/8,360/)).toBeInTheDocument();
  });

  it.each([
    { name: 'Checking', kind: 'checking' as const, beside: null },
    { name: 'Everyday', kind: 'checking' as const, beside: 'Checking' },
    { name: 'Visa', kind: 'credit_card' as const, beside: 'Credit card' },
  ])('beside $name says $beside', async ({ name, kind, beside }) => {
    const account = { ref: 'a-1', name, kind, isOwed: false, onBudget: true, balanceCents: 100 };
    stubApi({
      'GET /session': parent,
      'GET /money/accounts': () => moneyAccounts({ accounts: [account] }),
    });
    renderUi(<AccountsTile settings={{ shown: [] }} size="2x2" />);
    expect(await screen.findByText(name)).toBeInTheDocument();
    if (beside === null) expect(screen.getAllByText(name)).toHaveLength(1);
    else expect(screen.getByText(beside)).toBeInTheDocument();
  });
});
