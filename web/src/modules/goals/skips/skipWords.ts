import { shortDay } from '@/lib/dates';
import type { GoalSkip } from '@/lib/wire';

/**
A run of days as a skip says it: "Dec 21 to 27", or "Dec 28 to Jan 3" across a month.
*/
export function skipSpan(from: string, to: string): string {
  if (from === to) return shortDay(from);
  const isOneMonth = from.slice(0, 7) === to.slice(0, 7);
  return `${shortDay(from)} to ${isOneMonth ? shortDay(to).split(' ', 2).at(-1) : shortDay(to)}`;
}

/**
One skip as a line. One that is over reads "Skipped Dec 21 to 27". One still running reads in the
present: "Skipping today", "Skipping this week"; a later one names its days: "Skipping Dec 28 to Jan 3".
A gap Goals left reads "Paused Dec 21 to 27".
*/
export function skipLine(skip: GoalSkip, today: string, noun: string): string {
  const span = skipSpan(skip.fromOn, skip.toOn);
  if (skip.kind === 'paused') return `Paused ${span}`;
  if (skip.toOn < today) return `Skipped ${span}`;
  if (skip.fromOn > today) return `Skipping ${span}`;
  return skip.fromOn === skip.toOn ? 'Skipping today' : `Skipping this ${noun}`;
}

/**
What the button that skips this window says: "Skip today", "Skip this week".
*/
export function skipWords(noun: string): string {
  return noun === 'day' ? 'Skip today' : `Skip this ${noun}`;
}
