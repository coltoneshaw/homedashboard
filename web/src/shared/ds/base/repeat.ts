import {
  addDays,
  fullDay,
  shortDay,
  weekOf,
  weekdayName,
  weekdayOf,
  weekdayShort,
} from '@/lib/dates';
import type { Day } from '@/lib/dates';

/**
How often something comes back, in the shape the server keeps it (wire.Repeat). A chore, a to-do
and an event share it; null is once.
*/
export interface Repeat {
  every: RepeatEvery;
  /**
  1 to 99: every 2 weeks is week with 2.
  */
  interval: number;
  /**
  A week's days as bits, Monday 1, Tuesday 2, Wednesday 4 ... Sunday 64. None on a chore or a
  to-do: any day that week.
  */
  weekdays?: number;
  /**
  A month's date, 1 to 31.
  */
  monthDay?: number;
  /**
  A month's first to fourth (1 to 4) or last (-1) `weekday`, Monday 1 to Sunday 7. Neither this
  nor `monthDay` on a chore or a to-do: any day that month.
  */
  nth?: Nth;
  weekday?: number;
  /**
  The last day it may come, YYYY-MM-DD.
  */
  endsOn?: Day;
  /**
  How many times it comes, 2 to 730.
  */
  count?: number;
}

/**
The unit a rule counts in.
*/
export type RepeatEvery = 'day' | 'week' | 'month' | 'year';

/**
Which of its weekday in a month: first to fourth, or the last.
*/
export type Nth = 1 | 2 | 3 | 4 | -1;

/**
The Monday to Friday bits.
*/
export const WORKWEEK = 31;

const NTH_WORDS: Record<Nth, string> = {
  1: 'first',
  2: 'second',
  3: 'third',
  4: 'fourth',
  [-1]: 'last',
};

/**
The bit of a weekday, Monday 1 to Sunday 7.
*/
export function bitOf(weekday: number): number {
  return 1 << (weekday - 1);
}

/**
The weekdays a mask holds, Monday 1 to Sunday 7, in order.
*/
export function weekdaysIn(mask: number): readonly number[] {
  return [1, 2, 3, 4, 5, 6, 7].filter((weekday) => (mask & bitOf(weekday)) !== 0);
}

/**
A weekday's name, Monday 1 to Sunday 7: "Monday", or "Mon" when short.
*/
export function nameOf(weekday: number, isShort = false): string {
  const day = weekOf('2027-01-04')[weekday - 1] ?? '2027-01-04';
  return isShort ? weekdayShort(day) : weekdayName(day);
}

/**
Which of its weekday a day is in its month: 1 to 4, or 5 for a fifth.
*/
export function nthOf(start: Day): number {
  return Math.ceil(Number(start.slice(8, 10)) / 7);
}

/**
True when no later day in the month has the same weekday: the last Monday.
*/
export function isLastOf(start: Day): boolean {
  return addDays(start, 7).slice(5, 7) !== start.slice(5, 7);
}

function dateOf(start: Day): number {
  return Number(start.slice(8, 10));
}

function cap(words: string): string {
  return `${words.charAt(0).toUpperCase()}${words.slice(1)}`;
}

function ordinalWeekday(nth: Nth, weekday: number): string {
  return `the ${NTH_WORDS[nth]} ${nameOf(weekday)}`;
}

/**
What the month choices may be for a start day: its date, its nth weekday, the last such weekday
when it is one (both when the fourth is also the last), and any day for a chore or a to-do.
*/
export type MonthBy = 'date' | 'nth' | 'last' | 'any';

/**
The month choices a start day offers, with their words: "Day 28", "The fourth Monday".
*/
export function monthChoices(
  start: Day,
  isAnyDay: boolean,
): readonly { by: MonthBy; label: string }[] {
  const weekday = weekdayOf(start);
  const nth = nthOf(start);
  return [
    { by: 'date' as const, label: `Day ${String(dateOf(start))}` },
    ...(nth <= 4 ? [{ by: 'nth' as const, label: cap(ordinalWeekday(nth as Nth, weekday)) }] : []),
    ...(isLastOf(start) ? [{ by: 'last' as const, label: cap(ordinalWeekday(-1, weekday)) }] : []),
    ...(isAnyDay ? [{ by: 'any' as const, label: 'Any day' }] : []),
  ];
}

