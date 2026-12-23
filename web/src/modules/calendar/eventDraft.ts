import { addDays, dayOf, daysBetween, instantOf, minutesOf } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { CalendarEvent, CalendarEventInput, CalendarFeed } from '@/lib/wire';

/**
How an event repeats, as the server takes it.
*/
export type Repeats = NonNullable<CalendarEventInput['repeats']>;

/**
An event as the form holds it: a day and times on the household's clock.
*/
export interface EventDraft {
  title: string;
  day: Day;
  /**
  The day it ends on, its last day for an all-day event: the same day for
  most, the next for one that runs past midnight.
  */
  endDay: Day;
  /**
  `HH:MM`, 24 hour.
  */
  start: string;
  end: string;
  isAllDay: boolean;
  /**
  The calendar it is written to, which also says whose it is.
  */
  feedId: string;
  repeats: Repeats;
}

/**
The ways an event can repeat, in the order the form offers them.
*/
export const repeatOptions: readonly { value: Repeats; label: string }[] = [
  { value: 'never', label: 'Never' },
  { value: 'daily', label: 'Every day' },
  { value: 'weekly', label: 'Every week' },
  { value: 'monthly', label: 'Every month' },
  { value: 'yearly', label: 'Every year' },
];

/**
The calendars an event can be added to: those the server says Add will work
on (`canWrite`). Each is named by whose it is, as its feed says, and by its
own name too when one person has more than one.
*/
export function writableOf(
  feeds: readonly CalendarFeed[],
  people: readonly { id: number; name: string }[],
): { value: string; label: string }[] {
  const open = feeds.filter((feed) => feed.canWrite);
  const whose = (feed: CalendarFeed) =>
    people.find((person) => person.id === feed.personId)?.name ?? 'Family';
  return open.map((feed) => ({
    value: String(feed.id),
    label:
      open.filter((other) => whose(other) === whose(feed)).length > 1
        ? `${whose(feed)}, ${feed.name}`
        : whose(feed),
  }));
}

function clockOf(minutes: number): string {
  const hour = Math.floor(minutes / 60);
  return `${String(hour).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;
}

/**
The last start the form offers, so an hour after it still falls on the day.
*/
const LATEST_START = 22 * 60;

/**
A new event on a day: at the hour tapped, or the next whole hour from now,
for an hour.
*/
export function newDraft(day: Day, minutes: number, feedId: string): EventDraft {
  const start = Math.min(minutes, LATEST_START);
  return {
    title: '',
    day,
    endDay: day,
    start: clockOf(start),
    end: clockOf(start + 60),
    isAllDay: false,
    feedId,
    repeats: 'never',
  };
}

/**
The next whole hour after a time of day.
*/
export function nextHour(minutes: number): number {
  return (Math.floor(minutes / 60) + 1) * 60;
}

/**
An event the calendar sent, as the form edits it. An all-day event ends at
the midnight after its last day; the form keeps its first day.
*/
export function draftOf(event: CalendarEvent, timeZone: string): EventDraft {
  return {
    title: event.title,
    day: dayOf(event.start, timeZone),
    endDay: event.isAllDay ? addDays(dayOf(event.end, timeZone), -1) : dayOf(event.end, timeZone),
    start: event.isAllDay ? '09:00' : clockOf(minutesOf(event.start, timeZone)),
    end: event.isAllDay ? '10:00' : clockOf(minutesOf(event.end, timeZone)),
    isAllDay: event.isAllDay,
    // An edit keeps the calendar it is on: no calendar is sent for it.
    feedId: '',
    repeats: 'never',
  };
}

/**
What the server is sent for a draft. An all-day event is its days, from
midnight on the first to midnight on the last; the server writes it to
Google as days. An edit sends no calendar, so the event stays on its own,
and no repeat: the form only sets those on a new event.
*/
export function inputOf(draft: EventDraft, timeZone: string, isNew: boolean): CalendarEventInput {
  return {
    ...(isNew && { feedId: Number(draft.feedId) }),
    title: draft.title.trim(),
    start: instantOf(draft.day, draft.isAllDay ? '00:00' : draft.start, timeZone),
    end: instantOf(draft.endDay, draft.isAllDay ? '00:00' : draft.end, timeZone),
    isAllDay: draft.isAllDay,
    ...(isNew && draft.repeats !== 'never' && { repeats: draft.repeats }),
  };
}

/**
Whether it ends after it starts: a later day, or the same day at a later
time. An all-day event may end on the day it starts.
*/
export function isEndAfterStart(draft: EventDraft): boolean {
  return draft.endDay === draft.day
    ? draft.isAllDay || draft.end > draft.start
    : draft.endDay > draft.day;
}

/**
The draft after a change. Moving the first day moves the end day with it, so
the event keeps its length.
*/
export function moved(before: EventDraft, after: EventDraft): EventDraft {
  return after.day === before.day || before.day === '' || after.day === ''
    ? after
    : { ...after, endDay: addDays(after.endDay, daysBetween(before.day, after.day)) };
}

const LAST_FEED = 'calendar.lastFeed';

/**
The calendar last added to on this screen, when it is still one to add to;
else the first. Kept on this screen only, for convenience: a screen that
cannot keep it just starts at the first.
*/
export function startingFeed(choices: readonly { value: string }[]): string {
  let kept: string | null = null;
  try {
    kept = localStorage.getItem(LAST_FEED);
  } catch {
    kept = null;
  }
  return choices.find((choice) => choice.value === kept)?.value ?? choices[0]?.value ?? '';
}

/**
Remembers the calendar just added to, on this screen.
*/
export function keepFeed(feedId: string) {
  try {
    localStorage.setItem(LAST_FEED, feedId);
  } catch {
    // A screen that cannot keep it starts at the first calendar next time.
  }
}

/**
Why a calendar cannot be added to, as the server says on its feed.
*/
export type WriteBlock = NonNullable<CalendarFeed['writeBlock']>;

/**
The reasons in the order they are said: what a parent can mend at Google
first, then what is set on the wall.
*/
const blockOrder: readonly WriteBlock[] = [
  'readOnlyGrant',
  'readOnlyCalendar',
  'notShown',
  'private',
  'notConnected',
];

/**
Each reason the calendars give for not taking an event, once, in the order
they are said, and `other` last for any this screen does not know yet (a
newer server's), said plainly rather than left out.
*/
export function blocksOf(feeds: readonly CalendarFeed[]): (WriteBlock | 'other')[] {
  const given = new Set<string | undefined>(feeds.map((feed) => feed.writeBlock));
  const known = blockOrder.filter((block) => given.has(block));
  const isOther = [...given].some(
    (block) => block !== undefined && blockOrder.every((each) => each !== block),
  );
  return isOther ? [...known, 'other'] : known;
}
