import { use, useEffect, useEffectEvent, useState } from 'react';
import { useNavigate } from 'react-router';
import { StayContext, useIdle } from '../useIdle';
import { useSession } from '../useSession';
import { useIsPhone } from '../useIsPhone';
import { IdleScreen } from './IdleScreen';
import { motion } from './motion';
import { useIdleAlbum } from './useIdleAlbum';
import { useWakeLock } from './useWakeLock';

/**
The wall when nobody is using it. Mounted once by `Screen`. After the
screen's idle seconds (the same wait that forgets who is here) it draws the
photo collage over everything. The first touch or key only wakes it: a
screen enrolled as a wall opens Today, a browser the screen it was on, and
the touch is not also given to whatever is under it: the collage lifts away over a fifth of a
second while the wall under it already takes touches. A phone never shows
it.
*/
export function IdleHost() {
  const session = useSession().data;
  const stay = use(StayContext);
  const isPhone = useIsPhone();
  const [isIdle, setIsIdle] = useState(false);
  const seconds = stay === 'long' ? session?.pinIdleSeconds : session?.idleSeconds;
  const waits = !isPhone && session?.authenticated === true ? (seconds ?? 0) : 0;
  // Not idle where there is no idle screen (a phone): widening the window again
  // does not bring the wall back at once.
  if (waits === 0 && isIdle) setIsIdle(false);
  useIdle(waits, () => {
    setIsIdle(true);
  });
  const navigate = useNavigate();
  // A wall wakes on Today, whatever it was on; a browser goes back to where it
  // was. The touch or key that wakes it does nothing else.
  const wake = () => {
    setIsIdle(false);
    if (session?.deviceKind === 'wall') void navigate('/');
  };

  const isShown = isIdle && waits > 0;
  const album = useIdleAlbum(isShown);
  // The collage that is lifting away after a wake, drawn for its last moment.
  const [isLeaving, setIsLeaving] = useState(false);
  const [wasShown, setWasShown] = useState(isShown);
  if (wasShown !== isShown) {
    setWasShown(isShown);
    setIsLeaving(!isShown);
  }
  useEffect(() => {
    if (!isLeaving) return;
    const timer = setTimeout(() => {
      setIsLeaving(false);
    }, motion.wakeMs);
    return () => {
      clearTimeout(timer);
    };
  }, [isLeaving]);
  useWakeLock(isShown);
  const wakeOnKey = useEffectEvent(wake);
  useEffect(() => {
    if (!isShown) return;
    const onKey = (event: KeyboardEvent) => {
      event.preventDefault();
      event.stopPropagation();
      // Space and Enter press their button when the key comes up: that is
      // the wake's too, and does not reach what is under the wall.
      document.addEventListener('keyup', swallow, { capture: true, once: true });
      wakeOnKey();
    };
    const swallow = (event: KeyboardEvent) => {
      event.preventDefault();
      event.stopPropagation();
    };
    document.addEventListener('keydown', onKey, { capture: true });
    return () => {
      document.removeEventListener('keydown', onKey, { capture: true });
    };
  }, [isShown]);

  if (!isShown && !isLeaving) return null;
  return (
    <IdleScreen
      album={album}
      isLeaving={!isShown}
      canConnect={session?.canAdmin === true}
      onWake={wake}
      onConnect={() => {
        void navigate('/admin/integrations');
      }}
    />
  );
}
