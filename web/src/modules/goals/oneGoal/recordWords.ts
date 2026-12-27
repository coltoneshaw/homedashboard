import type { GoalMark } from '@/lib/wire';
import { isoWeekOf, monthName } from '@/lib/dates';
import { nounFor } from './goalFacts';

/**
What a window is called in a box and in a list: its week of the year for a week, the month's name for a month, else the dates.
*/
export function nameOf(mark: GoalMark, noun: string): string {
  if (noun === 'week') return `Week ${String(isoWeekOf(mark.from))}`;
  if (noun === 'month') return monthName(mark.from);
  return mark.label;
}

/**
Names in a line: "a", "a and b", "a, b and c".
*/
function listed(names: readonly string[]): string {
  return names.length < 2
    ? names.join('')
    : `${names.slice(0, -1).join(', ')} and ${names.at(-1) ?? ''}`;
}

/**
Which windows were missed, in a line: "Missed week 41 and week 46", "Missed October and November".
*/
export function missedWords(marks: readonly GoalMark[], noun: string): string {
  const missed = marks.filter((mark) => mark.outcome === 'missed');
  if (missed.length === 0) return `No ${noun} missed`;
  const names = missed.map((mark) => {
    const name = nameOf(mark, noun);
    return noun === 'week' ? name.toLowerCase() : name;
  });
  return `Missed ${listed(names)}`;
}

/**
How many windows were hit, beside the big number: a skipped window is not counted, and is named after.
*/
export function hitWords(marks: readonly GoalMark[], noun: string): { hit: number; words: string } {
  const hit = marks.filter((mark) => mark.outcome === 'hit' || mark.outcome === 'caught_up').length;
  const skipped = marks.filter((mark) => mark.outcome === 'skipped').length;
  const counted = marks.length - skipped;
  const words = `of ${String(counted)} ${nounFor(counted, `${noun}s`)} hit`;
  return { hit, words: skipped > 0 ? `${words}, ${String(skipped)} skipped` : words };
}
