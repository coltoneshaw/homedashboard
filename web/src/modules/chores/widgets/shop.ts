import { dayOf, daysBetween, monthDay, weekdayName } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { Redemption } from '@/lib/wire';

/**
"1 star", "6 stars".
*/
export function starsWords(count: number): string {
  return `${String(count)} ${count === 1 ? 'star' : 'stars'}`;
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
How long after a choice the person who made it may still take it back. The
server decides; this only says when to stop offering.
*/
export const UNDO_MS = 5 * 60 * 1000;

/**
Whether to offer Undo on a choice: a buy not given back, while the server
would still take it back from the one who chose (five minutes by its clock),
or any time for a parent. The server decides; a refusal is shown in its words.
*/
export function isUndoable(last: Redemption, at: number, isParent: boolean): boolean {
  return (
    last.kind === 'buy' && !last.isRefunded && (isParent || at - Date.parse(last.at) < UNDO_MS)
  );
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
