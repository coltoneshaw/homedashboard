import { countOf } from '@/lib/words';
import { dayOf, daysBetween, monthDay, weekdayName } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { Redemption } from '@/lib/wire';

/**
"1 star", "6 stars".
*/
export function starsWords(count: number): string {
  return countOf(count, 'star');
}

/**
When something the server sent happened, said from today: "today",
"yesterday", "Friday", "2 weeks ago", "November 3".
*/
export function agoWords(instant: string, today: Day, timezone: string): string {
  const day = dayOf(instant, timezone);
  const ago = daysBetween(day, today);
  if (ago <= 0) return 'today';
  if (ago === 1) return 'yesterday';
  if (ago < 7) return weekdayName(day);
  if (ago < 14) return 'last week';
  if (ago < 35) return `${String(Math.floor(ago / 7))} weeks ago`;
  return monthDay(day);
}

/**
Who a choice is for, in words after its name: ", by Fi" when Fi chose it,
", for Fi, by Alex" when a parent chose it for her, nothing when nobody the
family knows is named. The server names whoever made the choice, so a kid's
own choice names her twice and reads as hers.
*/
export function byWords(
  last: Pick<Redemption, 'personId' | 'doneById'>,
  people: readonly { id: number; name: string }[],
): string {
  const nameOf = (id: number | undefined) => people.find((person) => person.id === id)?.name;
  const chooser = nameOf(last.personId);
  if (chooser === undefined) return '';
  const doer = last.doneById === last.personId ? undefined : nameOf(last.doneById);
  return doer === undefined ? `, by ${chooser}` : `, for ${chooser}, by ${doer}`;
}

/**
Whether to offer Undo on a choice: when the server says this reader, on this
screen, may take it back, and until the time it gave, by the server's clock.
The server is still the judge; a late tap is refused in its words.
*/
export function isUndoable(last: Redemption, at: number): boolean {
  return last.canUndo && (!last.undoUntil || at < Date.parse(last.undoUntil));
}

/**
How far to turn the wheel from `from` so the prize at `index` of `count` comes
to rest under the pointer at the top, after three whole turns.
*/
export function turnTo(from: number, index: number, count: number): number {
  const slice = 360 / count;
  const center = (index + 0.5) * slice;
  const whole = Math.ceil(from / 360) * 360;
  return whole + 3 * 360 + ((360 - center) % 360);
}
