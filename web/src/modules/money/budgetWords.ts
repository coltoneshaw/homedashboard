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
Whether a limit has gone over: less than nothing is left. Only this is bad;
a limit used up exactly is what it was for.
*/
export function isOver(category: Pick<MoneyCategory, 'percent'>): boolean {
  return category.percent > 100;
}

/**
Whether a limit is used up exactly: nothing left, and not over.
*/
export function isUsedUp(category: Pick<MoneyCategory, 'percent'>): boolean {
  return category.percent === 100;
}

/**
The limits of a budget, the ones that went over first, then the fullest.
*/
export function byAttention(categories: readonly MoneyCategory[]): readonly MoneyCategory[] {
  return categories
    .filter((category) => category.kind === 'limit')
    .toSorted((a, b) => b.percent - a.percent);
}

/**
How far past the month a limit can be used before it is going fast, in percent.
*/
const ROOM = 10;

/**
What a limit's bar cannot say by itself, in a word or two, or nothing: that
it went over, that it is used up, or that it is going faster than the month.
*/
export function stateWords(
  category: Pick<MoneyCategory, 'percent'>,
  monthGone: number,
): string | undefined {
  if (isOver(category)) return 'Over';
  if (isUsedUp(category)) return 'Used up';
  return category.percent > monthGone + ROOM ? 'Going fast' : undefined;
}

/**
How much of a limit is left, in words. Never an amount.
*/
export function leftWords(percent: number): string {
  if (percent > 100) return 'Over';
  return percent === 100 ? 'Nothing left' : `${100 - percent}% left`;
}

/**
How far along a pot is, in words.
*/
export function potWords(category: Pick<MoneyCategory, 'percent'>): string {
  return category.percent >= 100 ? 'Reached' : `${category.percent}% of the way`;
}

const EVERY: Record<string, string> = {
  once: 'Once',
  daily: 'Every day',
  weekly: 'Every week',
  every_other_week: 'Every other week',
  twice_a_month: 'Twice a month',
  every_4_weeks: 'Every 4 weeks',
  monthly: 'Every month',
  every_other_month: 'Every other month',
  every_3_months: 'Every 3 months',
  every_4_months: 'Every 4 months',
  twice_a_year: 'Twice a year',
  yearly: 'Every year',
  every_other_year: 'Every other year',
  other: 'Now and then',
};

/**
How often a scheduled transaction comes, as a person says it.
*/
export function everyWords(every: string): string {
  return EVERY[every] ?? 'Now and then';
}
