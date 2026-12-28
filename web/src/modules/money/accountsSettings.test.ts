import { describe, expect, it } from 'vitest';
import { moneyAccounts } from '@/test/wireFixtures';
import { parseAccounts, shownOf } from './accountsSettings';

describe('accounts settings', () => {
  it.each([
    { raw: undefined, shown: [] },
    { raw: null, shown: [] },
    { raw: 'a-card', shown: [] },
    { raw: { shown: 'a-card' }, shown: [] },
    { raw: { shown: ['a-card', 4, null, 'a-savings'] }, shown: ['a-card', 'a-savings'] },
  ])('reads $raw as $shown', ({ raw, shown }) => {
    expect(parseAccounts(raw)).toEqual({ shown });
  });

  it.each([
    { shown: [], names: ['Checking', 'Savings', 'Credit card'] },
    { shown: ['a-card', 'a-checking'], names: ['Checking', 'Credit card'] },
    { shown: ['a-closed'], names: ['Checking', 'Savings', 'Credit card'] },
  ])('shows $names for $shown', ({ shown, names }) => {
    const { accounts } = moneyAccounts();
    expect(shownOf(accounts, shown).map((account) => account.name)).toEqual(names);
  });

  it('keeps a picked account when it is renamed', () => {
    const { accounts } = moneyAccounts();
    const renamed = accounts.map((account) =>
      account.ref === 'a-savings' ? { ...account, name: 'Rainy day' } : account,
    );
    expect(shownOf(renamed, ['a-savings']).map((account) => account.name)).toEqual(['Rainy day']);
  });
});
