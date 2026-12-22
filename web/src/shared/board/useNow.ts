import { useEffect, useState } from 'react';
import { clockIn, dayIn, isZone, longDay, minutesIn } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { useSession } from './useSession';

/**
The moment the drafted screens were drawn at: five past ten on Monday the
14th of December, 2026, in the sample family's zone. A screen with no server
behind it stays there, so the sample week always has a today.
*/
const SAMPLE_MOMENT = Date.parse('2026-12-14T16:05:00Z');
const SAMPLE_ZONE = 'America/Chicago';

const MINUTE = 60_000;

export interface Now {
  /**
  Today, as the API writes a day: "2026-12-14". What a module asks the
  server about and marks as today.
  */
  today: Day;
  /**
  "Monday, December 14".
  */
  date: string;
  /**
  The time on the clock: "10:05".
  */
  time: string;
  /**
  Whether `time` is morning or evening: "am" or "pm".
  */
  period: 'am' | 'pm';
  /**
  Minutes since midnight, for a day's timeline.
  */
  minutes: number;
  /**
  The household's zone, for a module that writes a moment of its own with
  `lib/dates`.
  */
  timezone: string;
  /**
  True when there is no server and the clock stands at the sample moment.
  */
  isSample: boolean;
  /**
  The moment itself, in milliseconds, for working out how long ago
  something was.
  */
  at: number;
}

/**
What time it is for the household, on every screen alike. The clock is the
server's, read in the household's zone: a phone in another zone, or a wall
whose own clock is wrong, still agrees with the day the backend works to.
It moves on by the minute; a server run on a fixed clock stays where it is.
A module never reads the screen's own clock.
*/
export function useNow(): Now {
  const session = useSession();
  // A browser the server does not know gets an empty zone: it has no household
  // clock yet, so it reads like no server at all, and waits.
  const server = session.data && isZone(session.data.timezone) ? session.data : undefined;
  const saidAt = session.dataUpdatedAt;
  const isMoving = server !== undefined && !server.clockFrozen;
  // How long ago the server said what time it was, by this screen's clock:
  // counting forward is the one thing the screen's clock is trusted for.
  const [passed, setPassed] = useState({ saidAt: 0, since: 0 });
  useEffect(() => {
    if (!isMoving) return;
    const timer = setInterval(() => {
      setPassed({ saidAt, since: Math.max(0, Date.now() - saidAt) });
    }, MINUTE / 4);
    return () => {
      clearInterval(timer);
    };
  }, [isMoving, saidAt]);

  const timezone = server?.timezone ?? SAMPLE_ZONE;
  const base = server ? Date.parse(server.serverTime) : SAMPLE_MOMENT;
  const since = isMoving && passed.saidAt === saidAt ? passed.since : 0;
  const moment = new Date(base + since);
  const today = dayIn(moment, timezone);
  const clock = clockIn(moment, timezone);
  return {
    today,
    date: longDay(today),
    time: clock.time,
    period: clock.period,
    minutes: minutesIn(moment, timezone),
    timezone,
    isSample: server === undefined,
    at: moment.getTime(),
  };
}
