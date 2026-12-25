import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useEffectEvent, useState } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { useIdle, useIdleSeconds } from '../useIdle';
import { useSession } from '../useSession';
import { useIsPhone } from '../useIsPhone';
import { leaveOnTouch, useIsLeaving } from '../leaving';
import { IdleScreen } from './IdleScreen';
import { setCovered, setIdle, useIsIdle } from './idleState';
import { motion } from './motion';
import { useIdleAlbum } from './useIdleAlbum';
import { useWakeLock } from './useWakeLock';

/**
The wall when nobody is using it. Mounted by each shell: `Screen` on the
wall's pages and `ParentPlace` in Admin, so every page of a screen idles. After the
screen's idle seconds (the same wait that forgets who is here) it draws the
photo collage over everything. The first touch or key only wakes it: a
screen enrolled as a wall opens Today, a browser the screen it was on, and
the touch is not also given to whatever is under it: the collage lifts away over a fifth of a
second while the wall under it already takes touches. It comes on only once
its first pictures are ready (or the wait for them runs out): until then it
is unseen and a touch or key is the wall's as usual, and ends the idle. A
phone never shows it.
*/
export function IdleHost() {
  const session = useSession().data;
  const isPhone = useIsPhone();
  const isIdle = useIsIdle();
  const seconds = useIdleSeconds();
  const waits = !isPhone && session?.authenticated === true ? seconds : 0;
  // Not idle where there is no idle screen (a phone): widening the window again
  // does not bring the wall back at once.
  useEffect(() => {
    if (waits === 0) setIdle(false);
  }, [waits]);
  useIdle(waits, () => {
    setIdle(true);
  });
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const client = useQueryClient();
  // A sign-out the server has not confirmed: on a wall the photos come up at
  // once, and a touch asks for the sign-out again before the wall wakes.
  const isHeld = useIsLeaving() && session?.deviceKind === 'wall';
  // The server answered a touch and still has the parent signed in: the photos
  // stay, and say why.
  const [isSigningOut, setIsSigningOut] = useState(false);
  const wakeNow = () => {
    setIsSigningOut(false);
    setIdle(false);
    // Straight to Today, and not at all when it is there: by way of "/" the
    // whole wall came down and was drawn again, and the page showed white
    // in between.
    if (pathname !== '/today' && session?.deviceKind === 'wall') void navigate('/today');
  };
  // A wall wakes on Today, whatever it was on; a browser goes back to where it
  // was. The touch or key that wakes it does nothing else. While a sign-out
  // is on its way the touch tries it first: through (or nobody signed in),
  // the wall wakes; the server away, it wakes to a wall that can read nothing;
  // the server still holding the parent, the photos stay.
  const wake = () => {
    if (!isHeld) {
      wakeNow();
      return;
    }
    void (async () => {
      const outcome = await leaveOnTouch(client);
      if (outcome === 'refused') setIsSigningOut(true);
      else wakeNow();
    })();
  };

  const isShown = isIdle && waits > 0;
  if (!isShown && isSigningOut) setIsSigningOut(false);
  const album = useIdleAlbum(isShown);
  // Whether the idle screen has come on yet, or still waits unseen for its
  // pictures.
  const [isRevealed, setIsRevealed] = useState(false);
  if (!isShown && isRevealed) setIsRevealed(false);
  // A wall wakes on Today: it goes there once the photos cover the screen, so the page
  // under them is Today, drawn and ready, when they lift, and it never changes under a
  // screen that still shows the wall.
  const isWall = session?.deviceKind === 'wall';
  // What has to wait for the photos (a sign-out) hears when they cover the screen.
  useEffect(() => {
    setCovered(isShown && isRevealed);
    return () => {
      setCovered(false);
    };
  }, [isShown, isRevealed]);
  useEffect(() => {
    if (isShown && isRevealed && isWall && pathname !== '/today') void navigate('/today');
  }, [isShown, isRevealed, isWall, pathname, navigate]);
  // The collage that is lifting away after a wake, drawn for its last moment.
  const [isLeaving, setIsLeaving] = useState(false);
  const [wasShown, setWasShown] = useState(isShown);
  if (wasShown !== isShown) {
    setWasShown(isShown);
    // Nothing lifts away when nothing was seen.
    setIsLeaving(!isShown && isRevealed);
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
  // Waiting unseen: a touch or key does what it always does on the wall, and
  // the wall is no longer idle.
  useEffect(() => {
    if (!isShown || isRevealed || isHeld) return;
    const stop = () => {
      setIdle(false);
    };
    document.addEventListener('pointerdown', stop, { capture: true, passive: true });
    document.addEventListener('keydown', stop, { capture: true, passive: true });
    return () => {
      document.removeEventListener('pointerdown', stop, { capture: true });
      document.removeEventListener('keydown', stop, { capture: true });
    };
  }, [isShown, isRevealed, isHeld]);
  const wakeOnKey = useEffectEvent(wake);
  useEffect(() => {
    if (!isShown || !isRevealed) return;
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
  }, [isShown, isRevealed]);

  if (!isShown && !isLeaving) return null;
  return (
    <IdleScreen
      album={album}
      isLeaving={!isShown}
      isHeld={isHeld}
      {...(isSigningOut && { notice: 'Signing out. One moment.' })}
      onReveal={() => {
        // Nothing else moves here: a wall in Admin goes to Today when its
        // parent is signed out (ParentPlace), and any wall wakes on Today.
        setIsRevealed(true);
      }}
      canConnect={session?.canAdmin === true}
      onWake={wake}
      onConnect={() => {
        void navigate('/admin/integrations');
      }}
    />
  );
}
