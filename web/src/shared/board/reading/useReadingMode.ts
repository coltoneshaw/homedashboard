import { useEffect, useState } from 'react';
import { useLocation } from 'react-router';
import type { Reading } from '@/shared/ds';
import { useIsIdle } from '../idle/idleState';
import { useOpenSheet } from '../useOpenSheet';
import { readerOf, useSession } from '../useSession';
import { useSpeaker } from './speakerContext';
import { BUSY_WAIT_MS } from './speech';
import { useIsSpeechAvailable } from './useIsSpeechAvailable';

/**
Reading mode for one screen: Read in the dock turns it on, and while it is on every thing that
can be read shows a small speaker. A press reads that one thing. It goes off, and anything being
said stops, when the page changes, a sheet opens, the screen goes idle or someone else is here.
`dock` is what the dock needs, and is nothing while the server has no speech here.
*/
export function useReadingMode(): {
  reading: Reading;
  dock: { onToggleReading: () => void; isReading: boolean } | undefined;
} {
  const speaker = useSpeaker();
  const isAvailable = useIsSpeechAvailable();
  const [isOn, setIsOn] = useState(false);
  const [current, setCurrent] = useState<string | undefined>(undefined);
  // How long the server said to wait, in milliseconds, while the speakers are paused.
  const [pausedMs, setPausedMs] = useState<number | undefined>(undefined);
  const isPaused = pausedMs !== undefined;
  const { pathname } = useLocation();
  const { openId } = useOpenSheet();
  const isIdle = useIsIdle();
  const reader = readerOf(useSession().data);

  const stopAll = () => {
    speaker.stop();
    setCurrent(undefined);
  };
  const turnOff = () => {
    stopAll();
    setIsOn(false);
  };
  // What the screen was showing when mode went on: any change of it ends the mode.
  const here = `${pathname}|${String(openId)}|${String(isIdle)}|${String(reader)}`;
  const [startedAt, setStartedAt] = useState(here);
  if (isOn && startedAt !== here) {
    setIsOn(false);
    setCurrent(undefined);
  }
  useEffect(() => {
    if (!isPaused) return;
    const timer = setTimeout(() => {
      setPausedMs(undefined);
    }, pausedMs);
    return () => {
      clearTimeout(timer);
    };
  }, [isPaused, pausedMs]);
  useEffect(() => {
    if (!isOn) speaker.stop();
  }, [isOn, speaker]);
  // Leaving the screen ends what is being said.
  useEffect(
    () => () => {
      speaker.stop();
    },
    [speaker],
  );

  return {
    reading: {
      isOn,
      current,
      isPaused,
      read: (sentence) => {
        speaker.stop();
        setCurrent(sentence);
        speaker.speak(sentence, (outcome, waitSeconds) => {
          // However it ended, the icon stops; a refusal shows nothing, and busy waits a minute.
          setCurrent((now) => (now === sentence ? undefined : now));
          if (outcome === 'busy')
            setPausedMs(waitSeconds === undefined ? BUSY_WAIT_MS : waitSeconds * 1000);
        });
      },
    },
    dock: isAvailable
      ? {
          isReading: isOn,
          onToggleReading: () => {
            if (isOn) {
              turnOff();
              return;
            }
            setStartedAt(here);
            setIsOn(true);
          },
        }
      : undefined,
  };
}
