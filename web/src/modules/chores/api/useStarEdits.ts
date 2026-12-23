import { useChange } from '@/lib/useChange';
import type { StarAdjust, StarRules } from '@/lib/wire';

/**
Saves the star rules whole, as the server last sent them with the change made. The server checks the amounts and says no in its own words.
*/
export function useSetStarRules() {
  return useChange('PUT /stars/rules', (body: StarRules) => ({ body }));
}

/**
Puts stars in the family's bank or takes them out by hand, with a note for the ledger.
*/
export function useAdjustStars() {
  return useChange('POST /stars/adjust', (body: StarAdjust) => ({ body }));
}

/**
Gives a bought or spun reward back. The stars it cost return to the bank.
*/
export function useRefundRedemption() {
  return useChange('POST /rewards/redemptions/{id}/refund', (id: number) => ({ path: { id } }));
}