/**
How a month rule falls: by date, by nth or last weekday, or any day.
*/
export function monthByOf(rule: Repeat): MonthBy {
  if (rule.monthDay !== undefined) return 'date';
  if (rule.nth === -1) return 'last';
  if (rule.nth !== undefined) return 'nth';
  return 'any';
}

/**
The month part of a rule for a way of falling, read from the start day.
*/
export function monthPart(by: MonthBy, start: Day): Pick<Repeat, 'monthDay' | 'nth' | 'weekday'> {
  const weekday = weekdayOf(start);
  switch (by) {
    case 'date': {
      return { monthDay: dateOf(start) };
    }
    case 'nth': {
      return { nth: Math.min(nthOf(start), 4) as Nth, weekday };
    }
    case 'last': {
      return { nth: -1, weekday };
    }
    case 'any': {
      return {};
    }
  }
}

function plural(count: number, unit: string): string {
  return count === 1 ? `Every ${unit}` : `Every ${String(count)} ${unit}s`;
}

function endWords(rule: Repeat): string {
  if (rule.endsOn !== undefined) return `, until ${fullDay(rule.endsOn)}`;
  if (rule.count !== undefined) return `, ${String(rule.count)} times`;
  return '';
}

function weekWords(rule: Repeat, start: Day, isAnyDay: boolean): string {
  const head = plural(rule.interval, 'week');
  const mask = rule.weekdays ?? 0;
  if (mask === 0) {
    return isAnyDay ? `${head}, any day` : `${head} on ${nameOf(weekdayOf(start))}`;
  }
  if (mask === WORKWEEK && rule.interval === 1) return 'Every weekday';
  if (mask === 127) return `${head} on every day`;
  const days = weekdaysIn(mask);
  return days.length === 1
    ? `${head} on ${nameOf(days[0] ?? 1)}`
    : `${head} on ${days.map((weekday) => nameOf(weekday, true)).join(', ')}`;
}

function monthWords(rule: Repeat, start: Day, isAnyDay: boolean): string {
  const head = plural(rule.interval, 'month');
  if (rule.monthDay !== undefined) return `${head} on day ${String(rule.monthDay)}`;
  if (rule.nth !== undefined) {
    return `${head} on ${ordinalWeekday(rule.nth, rule.weekday ?? weekdayOf(start))}`;
  }
  return isAnyDay ? `${head}, any day` : `${head} on day ${String(dateOf(start))}`;
}

/**
The rule in one line, as it is being picked: "Every 2 weeks on Mon, Thu, 10 times". What is saved
is shown in the server's words (repeatLabel), never these.
*/
export function repeatWords(rule: Repeat | null, start: Day, isAnyDay: boolean): string {
  if (rule === null) return 'Does not repeat';
  let words: string;
  switch (rule.every) {
    case 'day': {
      words = plural(rule.interval, 'day');
      break;
    }
    case 'week': {
      words = weekWords(rule, start, isAnyDay);
      break;
    }
    case 'month': {
      words = monthWords(rule, start, isAnyDay);
      break;
    }
    case 'year': {
      words = `${plural(rule.interval, 'year')} on ${shortDay(start)}`;
      break;
    }
  }
  return words + endWords(rule);
}

/**
A choice in the short list: its id, its words and the rule it sets.
*/
export interface RepeatPreset {
  id: string;
  label: string;
  rule: Repeat | null;
}

