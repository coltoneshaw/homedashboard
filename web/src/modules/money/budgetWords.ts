import type { BudgetCategory } from './moneyFixtures';

/**
Whether a category has used all of its limit.
*/
export function isOverLimit(category: BudgetCategory): boolean {
  return category.used >= 100;
}

/**
Categories with the ones at their limit first, then the fullest.
*/
export function byAttention(categories: readonly BudgetCategory[]): readonly BudgetCategory[] {
  return categories.toSorted(
    (a, b) => Number(isOverLimit(b)) - Number(isOverLimit(a)) || b.used - a.used,
  );
}

/**
How much of a category is used, in words. Never an amount.
*/
export function usedWords(category: BudgetCategory): string {
  return isOverLimit(category) ? 'Limit reached' : `${category.used}% used`;
}

/**
How far past the month a category can be and still count as on pace, in percent.
*/
const ROOM = 10;

/**
How a category is going against how much of the month has gone.
*/
export function paceWords(category: BudgetCategory, monthGone: number): string {
  if (isOverLimit(category)) return 'Nothing left this month';
  if (category.used > monthGone + ROOM) return 'Going fast';
  return category.used > monthGone ? 'On pace' : 'Room left';
}
