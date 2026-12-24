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
One skip as a line: "Skipped Dec 21 to 27", or "Paused Dec 21 to 27" for a gap Goals left.
*/
export function skipLine(skip: GoalSkip): string {
  return `${skip.kind === 'paused' ? 'Paused' : 'Skipped'} ${skipSpan(skip.fromOn, skip.toOn)}`;
}
