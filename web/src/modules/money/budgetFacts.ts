import { addDays, weekdayOf } from '@/lib/dates';
import type { MoneyBudget, MoneyCategory, MoneyFlow } from '@/lib/wire';
import { byAttention } from './budgetWords';

/**
The numbers the Money tiles work out in the browser from what the server
sends. Nothing here is a guess: each is a sum or a ratio of the answer.
*/

/**
Days still to come this month, today not among them.
*/
export function daysToGo(budget: Pick<MoneyBudget, 'day' | 'days'>): number {
  return Math.max(0, budget.days - budget.day);
}

/**
What the whole budget spent and had to spend, in cents, when the reader is a parent.
*/
export function totalCents(budget: MoneyBudget): { spent: number; limit: number } | undefined {
  const spent = budget.total?.amounts?.spentCents;
  const limit = budget.total?.amounts?.limitCents;
  return spent === undefined || limit === undefined ? undefined : { spent, limit };
}

/**
How a limit is doing, in words, against how much of the month has gone.
*/
export function categoryWords(percent: number, gone: number): string {
  if (percent >= 100) return 'Over the limit';
  if (percent >= 85) return 'Going fast';
  return percent < gone - 20 ? 'Room to spare' : 'On track';
}

/**
How many limits are over, close (85 to under 100) and on track.
*/
export function limitCounts(categories: readonly MoneyCategory[]): {
  over: number;
  close: number;
  onTrack: number;
} {
  const limits = byAttention(categories);
  const over = limits.filter((category) => category.percent >= 100).length;
  const close = limits.filter(
    (category) => category.percent >= 85 && category.percent < 100,
  ).length;
  return { over, close, onTrack: limits.length - over - close };
}

/**
Where the month ends if spending goes on at the pace so far, as a share of the budget.
*/
export function projectedPercent(used: number, gone: number): number | undefined {
  return gone > 0 ? Math.round((used / gone) * 100) : undefined;
}

/**
The share of the budget used at the end of each day so far. The server sends
each day as a share of the busiest day; scaled so the last point is exactly
what is used now, they are the running total.
*/
export function climb(budget: MoneyBudget): { day: number; spent: number; pace: number }[] {
  const used = budget.total?.percent ?? 0;
  const days = budget.spending.toSorted((a, b) => a.day - b.day);
  const all = days.reduce((sum, each) => sum + each.percent, 0);
  if (all === 0) return [];
  let running = 0;
  return days.map((each) => {
    running += each.percent;
    return {
      day: each.day,
      spent: Math.round((running / all) * used),
      pace: Math.round((each.day / budget.days) * 100),
    };
  });
}

function dayOfMonth(budget: Pick<MoneyBudget, 'month'>, day: number): string {
  return addDays(budget.month, day - 1);
}

/**
The day of the month this week's Monday falls on. Below 1 is in the month
before.
*/
export function weekStartOf(budget: Pick<MoneyBudget, 'month' | 'day'>): number {
  return budget.day + 1 - weekdayOf(dayOfMonth(budget, budget.day));
}

/**
Days at the top of the shade scale, in the days given.
*/
export function bigDayCount(budget: MoneyBudget, from: number): number {
  return budget.spending.filter((each) => each.day >= from && each.level === 4).length;
}

const NUMBER_WORDS = [
  'no',
  'one',
  'two',
  'three',
  'four',
  'five',
  'six',
  'seven',
  'eight',
  'nine',
  'ten',
];

function numberWord(n: number): string {
  return NUMBER_WORDS[n] ?? String(n);
}

/**
The line that heads the limits: which are over or going fast, and that the
rest are on track. It says it in one sentence so the bars only back it up.
*/
export function limitsSentence(categories: readonly MoneyCategory[]): string {
  const limits = byAttention(categories);
  const { over, close, onTrack } = limitCounts(categories);
  const flagged = over + close;
  const first = limits[0];
  if (first === undefined) return '';
  if (flagged === 0) {
    return limits.length === 1
      ? `${first.name} is on track.`
      : `All ${numberWord(limits.length)} are on track.`;
  }
  const rest =
    onTrack === 0
      ? ''
      : ` The other ${numberWord(onTrack)} ${onTrack === 1 ? 'is' : 'are'} on track.`;
  if (flagged === 1)
    return `${first.name} is ${over === 1 ? 'over its limit' : 'going fast'}.${rest}`;
  let word = 'going fast';
  if (over > 0) word = close > 0 ? 'over or going fast' : 'over';
  return `${capital(numberWord(flagged))} limits are ${word}.${rest}`;
}

function capital(word: string): string {
  return word.charAt(0).toUpperCase() + word.slice(1);
}

/**
The line that heads where the money went: the biggest share in words.
*/
export function wentSentence(went: MoneyBudget['went']): string {
  const top = went[0];
  return top === undefined ? '' : `${top.name} took the most: ${top.percent}% of what was spent.`;
}

/**
Whether nothing has come in this month: a parent's own amount says so; for
anyone else it is the top of the scale, which the server gives only to money
out with nothing in, so a share of 999 is never drawn as a number.
*/
export function isNothingIn(flow: MoneyFlow): boolean {
  return flow.inCents === undefined
    ? (flow.inOutPercent ?? 0) >= 999
    : flow.inCents === 0 && (flow.outCents ?? 0) > 0;
}
