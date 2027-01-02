import type { PeopleDate, PeopleNextDate, PeopleProject } from '@/lib/wire';
import { daysBetween, weekdayShortDay } from '@/lib/dates';
import type { Day } from '@/lib/dates';

/**
The month names, in order, for the date fields and the short day.
*/
export const MONTH_NAMES = [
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
] as const;

type Kind = PeopleDate['kind'];

/**
What a date is called: Birthday, Anniversary, or the words typed for Other.
*/
export function kindWords(date: { kind: Kind; label?: string }): string {
  if (date.kind === 'other') return date.label ?? 'Other';
  return date.kind === 'birthday' ? 'Birthday' : 'Anniversary';
}

/**
How far off a date is: Today, Tomorrow, In 12 days.
*/
export function awayWords(daysAway: number): string {
  if (daysAway === 0) return 'Today';
  if (daysAway === 1) return 'Tomorrow';
  return `In ${String(daysAway)} days`;
}

/**
"Turns 77" or "15 years", only when the year is known.
*/
export function ageWords(kind: Kind, years: number | undefined): string | undefined {
  if (years === undefined) return undefined;
  if (kind === 'birthday') return `Turns ${String(years)}`;
  return years === 1 ? '1 year' : `${String(years)} years`;
}

/**
A month and day: "Jan 2", or "January 2, 1950" with the year when it is known and `isLong`.
*/
export function dayWords(
  date: { month: number; day: number; year?: number },
  isLong = false,
): string {
  const month = MONTH_NAMES[date.month - 1] ?? '';
  if (!isLong) return `${month.slice(0, 3)} ${String(date.day)}`;
  return `${month} ${String(date.day)}${date.year === undefined ? '' : `, ${String(date.year)}`}`;
}

/**
The line under a person's name on a card: "Birthday · Jan 2 · Turns 77".
*/
export function nextLine(next: PeopleNextDate): string {
  const [, month = '1', day = '1'] = next.date.split('-', 3);
  return [
    kindWords(next),
    dayWords({ month: Number(month), day: Number(day) }),
    ageWords(next.kind, next.years),
  ]
    .filter((part) => part !== undefined)
    .join(' · ');
}

/**
The strong line on a card: "Birthday in 3 days, turns 77", "Birthday tomorrow", "Today".
*/
export function glanceWords(next: PeopleNextDate): string {
  const kind = kindWords(next);
  let when = `${kind} in ${String(next.daysAway)} days`;
  if (next.kind === 'other') {
    const far =
      next.daysAway > 1
        ? `${String(next.daysAway)} days away`
        : awayWords(next.daysAway).toLowerCase();
    when = `${kind}: ${far}`;
  } else if (next.daysAway === 0) when = 'Today';
  else if (next.daysAway === 1) when = `${kind} tomorrow`;
  const age = ageWords(next.kind, next.years)?.toLowerCase();
  return age === undefined ? when : `${when}, ${age}`;
}

/**
The small date under the strong line: "Jan 3".
*/
export function dateWords(next: PeopleNextDate): string {
  const [, month = '1', day = '1'] = next.date.split('-', 3);
  return dayWords({ month: Number(month), day: Number(day) });
}

const isLeap = (year: number) => (year % 4 === 0 && year % 100 !== 0) || year % 400 === 0;

/**
Where one saved date next falls from today: the day, how far off, and the
years it makes when the year is known. Feb 29 shows on Feb 28 in other years,
as the server does.
*/
export function comingOf(date: PeopleDate, today: Day): { daysAway: number; years?: number } {
  const thisYear = Number(today.slice(0, 4));
  const on = (year: number): Day => {
    const day = date.month === 2 && date.day === 29 && !isLeap(year) ? 28 : date.day;
    return `${String(year)}-${String(date.month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
  };
  let year = thisYear;
  if (daysBetween(today, on(year)) < 0) year += 1;
  return {
    daysAway: daysBetween(today, on(year)),
    ...(date.year !== undefined && { years: year - date.year }),
  };
}

/**
How far off one date is and what it makes, in small words: "in 3 days, turns 77".
*/
export function comingWords(daysAway: number, age: string | undefined): string {
  const away = awayWords(daysAway).toLowerCase();
  return age === undefined ? away : `${away}, ${age.toLowerCase()}`;
}

/**
How long ago a day was: "today", "yesterday", "3 days ago", "5 weeks ago".
*/
export function agoWords(day: Day, today: Day): string {
  const days = daysBetween(day, today);
  if (days <= 0) return 'today';
  if (days === 1) return 'yesterday';
  if (days < 14) return `${String(days)} days ago`;
  return `${String(Math.floor(days / 7))} weeks ago`;
}

/**
How often they mean to keep in touch: "Every week." or "Every 4 weeks.".
*/
export function rhythmWords(everyWeeks: number): string {
  return everyWeeks === 1 ? 'Every week.' : `Every ${String(everyWeeks)} weeks.`;
}

/**
A project's words: "Supper club · Sat, Jan 9", and "· Came" once it is over.
*/
export function projectWords(project: PeopleProject): string {
  return [
    project.name,
    project.day === undefined ? undefined : weekdayShortDay(project.day),
    project.isOver ? 'Came' : undefined,
  ]
    .filter((part) => part !== undefined)
    .join(' · ');
}

/**
An allergy in words: "nuts" reads "No nuts"; one already written "No nuts" is not doubled.
*/
export function allergyWords(allergies: string): string {
  return /^no\b/i.test(allergies) ? allergies : `No ${allergies}`;
}
