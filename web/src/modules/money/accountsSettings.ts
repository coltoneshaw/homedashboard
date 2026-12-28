import type { MoneyAccount } from '@/lib/wire';

/**
What a parent sets on an Accounts tile: the accounts it shows, by each one's
lasting `ref`, so a renamed account stays picked. None picked is every open account.
*/
export interface AccountsSettings {
  shown: readonly string[];
}

/**
Stored settings as the tile can use them; never throws.
*/
export function parseAccounts(raw: unknown): AccountsSettings {
  if (typeof raw !== 'object' || raw === null || !('shown' in raw)) return { shown: [] };
  const { shown } = raw;
  return {
    shown: Array.isArray(shown)
      ? shown.filter((each): each is string => typeof each === 'string')
      : [],
  };
}

/**
The accounts the tile was set to show, in the budget's order. None set, or none
of those set still open, is every one.
*/
export function shownOf(
  accounts: readonly MoneyAccount[],
  shown: readonly string[],
): MoneyAccount[] {
  const picked = accounts.filter((account) => shown.includes(account.ref));
  return picked.length === 0 ? [...accounts] : picked;
}
