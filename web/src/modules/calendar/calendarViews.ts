import {
  addDays,
  dayOf,
  minutesOf,
  shortDay,
  weekdayShort,
  weekdayShortDay,
  weekOf,
} from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { CalendarEvent } from '@/lib/wire';
import type { FamilyPerson } from '@/shared/board';
import type { DateKind, DayLine } from '@/shared/ds';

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
The dots a line gets: one per person, or none (one yellow dot) for the whole family.
*/
function dotsOf(event: CalendarEvent, people: readonly FamilyPerson[]): readonly string[] {
  return event.isFamily ? [] : colorsOf(event, people);
}

/**
What kind of date that matters an all-day event is, which picks its icon.
Nothing for an event at a time.
*/
function kindOf(event: CalendarEvent): DateKind | undefined {
  if (!event.isAllDay) return undefined;
  if (event.kind === 'special_date') return 'special';
  if (event.kind === 'event') return 'allDay';
  return event.kind;
}

function withKind(kind: DateKind | undefined) {
  return kind === undefined ? {} : { kind };
}

/**
Whether the same event is on two or more of the calendars, and so is shown
once for all of them.
*/
export function isMerged(event: CalendarEvent): boolean {
  return event.sources.length > 1;
}

/**
The people an event on two calendars is for, in the family's order. Nobody
for an event that is on one calendar.
*/
function whoOf(event: CalendarEvent, people: readonly FamilyPerson[]): readonly FamilyPerson[] {
  return isMerged(event) ? people.filter((person) => event.personIds.includes(person.id)) : [];
}

/**
"Alex + Jo", for the week and the sheet. Nothing unless it is on two
calendars and is for more than one person.
*/
function namesOf(event: CalendarEvent, people: readonly FamilyPerson[]): string | undefined {
  const who = whoOf(event, people);
  return who.length > 1 ? who.map((person) => person.name).join(' + ') : undefined;
}

function withNames(names: string | undefined) {
  return names === undefined ? {} : { names };
}

function placeOf(at: number, count: number): 'start' | 'middle' | 'end' | undefined {
  if (at === -1 || count < 2) return undefined;
  if (at === 0) return 'start';
  return at === count - 1 ? 'end' : 'middle';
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
        // One block across the people it is for, when they are shown side by side.
        const who = whoOf(event, people);
        const names = namesOf(event, people);
        const at = who.findIndex((each) => each.id === person.id);
        const place = placeOf(at, who.length);
        return {
          id: event.id,
          title: event.title,
          start: first < day ? 0 : minutesOf(event.start, timeZone),
          end: last > day ? DAY_MINUTES : minutesOf(event.end, timeZone),
          ...(place !== undefined && names !== undefined && { joined: { place, names } }),
        };
      }),
  }));
}

