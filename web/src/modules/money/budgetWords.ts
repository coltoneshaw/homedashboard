import type { MoneyCategory } from '@/lib/wire';

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const MONTH_NAMES = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
];

function monthIndex(month: string): number {
  return Number(month.slice(5, 7)) - 1;
}

/**
A month the API wrote as its first day, in three letters: "Dec".
*/
export function monthShort(month: string): string {
  return MONTHS[monthIndex(month)] ?? '';
}

/**
A month the API wrote as its first day, in full: "December".
*/
export function monthName(month: string): string {
  return MONTH_NAMES[monthIndex(month)] ?? '';
}

/**
Whether a category has used all of its limit.
*/
export function isOverLimit(category: Pick<MoneyCategory, 'percent'>): boolean {
  return category.percent >= 100;
}

/**
The limits of a budget with the ones that are reached first, then the fullest.
*/
export function byAttention(categories: readonly MoneyCategory[]): readonly MoneyCategory[] {
  return categories
    .filter((category) => category.kind === 'limit')
    .toSorted((a, b) => Number(isOverLimit(b)) - Number(isOverLimit(a)) || b.percent - a.percent);
}

/**
How much of a category is used, in words. Never an amount.
*/
export function usedWords(category: Pick<MoneyCategory, 'percent'>): string {
  return isOverLimit(category) ? 'Limit reached' : `${category.percent}% used`;
}

/**
How far past the month a category can be and still count as on pace, in percent.
*/
const ROOM = 10;

/**
How a category is going against how much of the month has gone.
*/
export function paceWords(category: Pick<MoneyCategory, 'percent'>, monthGone: number): string {
  if (isOverLimit(category)) return 'Nothing left this month';
  if (category.percent > monthGone + ROOM) return 'Going fast';
  return category.percent > monthGone ? 'On pace' : 'Room left';
}