/**
The short list read from the start day, like a calendar's. The two "any day" rows are for a chore
or a to-do.
*/
export function repeatPresets(start: Day, isAnyDay: boolean): readonly RepeatPreset[] {
  const weekday = weekdayOf(start);
  const nth = nthOf(start);
  const rows: { id: string; rule: Repeat | null; label?: string }[] = [
    { id: 'once', rule: null },
    { id: 'day', rule: { every: 'day', interval: 1 } },
    { id: 'weekday', rule: { every: 'week', interval: 1, weekdays: WORKWEEK } },
    ...(isAnyDay
      ? [
          {
            id: 'week-any',
            rule: { every: 'week' as const, interval: 1 },
            label: 'Every week (any day)',
          },
        ]
      : []),
    { id: 'week', rule: { every: 'week', interval: 1, weekdays: bitOf(weekday) } },
    ...(isAnyDay
      ? [
          {
            id: 'month-any',
            rule: { every: 'month' as const, interval: 1 },
            label: 'Every month (any day)',
          },
        ]
      : []),
    {
      id: 'month',
      rule: { every: 'month', interval: 1, nth: nth > 4 ? -1 : (nth as Nth), weekday },
    },
    { id: 'year', rule: { every: 'year', interval: 1 } },
  ];
  return rows.map(({ id, rule, label }) => ({
    id,
    rule,
    label: label ?? repeatWords(rule, start, isAnyDay),
  }));
}

const PARTS = [
  'every',
  'interval',
  'weekdays',
  'monthDay',
  'nth',
  'weekday',
  'endsOn',
  'count',
] as const;

/**
Whether two rules are the same rule, part by part.
*/
export function isSameRepeat(a: Repeat | null, b: Repeat | null): boolean {
  return a === null || b === null ? a === b : PARTS.every((part) => a[part] === b[part]);
}

/**
How a rule ends.
*/
export type Ends = 'never' | 'on' | 'after';

/**
How a rule ends, read from it.
*/
export function endsOf(rule: Repeat): Ends {
  if (rule.endsOn !== undefined) return 'on';
  return rule.count === undefined ? 'never' : 'after';
}

/**
What Custom opens on: the rule there is, or every week on the start's weekday.
*/
export function customStart(rule: Repeat | null, start: Day): Repeat {
  return rule ?? { every: 'week', interval: 1, weekdays: bitOf(weekdayOf(start)) };
}

/**
The rule moved to another unit: a week keeps its days or takes the start's (any day on a chore or
a to-do), a month falls on the start's date, and the other unit's parts go. The end stays.
*/
export function withUnit(rule: Repeat, every: RepeatEvery, start: Day, isAnyDay: boolean): Repeat {
  const kept: Repeat = { every, interval: rule.interval };
  if (rule.endsOn !== undefined) kept.endsOn = rule.endsOn;
  if (rule.count !== undefined) kept.count = rule.count;
  if (every === 'week') {
    const mask = rule.every === 'week' ? (rule.weekdays ?? 0) : 0;
    if (mask !== 0) kept.weekdays = mask;
    else if (!isAnyDay) kept.weekdays = bitOf(weekdayOf(start));
    return kept;
  }
  if (every === 'month') {
    return rule.every === 'month'
      ? { ...kept, ...pickMonth(rule) }
      : { ...kept, ...monthPart('date', start) };
  }
  return kept;
}

function pickMonth(rule: Repeat): Pick<Repeat, 'monthDay' | 'nth' | 'weekday'> {
  if (rule.monthDay !== undefined) return { monthDay: rule.monthDay };
  if (rule.nth !== undefined && rule.weekday !== undefined) {
    return { nth: rule.nth, weekday: rule.weekday };
  }
  return {};
}

/**
The rule with a weekday picked or let go. On an event the last day cannot be let go.
*/
export function toggleWeekday(rule: Repeat, weekday: number, isAnyDay: boolean): Repeat {
  const mask = (rule.weekdays ?? 0) ^ bitOf(weekday);
  if (mask === 0 && !isAnyDay) return rule;
  const { weekdays: _dropped, ...rest } = rule;
  return mask === 0 ? rest : { ...rest, weekdays: mask };
}

/**
The rule with its month falling another way.
*/
export function withMonthBy(rule: Repeat, by: MonthBy, start: Day): Repeat {
  const { monthDay: _day, nth: _nth, weekday: _weekday, ...rest } = rule;
  return { ...rest, ...monthPart(by, start) };
}

/**
The rule ending another way: never, on a day, or after so many times.
*/
export function withEnds(rule: Repeat, ends: Ends, endsOn: Day | undefined, count: number): Repeat {
  const { endsOn: _on, count: _count, ...rest } = rule;
  if (ends === 'on' && endsOn !== undefined) return { ...rest, endsOn };
  if (ends === 'after') return { ...rest, count };
  return rest;
}