/**
One day's all-day dates, for the people shown: a project's day, a trip, a
goal's night or an all-day event, a line apiece above the day's columns.
*/
export function allDayOf(
  events: readonly CalendarEvent[],
  people: readonly FamilyPerson[],
  day: Day,
  timeZone: string,
): DayLine[] {
  return events
    .filter(
      (event) =>
        event.isAllDay &&
        isOn(event, day, timeZone) &&
        (event.isFamily || people.some((person) => event.personIds.includes(person.id))),
    )
    .map((event) => ({
      id: event.id,
      text: event.title,
      colors: dotsOf(event, people),
      ...withKind(kindOf(event)),
      ...withNames(namesOf(event, people)),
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
  today: Day = from,
) {
  return Array.from({ length: 7 }, (_, index) => {
    const day = addDays(from, index);
    return {
      date: day,
      weekday: weekdayShort(day),
      day: Number(day.slice(8)),
      isToday: day === today,
      lines: events
        .filter((event) => isOn(event, day, timeZone) && !isSpan(event, timeZone))
        .map((event) => ({
          id: event.id,
          text: event.isAllDay
            ? event.title
            : `${event.title} ${event.timeLabel.split(' ', 1)[0] ?? ''}`,
          colors: dotsOf(event, people),
          ...withKind(kindOf(event)),
          ...withNames(namesOf(event, people)),
        })),
    };
  });
}

/**
The time an event starts, as its label writes it: "9:30". Nothing for an all-day one.
*/
function startOf(event: CalendarEvent): string | undefined {
  return event.isAllDay ? undefined : event.timeLabel.split(' ', 1)[0];
}

/**
The seven days from a day for the opened week: each day's dates that
matter and its events, the time written apart from the title.
*/
export function agendaOf(
  events: readonly CalendarEvent[],
  people: readonly FamilyPerson[],
  from: Day,
  today: Day,
  timeZone: string,
) {
  return Array.from({ length: 7 }, (_, index) => {
    const day = addDays(from, index);
    return {
      date: day,
      weekday: weekdayShort(day),
      label: shortDay(day),
      isToday: day === today,
      lines: events
        .filter((event) => isOn(event, day, timeZone))
        .map((event) => {
          const time = startOf(event);
          return {
            id: event.id,
            text: event.title,
            colors: dotsOf(event, people),
            ...withKind(kindOf(event)),
            ...(time !== undefined && { time }),
            ...withNames(namesOf(event, people)),
          };
        }),
    };
  });
}

/**
The dates that matter in a run of days, one row each day they are on, for
the opened week's list: "Thu, Dec 24", a star, "Christmas Eve".
*/
export function datesOf(events: readonly CalendarEvent[], from: Day, to: Day, timeZone: string) {
  return monthOf(events, [], timeZone)
    .filter((line) => line.kind !== undefined && from <= line.on && line.on <= to)
    .toSorted((a, b) => a.on.localeCompare(b.on))
    .map((line) => ({ ...line, label: weekdayShortDay(line.on) }));
}

/**
Whether an event is one person's and lasts more than a day: drawn as a bar
across the week in their color.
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
Every event on each day it is on, for the month's grid: a line with a dot
for each person, or a date that matters.
*/
export function monthOf(
  events: readonly CalendarEvent[],
  people: readonly FamilyPerson[],
  timeZone: string,
) {
  return events.flatMap((event) => {
    const { first, last } = daysOf(event, timeZone);
    const days: Day[] = [];
    for (let day = first; day <= last && days.length < 62; day = addDays(day, 1)) days.push(day);
    return days.map((day) => ({
      id: `${event.id}-${day}`,
      text: event.title,
      on: day,
      colors: dotsOf(event, people),
      ...withKind(kindOf(event)),
    }));
  });
}

/**
How many weeks the rolling month shows.
*/
const ROLLING_WEEKS = 5;

/**
The rolling month: five weeks from the Monday of this week, or of an earlier
week when stepping back, with the first and last day for asking.
*/
export function rollingOf(today: Day, back: number) {
  const [monday = today] = weekOf(addDays(today, -7 * back));
  const weeks = Array.from({ length: ROLLING_WEEKS }, (_, week) =>
    Array.from({ length: 7 }, (__, index) => {
      const date = addDays(monday, week * 7 + index);
      return { date, day: Number(date.slice(8)), isToday: date === today };
    }),
  );
  return { from: monday, to: addDays(monday, ROLLING_WEEKS * 7 - 1), weeks };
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
The first of the month a number of months from the one a day is in.
*/
export function monthFrom(day: Day, by: number): Day {
  const months = Number(day.slice(0, 4)) * 12 + Number(day.slice(5, 7)) - 1 + by;
  return `${String(Math.floor(months / 12))}-${String((months % 12) + 1).padStart(2, '0')}-01`;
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

/**
The whole weeks a month's grid draws, Monday to Sunday: the days of the
months either side show what is on them too.
*/
export function monthWeeksAround(day: Day): { from: Day; to: Day } {
  const month = monthAround(day);
  const [from = month.from] = weekOf(month.from);
  return { from, to: weekOf(month.to).at(-1) ?? month.to };
}

function cleanWords(words: string): string {
  return words.toLowerCase().split(/\s+/).filter(Boolean).join(' ');
}

/**
The events on a day that look like this one (the same title) but are at
another time, so were not merged with it. Words left out and health
events are never compared.
*/
export function nearMissesOf(
  event: CalendarEvent,
  events: readonly CalendarEvent[],
): readonly CalendarEvent[] {
  return events.filter(
    (other) =>
      other.id !== event.id &&
      !other.isMasked &&
      !other.isHealth &&
      cleanWords(other.title) === cleanWords(event.title) &&
      (other.start !== event.start || other.end !== event.end),
  );
}
