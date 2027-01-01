import type { MoneyCategoryMoney } from '@/lib/wire';

/**
The category a linked budget tile shows: the budget app's own id.
*/
export interface LinkedBudgetSettings {
  ref: string;
}

/**
A linked budget tile's settings from what the board kept. Never throws: a
setting that is not a short string is no category.
*/
export function parseLinkedBudget(raw: unknown): LinkedBudgetSettings {
  const kept = typeof raw === 'object' && raw !== null && 'ref' in raw ? raw.ref : '';
  return { ref: typeof kept === 'string' && kept.length <= 100 ? kept : '' };
}

/**
What a linked category says, as the tile draws it: the big figure and its
word, what it is out of, how full the bar is (undefined for none) and what
was spent. A limit counts what is left; a pot counts what it holds.
*/
export function linkedBudgetFacts(category: MoneyCategoryMoney) {
  const { leftCents, spentCents, limitCents, targetCents, savedCents = leftCents } = category;
  if (category.kind === 'pot') {
    return {
      bigCents: savedCents,
      word: 'saved',
      ofCents: targetCents,
      percent: share(savedCents, targetCents),
      spentCents: undefined,
    };
  }
  return {
    bigCents: Math.abs(leftCents),
    word: leftCents < 0 ? 'over' : 'left',
    ofCents: limitCents,
    percent: spentCents === undefined ? undefined : share(spentCents, limitCents),
    spentCents,
  };
}

function share(part: number, whole: number | undefined): number | undefined {
  return whole === undefined || whole <= 0 ? undefined : Math.round((part / whole) * 100);
}
