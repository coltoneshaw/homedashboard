import { Box } from '@mantine/core';
import { IconBellOff, IconVolume, IconVolumeOff } from '@tabler/icons-react';
import { useEffect, useRef } from 'react';
import { Badge, Icon, pick, soundBorder, Text } from '@/shared/ds';
import {
  isRinging,
  play,
  unlockAudio,
  useIsUnlocked,
  useSounds,
  watchAudio,
} from '@/shared/sounds';
import classes from './SoundHost.module.css';
import { useDueChimes } from './useDueChimes';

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
Makes what sounds on the wall: the chime before an event and the alarm while a
timer rings, and draws the frame around the screen while one rings. The chimes
are drawn by the chip in the header (ComingUpBell). Mute, quiet hours and a
screen nobody has touched silence the sound and never the picture.
*/
export function SoundHost() {
  const { chimes, isAllowed, isUnlocked, now, timers } = useDueChimes();
  const sounded = useRef(new Set<string>());
  useUnlockOnTouch(isUnlocked);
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

  // The chimes themselves are drawn by the chip in the header (ComingUpBell).
  if (!isRinging_) return null;
  return (
    <Box
      className={pick(classes, 'frame')}
      style={{ border: `${soundBorder.frame} solid var(--wall-attention)` }}
      data-testid="alarm-frame"
    />
  );
}
