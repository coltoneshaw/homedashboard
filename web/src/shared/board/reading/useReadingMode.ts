import { useEffect, useState } from 'react';
import { useLocation } from 'react-router';
import type { Reading } from '@/shared/ds';
import { useIsIdle } from '../idle/idleState';
import { readerOf, useSession } from '../useSession';
import { endReadingUnlessAt, setReadingOn, useIsReadingOn } from './readingState';
import { useSpeaker } from './speakerContext';
import { BUSY_WAIT_MS } from './speech';
import { useIsSpeechAvailable } from './useIsSpeechAvailable';

/**
Reading mode: Read in the dock turns it on, and while it is on every thing that can be read is
underlined. A press reads that one thing. It stays on from page to page and through a sheet until
the button is pressed again; it goes off, and anything being said stops, when the screen goes idle
or someone else is here.
`dock` is what the dock needs, and is nothing while the server has no speech here.
*/
export function useReadingMode(): {
  reading: Reading;
  dock: { onToggleReading: () => void; isReading: boolean } | undefined;
} {
  const speaker = useSpeaker();
  const isAvailable = useIsSpeechAvailable();
  const [current, setCurrent] = useState<string | undefined>(undefined);
  // The last tap that failed, with the server's words, shown at that speaker.
  const [failed, setFailed] = useState<{ says: string; words: string } | undefined>(undefined);
  // How long the server said to wait, in milliseconds, while the speakers are paused.
  const [pausedMs, setPausedMs] = useState<number | undefined>(undefined);
  const isPaused = pausedMs !== undefined;
  const { pathname } = useLocation();
  const isIdle = useIsIdle();
  const reader = readerOf(useSession().data);

  const stopAll = () => {
    speaker.stop();
    setCurrent(undefined);
    setFailed(undefined);
  };
  // What the screen was when the mode went on: a change of who is here, or the screen going idle,
  // ends it. A page or a sheet does not.
  const here = `${String(isIdle)}|${String(reader)}`;
  const isOn = useIsReadingOn(here);
  const turnOff = () => {
    stopAll();
    setReadingOn(false);
  };
  useEffect(() => {
    endReadingUnlessAt(here);
  }, [here]);
  // A new page, or the mode going off, says nothing yet: what was being said and a refusal's
  // words go (the speaker is stopped below).
  const phase = `${pathname}|${String(isOn)}`;
  const [seenPhase, setSeenPhase] = useState(phase);
  if (seenPhase !== phase) {
    setSeenPhase(phase);
    setCurrent(undefined);
    setFailed(undefined);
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
    speaker.stop();
  }, [phase, speaker]);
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
      ...(failed && { failed }),
      read: (sentence) => {
        speaker.stop();
        setCurrent(sentence);
        setFailed(undefined);
        speaker.speak(sentence, (outcome, detail) => {
          // However it ended, the icon stops. A refusal puts the server's words at that speaker,
          // and busy waits (a minute when the server did not say how long).
          setCurrent((now) => (now === sentence ? undefined : now));
          if (detail?.words !== undefined) setFailed({ says: sentence, words: detail.words });
          if (outcome === 'busy')
            setPausedMs(
              detail?.waitSeconds === undefined ? BUSY_WAIT_MS : detail.waitSeconds * 1000,
            );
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
            setReadingOn(true, here);
          },
        }
      : undefined,
  };
}
