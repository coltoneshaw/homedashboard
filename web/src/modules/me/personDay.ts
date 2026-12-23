import { dayOf, minutesOf } from '@/lib/dates';
import type { DayItem } from '@/lib/wire';

const DAY_MINUTES = 24 * 60;

/**
An item of the day on today's clock: minutes after midnight, clipped to
today. One that began yesterday starts at 0, and one that runs into
tomorrow ends at the end of the day.
*/
export interface Slot {
  item: DayItem;
  start: number;
  /**
  Left out for something with no length worth showing, such as a dinner.
  */
  end?: number;
}

/**
"5:00" from minutes after midnight, on the 12-hour clock.
*/
export function clockOf(minutes: number): string {
  const hour = Math.floor(minutes / 60) % 12;
  return `${hour === 0 ? 12 : hour}:${String(minutes % 60).padStart(2, '0')}`;
}

/**
The day's items on today's clock, in the order the server sent them.
*/
export function slotsOf(items: readonly DayItem[], today: string, zone: string): Slot[] {
  return items.map((item) => {
    if (item.isAllDay) return { item, start: 0, end: DAY_MINUTES };
    const start = dayOf(item.startsAt, zone) < today ? 0 : minutesOf(item.startsAt, zone);
    if (item.endsAt === undefined) return { item, start };
    const end = dayOf(item.endsAt, zone) > today ? DAY_MINUTES : minutesOf(item.endsAt, zone);
    return { item, start, end };
  });
}

/**
When an item is, in words: "All day", "8:00 to 3:00", or "7:30" with no end.
*/
export function timeOf(slot: Slot): string {
  if (slot.item.isAllDay) return 'All day';
  return slot.end === undefined
    ? clockOf(slot.start)
    : `${clockOf(slot.start)} to ${clockOf(slot.end)}`;
}

/**
Where an item sits against the clock: all day, over, happening now, or still
to come.
*/
export function stateOf(slot: Slot, now: number): 'allDay' | 'past' | 'now' | 'ahead' {
  if (slot.item.isAllDay) return 'allDay';
  if (slot.start > now) return 'ahead';
  // Something with no end (a dinner) is over once it starts: there is no length to be inside of.
  return slot.end !== undefined && slot.end > now ? 'now' : 'past';
}

/**
The very next thing in a day, if anything timed is still to come.
*/
export function nextOf(slots: readonly Slot[], now: number): Slot | undefined {
  return slots.find((slot) => stateOf(slot, now) === 'ahead');
}
