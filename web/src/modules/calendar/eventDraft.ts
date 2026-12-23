import { dayOf, instantOf, minutesOf } from '@/lib/dates';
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
The calendars an event can be added to: ones that can be written and show
everything on the wall (the server refuses the rest). Each is named by whose
it is, as its feed says, and by its own name too when one person has more
than one.
*/
export function writableOf(
  feeds: readonly CalendarFeed[],
  people: readonly { id: number; name: string }[],
): { value: string; label: string }[] {
  const open = feeds.filter((feed) => feed.canWrite && feed.shows === 'everything');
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
    start: event.isAllDay ? '09:00' : clockOf(minutesOf(event.start, timeZone)),
    end: event.isAllDay ? '10:00' : clockOf(minutesOf(event.end, timeZone)),
    isAllDay: event.isAllDay,
    feedId: String(event.sources[0]?.feedId ?? ''),
    repeats: 'never',
  };
}

/**
What the server is sent for a draft. An all-day event is its one day, from
midnight; the server writes it to Google as days. An edit sends no repeat:
the form only sets one on a new event.
*/
export function inputOf(draft: EventDraft, timeZone: string, isNew: boolean): CalendarEventInput {
  const midnight = instantOf(draft.day, '00:00', timeZone);
  return {
    feedId: Number(draft.feedId),
    title: draft.title.trim(),
    start: draft.isAllDay ? midnight : instantOf(draft.day, draft.start, timeZone),
    end: draft.isAllDay ? midnight : instantOf(draft.day, draft.end, timeZone),
    isAllDay: draft.isAllDay,
    ...(isNew && draft.repeats !== 'never' && { repeats: draft.repeats }),
  };
}

/**
Whether the end is after the start. An all-day event has no times to check.
*/
export function isEndAfterStart(draft: EventDraft): boolean {
  return draft.isAllDay || draft.end > draft.start;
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
