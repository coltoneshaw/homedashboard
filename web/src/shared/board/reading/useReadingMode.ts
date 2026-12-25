import { useEffect, useState } from 'react';
import { useLocation, useSearchParams } from 'react-router';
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
  // The last tap that failed, with the server's words, shown at that speaker.
  const [failed, setFailed] = useState<{ says: string; words: string } | undefined>(undefined);
  // How long the server said to wait, in milliseconds, while the speakers are paused.
  const [pausedMs, setPausedMs] = useState<number | undefined>(undefined);
  const isPaused = pausedMs !== undefined;
  const { pathname } = useLocation();
  // Only for looking at both marks: ?mark=glyph. One of them stays.
  const [query] = useSearchParams();
  const mark = query.get('mark') === 'glyph' ? 'glyph' : 'words';
  const { openId } = useOpenSheet();
  const isIdle = useIsIdle();
  const reader = readerOf(useSession().data);

  const stopAll = () => {
    speaker.stop();
    setCurrent(undefined);
    setFailed(undefined);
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
      mark,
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
            setStartedAt(here);
            setIsOn(true);
          },
        }
      : undefined,
  };
}
