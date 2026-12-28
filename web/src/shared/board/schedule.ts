import { weekdayOf, WEEKDAYS } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { Schedule, ShowWhen, ShownState } from '@/lib/wire';
import type { Placement } from './widget';

/**
A tile of the board, named, for the picker of what shows in its place.
*/
export interface BoardTile {
  id: string;
  name: string;
  schedule?: Schedule;
  showWhen?: ShowWhen;
}

export const DAY_NAMES = WEEKDAYS.short;
const ALL_HOURS = (1 << 24) - 1;

/**
Whether a schedule shows at a moment: today (as the API writes a day) and
the minutes since midnight, both in the household's zone. No schedule is
always on. Hours are bits: bit 0 is 00:00 to 01:00, so 23:59 is bit 23 and
00:00 the next day is bit 0 of that day's mask.
*/
export function isOn(schedule: Schedule | undefined, today: Day, minutes: number): boolean {
  if (!schedule) return true;
  const mask = schedule.hours[weekdayOf(today) - 1] ?? 0;
  const hour = Math.min(23, Math.max(0, Math.floor(minutes / 60)));
  return (mask >> hour) % 2 === 1;
}

function runsOf(mask: number): [number, number][] {
  const runs: [number, number][] = [];
  let from: number | undefined;
  for (let hour = 0; hour <= 24; hour += 1) {
    const isLit = hour < 24 && (mask >> hour) % 2 === 1;
    if (isLit && from === undefined) from = hour;
    if (isLit || from === undefined) {
      continue;
    }

    runs.push([from, hour]);
    from = undefined;
  }
  return runs;
}

/**
The hours a schedule shows today, as [from, to) in hours, for the day strip.
*/
export function hoursOn(schedule: Schedule, today: Day): [number, number][] {
  return runsOf(schedule.hours[weekdayOf(today) - 1] ?? 0);
}

/**
When a tile that is off comes on later today, in plain words: "on at 7 PM".
Nothing when it does not come on again today.
*/
export function nextOnWords(schedule: Schedule, today: Day, minutes: number): string | undefined {
  const next = hoursOn(schedule, today).find(([from]) => from * 60 > minutes);
  return next ? `on at ${hourText(next[0])}` : undefined;
}

function daysWords(days: readonly number[]): string {
  if (days.length === 7) return 'Every day';
  const first = days[0];
  const last = days.at(-1);
  return first !== undefined &&
    last !== undefined &&
    days.length > 2 &&
    last - first + 1 === days.length
    ? `${DAY_NAMES[first]} to ${DAY_NAMES[last]}`
    : days.map((day) => DAY_NAMES[day]).join(', ');
}

/**
An hour on the clock as people read it: 19 is "7 PM", 0 and 24 are "12 AM".
*/
export function hourText(hour: number): string {
  const wrapped = ((hour % 24) + 24) % 24;
  return `${wrapped % 12 === 0 ? 12 : wrapped % 12} ${wrapped < 12 ? 'AM' : 'PM'}`;
}

/**
A schedule in a few words for a tile's badge: "Mon to Fri, 6 AM to 9 AM",
"Every day, 7 PM to 10 PM". Days that keep different hours say "Different hours each day".
*/
export function scheduleWords(schedule: Schedule): string {
  const days: number[] = [];
  for (const [index, mask] of schedule.hours.entries()) {
    if (mask !== 0) days.push(index);
  }
  const first = days[0];
  if (first === undefined) return 'Never';
  const mask = schedule.hours[first] ?? 0;
  if (days.some((day) => schedule.hours[day] !== mask)) return 'Different hours each day';
  const hours =
    mask === ALL_HOURS
      ? 'all day'
      : runsOf(mask)
          .map(([from, to]) => `${hourText(from)} to ${hourText(to)}`)
          .join(' and ');
  return `${daysWords(days)}, ${hours}`;
}

function standInOf(schedule: Schedule | undefined): string | undefined {
  return schedule?.whileOff === 'replace' ? schedule.replaceWith : undefined;
}

/**
The moment a board is drawn at: the day, the minute, and the tiles the
server said to hide for now (`hiddenNow`).
*/
export interface Moment {
  today: Day;
  minutes: number;
  hidden?: ReadonlySet<string>;
}

/**
The tiles the server said to hide for now: a clear no to their `showWhen`.
An unknown answer, or none, keeps the tile.
*/
export function hiddenNow(items: readonly Placement[]): string[] {
  return items.filter(({ shown }) => shown?.state === 'hidden').map(({ id }) => id);
}

/**
A slow number and one with no reason sent are the same to a parent: wait.
*/
const unknownWords: Record<NonNullable<ShownState['reason']>, string> = {
  off: 'Module is off',
  gone: 'Number is gone',
  slow: 'No answer',
  failed: 'Number failed',
};

/**
What arranging says of the server's answer: why a tile is hidden or kept.
A yes, or no answer yet, says nothing. The reason comes only to a parent.
*/
export function shownWords(shown: ShownState | undefined): string | undefined {
  if (shown?.state === 'hidden') return 'Hidden now';
  if (shown?.state !== 'unknown') return undefined;
  return shown.reason ? unknownWords[shown.reason] : 'No answer';
}

function isUp(placement: Placement, { today, minutes, hidden }: Moment): boolean {
  return !hidden?.has(placement.id) && isOn(placement.schedule, today, minutes);
}

/**
What a board shows at a moment, from every tile it holds. A tile whose
schedule is off, or that the server hid, is dropped (`closeUp`: the others lay out again) or swapped
for the tile it names (`replace`). A tile named as a stand-in shows only
while it stands in, and only if it is up too. `isArranging`
keeps every tile, so none can get lost.
*/
export function shownAt(
  items: readonly Placement[],
  at: Moment,
  isArranging = false,
): readonly Placement[] {
  if (isArranging) return items;
  const byId = new Map(items.map((placement) => [placement.id, placement]));
  const standIns = new Set(items.map(({ schedule }) => standInOf(schedule)));
  const shown: Placement[] = [];
  for (const placement of items) {
    const { schedule } = placement;
    if (standIns.has(placement.id)) continue;
    if (isUp(placement, at)) {
      shown.push(placement);
      continue;
    }
    const standInId = standInOf(schedule);
    const standIn = standInId === undefined ? undefined : byId.get(standInId);
    if (standIn && isUp(standIn, at)) shown.push(standIn);
  }
  return shown;
}

/**
Seven masks, Monday first, with one hour turned on or off.
*/
export function paintHour(
  hours: readonly number[],
  day: number,
  hour: number,
  isLit: boolean,
): number[] {
  return hours.map((mask, index) => {
    if (index !== day) return mask;
    return isLit ? mask | (1 << hour) : mask & ~(1 << hour);
  });
}

/**
Whether an hour of a day is on in seven masks.
*/
export function isHourOn(hours: readonly number[], day: number, hour: number): boolean {
  return ((hours[day] ?? 0) >> hour) % 2 === 1;
}

/**
Tiles that may stand in for this one: any other on its board, except one
that this tile already stands in for (two cannot stand in for each other).
*/
export function standIns(selfId: string | undefined, tiles: readonly BoardTile[]): BoardTile[] {
  return tiles.filter(
    (tile) =>
      tile.id !== selfId &&
      tile.schedule?.replaceWith !== selfId &&
      tile.showWhen?.replaceWith !== selfId,
  );
}
