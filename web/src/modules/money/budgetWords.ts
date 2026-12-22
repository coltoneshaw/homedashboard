import type { MoneyCategory } from '@/lib/wire';
import { formatCents } from './amounts';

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
The words on a tick of the budget axis, where 0, 50 and 100 are none, half and
all of the budget. Dollars for a reader sent amounts, shares for one sent none,
and shares too while the wall hides its numbers.
*/
export function axisWords(
  percent: number,
  limitCents: number | undefined,
  isHidden: boolean,
): string {
  return limitCents === undefined || isHidden
    ? `${percent}%`
    : formatCents((limitCents * percent) / 100);
}
