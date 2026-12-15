import type { DayEvent } from './meFixtures';

/**
"5:00" from minutes after midnight, on the 12-hour clock.
*/
export function clockOf(minutes: number): string {
  const hour = Math.floor(minutes / 60) % 12;
  return `${hour === 0 ? 12 : hour}:${String(minutes % 60).padStart(2, '0')}`;
}

/**
When an event is, in words: "8:00 to 3:00", or "7:30" when it has no end.
*/
export function timeOf(event: DayEvent): string {
  return event.end === undefined
    ? clockOf(event.start)
    : `${clockOf(event.start)} to ${clockOf(event.end)}`;
}

/**
Where an event sits against the clock: over, happening now, or still to come.
*/
export function stateOf(event: DayEvent, now: number): 'past' | 'now' | 'ahead' {
  if (event.start > now) return 'ahead';
  return event.end !== undefined && event.end > now ? 'now' : 'past';
}

/**
The very next thing in a day, if anything is still to come.
*/
export function nextOf(events: readonly DayEvent[], now: number): DayEvent | undefined {
  return events.find((event) => stateOf(event, now) === 'ahead');
}
