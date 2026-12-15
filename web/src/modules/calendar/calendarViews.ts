import { addDays, dayOf, minutesOf, weekdayName } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { CalendarEvent } from '@/lib/wire';
import type { FamilyPerson } from '@/shared/board';

const DAY_MINUTES = 24 * 60;

/**
The first and last day an event is on. An all-day event ends at the midnight
after its last day.
*/
function daysOf(event: CalendarEvent, timeZone: string): { first: Day; last: Day } {
  const first = dayOf(event.start, timeZone);
  const end = dayOf(event.end, timeZone);
  const last = event.isAllDay && end > first ? addDays(end, -1) : end;
  return { first, last: last < first ? first : last };
}

function isOn(event: CalendarEvent, day: Day, timeZone: string): boolean {
  const { first, last } = daysOf(event, timeZone);
  return first <= day && day <= last;
}

function colorsOf(event: CalendarEvent, people: readonly FamilyPerson[]): readonly string[] {
  return people.filter((person) => event.personIds.includes(person.id)).map((each) => each.color);
}

/**
One day as a column per person: the timed events that are theirs or
everyone's, in minutes after midnight.
*/
export function scheduleOf(
  events: readonly CalendarEvent[],
  people: readonly FamilyPerson[],
  day: Day,
  timeZone: string,
) {
  const timed = events.filter((event) => !event.isAllDay && isOn(event, day, timeZone));
  return people.map((person) => ({
    id: person.id,
    name: person.name,
    color: person.color,
    events: timed
      .filter((event) => event.isFamily || event.personIds.includes(person.id))
      .map((event) => {
        const { first, last } = daysOf(event, timeZone);
        return {
          id: event.id,
          title: event.title,
          start: first < day ? 0 : minutesOf(event.start, timeZone),
          end: last > day ? DAY_MINUTES : minutesOf(event.end, timeZone),
        };
      }),
  }));
}

/**
The seven days from a day, each with what is on it in a line apiece.
*/
export function aheadOf(
  events: readonly CalendarEvent[],
  people: readonly FamilyPerson[],
  from: Day,
  timeZone: string,
) {
  return Array.from({ length: 7 }, (_, index) => {
    const day = addDays(from, index);
    return {
      date: day,
      weekday: weekdayName(day).slice(0, 3),
      day: Number(day.slice(8)),
      isToday: index === 0,
      lines: events
        .filter((event) => isOn(event, day, timeZone) && !isSpan(event, timeZone))
        .map((event) => ({
          id: event.id,
          text: event.isAllDay
            ? event.title
            : `${event.title} ${event.timeLabel.split(' ', 1)[0] ?? ''}`,
          colors: colorsOf(event, people),
        })),
    };
  });
}

/**
Whether an event is one person's and lasts more than a day: drawn as a bar
across the week in their colour.
*/
function isSpan(event: CalendarEvent, timeZone: string): boolean {
  const { first, last } = daysOf(event, timeZone);
  return event.isAllDay && last > first && event.personIds.length > 0;
}

/**
Things that last whole days and are somebody's.
*/
export function spansOf(
  events: readonly CalendarEvent[],
  people: readonly FamilyPerson[],
  timeZone: string,
) {
  const spans = [];
  for (const event of events) {
    const [color] = colorsOf(event, people);
    if (color === undefined || !isSpan(event, timeZone)) continue;
    const { first, last } = daysOf(event, timeZone);
    spans.push({ id: event.id, title: event.title, color, from: first, to: last });
  }
  return spans;
}

/**
Every event on each day it is on, for the month's grid.
*/
export function monthOf(
  events: readonly CalendarEvent[],
  people: readonly FamilyPerson[],
  timeZone: string,
) {
  return events.flatMap((event) => {
    const { first, last } = daysOf(event, timeZone);
    const [color] = colorsOf(event, people);
    const days: Day[] = [];
    for (let day = first; day <= last && days.length < 62; day = addDays(day, 1)) days.push(day);
    return days.map((day) => ({
      id: `${event.id}-${day}`,
      title: event.title,
      date: day,
      ...(color !== undefined && { color }),
    }));
  });
}

/**
The stored entry behind something a view drew, by the id the view gave it:
the event's own, or the event's with the day after it. Nothing for a date
another feature contributes, which has no entry to open.
*/
export function entryOf(events: readonly CalendarEvent[], id: string): number | undefined {
  const event = events.find((each) => id === each.id || id.startsWith(`${each.id}-`));
  return event?.entryId === undefined || event.entryId === 0 ? undefined : event.entryId;
}

/**
The first and last day of the month a day is in.
*/
export function monthAround(day: Day): { from: Day; to: Day } {
  const from = `${day.slice(0, 8)}01`;
  let to = from;
  while (addDays(to, 1).slice(0, 7) === from.slice(0, 7)) to = addDays(to, 1);
  return { from, to };
}
