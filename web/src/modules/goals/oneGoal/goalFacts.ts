import { shortDay } from '@/lib/dates';
import { formatQuantity } from '@/lib/quantity';
import type { Day } from '@/lib/dates';
import type { GoalDetail, GoalTrack } from '@/lib/wire';

/**
The number a one-goal tile shows: the reader's own when the goal is tracked by each, else the first.
*/
export function trackOf(
  goal: Pick<GoalDetail, 'tracks'>,
  personId?: number,
): GoalTrack | undefined {
  return goal.tracks.find((track) => track.personId === personId) ?? goal.tracks[0];
}

const windowNouns: Partial<Record<string, string>> = {
  day: 'day',
  week: 'week',
  month: 'month',
  quarter: 'quarter',
  year: 'year',
};

/**
What one window of the goal is called: "week", "month". Goals with no fixed window say "window".
*/
export function windowNoun(goal: Pick<GoalDetail, 'period' | 'rhythm'>): string {
  const by = goal.period ?? goal.rhythm;
  return (by === undefined ? undefined : windowNouns[by]) ?? 'window';
}

/**
A count with its noun, the noun made singular for one: `counted(1, 'runs')` is "1 run".
*/
export function counted(count: number, noun: string): string {
  return `${String(count)} ${nounFor(count, noun)}`;
}

/**
The noun alone, singular for one: "run" for 1, "runs" for 2.
*/
export function nounFor(count: number, noun: string): string {
  return count === 1 && noun.endsWith('s') ? noun.slice(0, -1) : noun;
}

/**
A number of the goal's own unit: 12 for 12000 milli, to the places the unit shows.
*/
export function inUnits(milli: number, decimals: number): string {
  const text = formatQuantity(milli, decimals);
  // Whole thousandths say no trailing zeros: 3.2, not 3.20.
  return text.includes('.') ? text.replace(/\.?0+$/, '') : text;
}

/**
A run of days the way it is said aloud: "Dec 14 to 20", or "Nov 30 to Dec 6" across a month.
*/
export function spanWords(from: Day, to: Day): string {
  const end = from.slice(0, 7) === to.slice(0, 7) ? String(Number(to.slice(8))) : shortDay(to);
  return `${shortDay(from)} to ${end}`;
}

/**
Whose the goal is, in words: the owners by name, or the whole family.
*/
export function whoseWords(
  goal: Pick<GoalDetail, 'ownerIds' | 'audience'>,
  people: readonly { id: number; name: string }[],
): string {
  const names = people
    .filter((person) => goal.ownerIds.includes(person.id))
    .map((person) => person.name);
  return goal.audience === 'household' || names.length === 0
    ? 'For the whole family'
    : `For ${names.join(' and ')}`;
}
