import type { CalendarEvent, Sounds } from '@/lib/wire';

export interface Chime {
  /**
  Names this chime once: the event and its start.
  */
  key: string;
  title: string;
  startsAt: number;
  /**
  "3:30" as the calendar words it.
  */
  timeLabel: string;
  minutesBefore: number;
}

/**
The chimes that are due at a moment: events whose calendar chimes, that begin
within that calendar's lead time and have not begun. An event on several
calendars chimes on the earliest lead among those that chime.
*/
export function dueChimes(
  events: readonly CalendarEvent[],
  sounds: Pick<Sounds, 'calendars'>,
  now: number,
): readonly Chime[] {
  const lead = new Map<number, number>();
  for (const feed of sounds.calendars) {
    if (feed.chime) lead.set(feed.feedId, feed.minutesBefore);
  }
  const due: Chime[] = [];
  for (const event of events) {
    if (event.isAllDay || event.kind === 'special_date' || event.kind === 'goal') continue;
    const minutes = event.sources
      .map((source) => lead.get(source.feedId))
      .filter((each): each is number => each !== undefined);
    if (minutes.length === 0) continue;
    const before = Math.max(...minutes);
    const startsAt = Date.parse(event.start);
    if (Number.isNaN(startsAt)) continue;
    if (now >= startsAt - before * 60_000 && now < startsAt) {
      due.push({
        key: `${event.id}@${event.start}`,
        title: event.title,
        startsAt,
        timeLabel: event.timeLabel,
        minutesBefore: before,
      });
    }
  }
  return due.toSorted((a, b) => a.startsAt - b.startsAt);
}

/**
Whether anything may sound: the wall has been touched, it is not muted and
it is not inside quiet hours. Banners and frames never ask this.
*/
export function canSound(
  sounds: Pick<Sounds, 'muted' | 'quietNow'> | undefined,
  isUnlocked: boolean,
) {
  return isUnlocked && sounds !== undefined && !sounds.muted && !sounds.quietNow;
}
