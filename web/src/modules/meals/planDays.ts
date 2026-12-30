import { countOf } from '@/lib/words';
import type { Day } from '@/lib/dates';
import { daysBetween, shortDay, weekdayName, weekdayShort, weekdayShortDay } from '@/lib/dates';
import type { FamilyPerson } from '@/shared/board';
import type { MealPlanDay } from '@/lib/wire';

/**
"45 minutes", "1 hour 30 minutes". Nothing for a day with no time.
*/
export function minutesWords(minutes: number | undefined): string | undefined {
  if (minutes === undefined || minutes <= 0) return;
  if (minutes < 60) return countOf(minutes, 'minute');
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  const hourWords = countOf(hours, 'hour');
  return rest === 0 ? hourWords : `${hourWords} ${rest} minutes`;
}

/**
A planned day as the dinner marks and cards take it. Nothing is made up: a day
with no cook or time has no such mark, and prep and what to buy come as the
server sent them.
*/
export function dinnerOf(day: MealPlanDay, people: readonly FamilyPerson[]) {
  const cook = people.find((person) => person.id === day.cookPersonId);
  const minutes = minutesWords(day.totalMin);
  const note = day.note ?? minutes;
  const { count, firstName } = day.toBuy;
  return {
    title: day.title ?? '',
    ...(note && { note }),
    ...(day.photoUrl && { photo: day.photoUrl }),
    ...(cook && { cook: { name: cook.name, color: cook.color } }),
    ...(day.serveTime && { serveTime: day.serveTime }),
    prep: day.prep.map((step) => ({
      id: step.id,
      note: step.text,
      ...(step.personId !== undefined && { personId: step.personId }),
      ...(step.atTime && { atTime: step.atTime }),
      isDone: step.doneAt !== undefined,
      // canTick is for ticking an open step, canUntick for taking a ticked one back: a step
      // the reader may not change either way is drawn locked.
      ...(!(step.doneAt === undefined ? step.canTick : step.canUntick) && { isLocked: true }),
    })),
    ...(count > 0 && { toBuy: { count, ...(firstName && { firstName }) } }),
  };
}

/**
"Tue", or "Tonight" for today.
*/
export function dayWords(date: Day, today: Day): string {
  return date === today ? 'Tonight' : (weekdayShortDay(date).split(',', 1)[0] ?? '');
}

/**
"Tuesday", spoken for the sheet's corner.
*/
export function whenWords(date: Day, today: Day): string {
  return date === today ? 'Tonight' : weekdayName(date);
}

/**
How the tile names a night that is not tonight: its weekday within the week
ahead, its date further off. Tonight, nothing.
*/
export function nightOf(day: string, today: string): string | undefined {
  if (day === today) return undefined;
  const ahead = daysBetween(today, day);
  return ahead > 0 && ahead < 7 ? weekdayShort(day) : shortDay(day);
}
