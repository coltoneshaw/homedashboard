import { Box, Stack } from '@mantine/core';
import { IconBell, IconBellOff, IconVolume, IconVolumeOff } from '@tabler/icons-react';
import { useEffect, useMemo, useRef } from 'react';
import { dayIn } from '@/lib/dates';
import { Badge, Button, Icon, Panel, pick, soundBorder, Text } from '@/shared/ds';
import {
  dueChimes,
  isRinging,
  canSound as isSoundAllowed,
  play,
  unlockAudio,
  watchAudio,
  useIsUnlocked,
  useChimeEvents,
  useGotChimes,
  useSounds,
  useTick,
  useTimers,
} from '@/shared/sounds';
import classes from './SoundHost.module.css';
import { useSession } from './useSession';

const SAMPLE_ZONE = 'America/Chicago';

/**
The pill in the header row that says whether the wall can sound, and until
someone touches the screen, that a tap turns it on. On a phone it is only its
icon, and so is the long "tap" pill below a wide window, so the page's
controls keep their row. Nothing until the server has said (a screen with no server has no
sound settings).
*/
export function SoundChip() {
  const sounds = useSounds();
  const isUnlocked = useIsUnlocked();
  if (!sounds.data) return null;
  if (sounds.data.muted) {
    return (
      <Badge
        tone="plain"
        size="lg"
        role="status"
        aria-label="Muted"
        leftSection={<Icon of={IconBellOff} size="xs" />}
      >
        <Text span inherit visibleFrom="sm">
          Muted
        </Text>
      </Badge>
    );
  }
  if (!isUnlocked) {
    return (
      <Badge
        tone="attention"
        size="lg"
        role="status"
        aria-label="Tap anywhere to turn on sound"
        leftSection={<Icon of={IconVolumeOff} size="xs" />}
      >
        <Text span inherit visibleFrom="xl">
          Tap anywhere to turn on sound
        </Text>
      </Badge>
    );
  }
  return (
    <Badge
      tone="good"
      size="lg"
      role="status"
      aria-label="Sound on"
      leftSection={<Icon of={IconVolume} size="xs" />}
    >
      <Text span inherit visibleFrom="sm">
        Sound on
      </Text>
    </Badge>
  );
}

/**
The first touch anywhere turns sound on; until then the pill in the header
says so. It waits for the click, not the press, so the tap still lands on
what it was meant for.
*/
function useUnlockOnTouch(isUnlocked: boolean) {
  // On load, and only once: a kiosk started with its autoplay flag lets the context run with no tap.
  useEffect(() => {
    watchAudio();
  }, []);
  useEffect(() => {
    if (isUnlocked) return;
    const unlock = () => {
      unlockAudio();
    };
    addEventListener('click', unlock, true);
    addEventListener('keydown', unlock, true);
    return () => {
      removeEventListener('click', unlock, true);
      removeEventListener('keydown', unlock, true);
    };
  }, [isUnlocked]);
}

/**
Draws what makes a noise on the wall, and makes it: the "Coming up" card
before an event and the frame around the screen while a timer rings. Mute, quiet hours and a screen nobody has
touched silence the sound and never the picture.
*/
export function SoundHost() {
  const sounds = useSounds();
  const isUnlocked = useIsUnlocked();
  const timezone = useSession().data?.timezone ?? SAMPLE_ZONE;
  const minute = useTick(true, 60_000);
  // Only the day is needed, so it is worked out once a minute, not on every render.
  const today = useMemo(() => dayIn(new Date(minute), timezone), [minute, timezone]);
  const timers = useTimers();
  const { isGot, markGot } = useGotChimes();
  const sounded = useRef(new Set<string>());

  const hasChimes = sounds.data?.calendars.some((feed) => feed.chime) === true;
  const events = useChimeEvents(today, hasChimes);
  const now = useTick(hasChimes || timers.length > 0);
  useUnlockOnTouch(isUnlocked);

  const isAllowed = isSoundAllowed(sounds.data, isUnlocked);
  const chimes =
    sounds.data && events.data
      ? dueChimes(events.data.events, sounds.data, now).filter((chime) => !isGot(chime.key))
      : [];
  const ringing = timers.filter((timer) => isRinging(timer, now));

  const chimeKeys = chimes.map((chime) => chime.key).join('|');
  useEffect(() => {
    if (!isAllowed) return;
    for (const key of chimeKeys.split('|')) {
      if (key === '' || sounded.current.has(key)) continue;
      sounded.current.add(key);
      play('chime');
    }
  }, [isAllowed, chimeKeys]);

  const isRinging_ = ringing.length > 0;
  useEffect(() => {
    if (!isRinging_ || !isAllowed) return;
    play('alarm');
    const again = setInterval(() => {
      play('alarm');
    }, 2000);
    return () => {
      clearInterval(again);
    };
  }, [isRinging_, isAllowed]);

  if (!isRinging_ && chimes.length === 0) return null;
  return (
    <>
      {isRinging_ ? (
        <Box
          className={pick(classes, 'frame')}
          style={{ border: `${soundBorder.frame} solid var(--wall-attention)` }}
          data-testid="alarm-frame"
        />
      ) : null}
      {chimes.length > 0 ? (
        <Stack gap="sm" data-testid="sound-banners">
          {chimes.map((chime) => (
            <Panel
              key={chime.key}
              kind="fill"
              px="lg"
              py="sm"
              role="status"
              aria-label={`Coming up: ${chime.title}`}
              className={pick(classes, 'banner')}
              style={{
                border: `${soundBorder.banner} solid var(--wall-attention)`,
                background: 'var(--wall-surface)',
              }}
            >
              <Icon of={IconBell} tone="attention" />
              <Text kind="strong" size="lg" className={pick(classes, 'lead')}>
                Coming up
              </Text>
              <Text kind="strong" size="lg" truncate="end" className={pick(classes, 'text')}>
                {chime.title}
              </Text>
              <Text size="lg" className={pick(classes, 'when')}>
                {chime.timeLabel}
                {chime.leaveLabel ? `, leave by ${chime.leaveLabel}` : ''}
                {isAllowed ? '' : '. Shown without a sound.'}
              </Text>
              <Button
                kind="primary"
                size="lg"
                className={pick(classes, 'action')}
                aria-label={`Got it: ${chime.title}`}
                onClick={() => {
                  markGot(chime.key);
                }}
              >
                Got it
              </Button>
            </Panel>
          ))}
        </Stack>
      ) : null}
    </>
  );
}
