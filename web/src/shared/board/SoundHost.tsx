import { Affix, Box, Group, Stack } from '@mantine/core';
import { IconBell, IconBellOff, IconVolume, IconVolumeOff } from '@tabler/icons-react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { dayIn } from '@/lib/dates';
import {
  Badge,
  Button,
  fitToScreen,
  Icon,
  Panel,
  pick,
  soundBasis,
  soundBorder,
  soundSize,
  Text,
} from '@/shared/ds';
import {
  CountdownRing,
  dueChimes,
  isRinging,
  canSound as isSoundAllowed,
  play,
  unlockAudio,
  useIsUnlocked,
  useChimeEvents,
  useSounds,
  useTick,
  useTimers,
} from '@/shared/sounds';
import classes from './SoundHost.module.css';
import { useSession } from './useSession';

const SAMPLE_ZONE = 'America/Chicago';
const display = 'var(--mantine-font-family-headings)';

/**
The small mark in the header that says whether the wall can sound. Nothing
until the server has said (a screen with no server has no sound settings).
*/
export function SoundChip() {
  const sounds = useSounds();
  const isUnlocked = useIsUnlocked();
  if (!sounds.data) return null;
  if (sounds.data.muted) {
    return (
      <Badge tone="plain" size="lg" leftSection={<Icon of={IconBellOff} size="xs" />}>
        Muted
      </Badge>
    );
  }
  if (!isUnlocked) {
    return (
      <Badge tone="attention" size="lg" leftSection={<Icon of={IconVolumeOff} size="xs" />}>
        Sound off until touched
      </Badge>
    );
  }
  return (
    <Badge tone="good" size="lg" leftSection={<Icon of={IconVolume} size="xs" />}>
      Sound on
    </Badge>
  );
}

/**
The first touch anywhere turns sound on; until then the cards say so.
*/
function useUnlockOnTouch(isUnlocked: boolean) {
  useEffect(() => {
    if (isUnlocked) return;
    const unlock = () => {
      unlockAudio();
    };
    addEventListener('pointerdown', unlock);
    addEventListener('keydown', unlock);
    return () => {
      removeEventListener('pointerdown', unlock);
      removeEventListener('keydown', unlock);
    };
  }, [isUnlocked]);
}

/**
Draws what makes a noise on the wall, and makes it: the "Coming up" card
before an event, the "tap to turn on sound" card, and the frame around the
screen while a timer rings. Mute, quiet hours and a screen nobody has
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
  const [got, setGot] = useState<ReadonlySet<string>>(new Set());
  const sounded = useRef(new Set<string>());

  const hasChimes = sounds.data?.calendars.some((feed) => feed.chime) === true;
  const events = useChimeEvents(today, hasChimes);
  const now = useTick(hasChimes || timers.length > 0);
  useUnlockOnTouch(isUnlocked);

  const isAllowed = isSoundAllowed(sounds.data, isUnlocked);
  const chimes =
    sounds.data && events.data
      ? dueChimes(events.data.events, sounds.data, now).filter((chime) => !got.has(chime.key))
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

  const isShowUnlock = !isUnlocked && sounds.data !== undefined;
  if (!isRinging_ && !isShowUnlock && chimes.length === 0) return null;
  return (
    <>
      {isRinging_ ? (
        <Box
          className={pick(classes, 'frame')}
          style={{ border: `${soundBorder.frame} solid var(--mantine-color-red-6)` }}
          data-testid="alarm-frame"
        />
      ) : null}
      <Affix
        position={{ top: 96, left: 0, right: 0 }}
        zIndex={900}
        className={pick(classes, 'host')}
      >
        <Stack gap="md" align="center" p="md">
          {chimes.map((chime) => (
            <Panel
              key={chime.key}
              kind="fill"
              p="xl"
              shadow="md"
              role="status"
              aria-label={`Coming up: ${chime.title}`}
              className={pick(classes, 'card')}
              style={{
                border: `${soundBorder.callout} solid var(--mantine-color-yellow-6)`,
                background: 'var(--mantine-color-yellow-1)',
              }}
            >
              <Group wrap="wrap" gap="md" align="center">
                <CountdownRing
                  left={`${Math.max(1, Math.ceil((chime.startsAt - now) / 60_000))} min`}
                  share={(chime.startsAt - now) / (chime.minutesBefore * 60_000)}
                  label="Until the event"
                />
                <Stack gap="xs" style={{ flex: soundBasis.text, minWidth: 0 }}>
                  <Group gap="sm">
                    <Icon of={IconBell} tone="attention" />
                    <Text kind="strong" size="lg">
                      Coming up
                    </Text>
                  </Group>
                  <Text
                    kind="strong"
                    style={{
                      fontFamily: display,
                      fontSize: fitToScreen(soundSize.headline, 0.3),
                      lineHeight: 1,
                    }}
                  >
                    {chime.title}
                  </Text>
                  <Text size="xl">
                    {chime.timeLabel}.{isAllowed ? '' : ' Shown without a sound.'}
                  </Text>
                </Stack>
                <Button
                  kind="primary"
                  size="xl"
                  fullWidth
                  style={{ flex: soundBasis.action }}
                  aria-label={`Got it: ${chime.title}`}
                  onClick={() => {
                    setGot(new Set([...got, chime.key]));
                  }}
                >
                  Got it
                </Button>
              </Group>
            </Panel>
          ))}
          {isShowUnlock ? (
            <Panel
              kind="fill"
              p="xl"
              shadow="md"
              role="status"
              className={pick(classes, 'card')}
              style={{ border: `${soundBorder.callout} dashed var(--mantine-color-blue-6)` }}
              onClick={() => {
                unlockAudio();
              }}
            >
              <Group wrap="wrap" gap="md" align="center">
                <Icon of={IconVolumeOff} size="xl" />
                <Stack gap="xs" style={{ flex: soundBasis.text, minWidth: 0 }}>
                  <Text
                    kind="strong"
                    style={{
                      fontFamily: display,
                      fontSize: fitToScreen(soundSize.notice, 0.4),
                      lineHeight: 1,
                    }}
                  >
                    Tap anywhere to turn on sound
                  </Text>
                  <Text size="xl">
                    This screen cannot play sound until someone touches it. Until then every chime
                    and alarm shows here instead, so nothing is missed.
                  </Text>
                </Stack>
              </Group>
            </Panel>
          ) : null}
        </Stack>
      </Affix>
    </>
  );
}
