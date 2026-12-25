import type { FitnessNextLift, FitnessPerson } from '@/lib/wire';
import { addDays, WEEKDAYS, weekdayOf, weekdayShortDay } from '@/lib/dates';
import { heardUnit } from './fitnessSettings';
import type { WeightUnit } from './fitnessSettings';
import { tenthsText } from './fitnessWords';

/**
A session the plan still asks for: its day and kind.
*/
export interface Session {
  day: string;
  kind: 'run' | 'lift';
}

const isKind = (kind: string): kind is Session['kind'] => kind === 'run' || kind === 'lift';

/**
The next sessions the plan asks for, from today on, soonest first: what is
planned this week and not yet done, then next week's plan. Days gone by are
not asked again.
*/
export function nextSessions(person: FitnessPerson, count: number): readonly Session[] {
  const today = person.days.findIndex((day) => day.isToday);
  const sessions: Session[] = [];
  if (today !== -1) {
    for (const day of person.days.slice(today)) {
      for (const kind of day.planned) {
        if (isKind(kind) && day.workouts.every((workout) => workout.kind !== kind)) {
          sessions.push({ day: day.day, kind });
        }
      }
    }
  }
  const monday = person.days[0]?.day;
  if (monday !== undefined) {
    const nextWeek = person.plan
      .toSorted((a, b) => a.weekday - b.weekday)
      .map((entry) => ({ day: addDays(monday, 7 + entry.weekday - 1), kind: entry.kind }));
    sessions.push(...nextWeek);
  }
  return sessions.slice(0, count);
}

/**
When a session is, said from today: "Today", "Tomorrow", "Thu", or past this
week "Mon, Dec 28".
*/
export function whenText(day: string, today: string): string {
  if (day === today) return 'Today';
  if (day === addDays(today, 1)) return 'Tomorrow';
  const sunday = addDays(today, 7 - weekdayOf(today));
  return day <= sunday ? (WEEKDAYS.short[weekdayOf(day) - 1] ?? '') : weekdayShortDay(day);
}

/**
A lift's sets: "5 x 5", or "3 x 60 s" for a timed move.
*/
export function setsText(lift: FitnessNextLift): string {
  const each = lift.seconds === undefined ? String(lift.reps ?? 0) : `${String(lift.seconds)} s`;
  return `${String(lift.sets)} x ${each}`;
}

/**
A weight in a table cell: "245", or "Body" for body weight.
*/
export function weightText(tenths: number): string {
  return tenths === 0 ? 'Body' : tenthsText(tenths);
}

/**
The server's step when its next weight is above the last: "+5". Nothing when
it is the same weight again or there is no last.
*/
export function stepText(lift: FitnessNextLift): string {
  const last = lift.lastTenths;
  return last === undefined || lift.tenths <= last ? '' : `+${tenthsText(lift.stepTenths)}`;
}

/**
What a screen reader hears for a weight cell: "last 245 pounds", "next body
weight".
*/
export function heardWeight(
  which: 'last' | 'next',
  tenths: number | undefined,
  unit: WeightUnit,
): string {
  if (tenths === undefined) return `${which}: new`;
  return tenths === 0
    ? `${which} body weight`
    : `${which} ${tenthsText(tenths)} ${heardUnit[unit]}`;
}
