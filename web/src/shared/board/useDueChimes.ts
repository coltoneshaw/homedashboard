import { useMemo } from 'react';
import { dayIn } from '@/lib/dates';
import {
  dueChimes,
  canSound as isSoundAllowed,
  useIsUnlocked,
  useChimeEvents,
  useGotChimes,
  useSounds,
  useTick,
  useTimers,
} from '@/shared/sounds';
import { useSession } from './useSession';

const SAMPLE_ZONE = 'America/Chicago';

/**
The chimes that are due and not yet seen, soonest first, and what the wall may
do about them: one place, read by the sound and by the chip in the header.
*/
export function useDueChimes() {
  const sounds = useSounds();
  const isUnlocked = useIsUnlocked();
  const timezone = useSession().data?.timezone ?? SAMPLE_ZONE;
  const minute = useTick(true, 60_000);
  // Only the day is needed, so it is worked out once a minute, not on every render.
  const today = useMemo(() => dayIn(new Date(minute), timezone), [minute, timezone]);
  const timers = useTimers();
  const { isGot, markGot } = useGotChimes();
  const hasChimes = sounds.data?.calendars.some((feed) => feed.chime) === true;
  const events = useChimeEvents(today, hasChimes);
  const now = useTick(hasChimes || timers.length > 0);
  const isAllowed = isSoundAllowed(sounds.data, isUnlocked);
  const chimes =
    sounds.data && events.data
      ? dueChimes(events.data.events, sounds.data, now).filter((chime) => !isGot(chime.key))
      : [];
  return { chimes, isAllowed, isUnlocked, markGot, now, timers };
}
