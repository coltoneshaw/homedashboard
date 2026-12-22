import { addDays, weekdayOf } from '@/lib/dates';
import type { MoneyBudget, MoneyCategory } from '@/lib/wire';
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

const WEEKDAYS = [
  'Mondays',
  'Tuesdays',
  'Wednesdays',
  'Thursdays',
  'Fridays',
  'Saturdays',
  'Sundays',
];
const SHORT = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

function dayOfMonth(budget: Pick<MoneyBudget, 'month'>, day: number): string {
  return addDays(budget.month, day - 1);
}

/**
"Sun 6" for a day of the month.
*/
function dayWords(budget: Pick<MoneyBudget, 'month'>, day: number): string {
  return `${SHORT[weekdayOf(dayOfMonth(budget, day)) - 1]} ${day}`;
}

/**
The weekday that has cost the most so far this month, as "Sundays".
*/
export function dearestWeekday(budget: MoneyBudget): string | undefined {
  const totals = Array.from({ length: 7 }, () => 0);
  for (const each of budget.spending) {
    const index = weekdayOf(dayOfMonth(budget, each.day)) - 1;
    totals[index] = (totals[index] ?? 0) + each.percent;
  }
  const top = Math.max(...totals);
  return top === 0 ? undefined : WEEKDAYS[totals.indexOf(top)];
}

/**
How the last seven days compare with the seven before, once there are fourteen.
*/
export function againstLastWeek(budget: MoneyBudget): string | undefined {
  if (budget.day < 14) return undefined;
  const sum = (from: number, to: number) =>
    budget.spending
      .filter((each) => each.day > from && each.day <= to)
      .reduce((total, each) => total + each.percent, 0);
  const now = sum(budget.day - 7, budget.day);
  const before = sum(budget.day - 14, budget.day - 7);
  if (now === before) return 'Same as last week';
  return now < before ? 'Quieter than last week' : 'Busier than last week';
}

/**
The busiest day so far, as "Sun 6".
*/
export function biggestDay(budget: MoneyBudget): string | undefined {
  const top = budget.spending.find((each) => each.percent === 100);
  return top ? dayWords(budget, top.day) : undefined;
}

/**
Days at the top of the shade scale, in the days given.
*/
export function bigDayCount(budget: MoneyBudget, from: number): number {
  return budget.spending.filter((each) => each.day >= from && each.level === 4).length;
}
