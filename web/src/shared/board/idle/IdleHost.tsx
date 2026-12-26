import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useEffectEvent, useState } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { useIsFirstLoad } from '@/lib/useIsFirstLoad';
import { isLeaving as isSigningOutNow } from '@/lib/leaving';
import { useIdle, useIdleSeconds } from '../useIdle';
import { useSession } from '../useSession';
import { useIsPhone } from '../useIsPhone';
import { leaveOnTouch, useIsLeaving } from '../leaving';
import { isSettlingNow, useIsSettling } from '../settling';
import { slots } from './collage';
import { IdleScreen } from './IdleScreen';
import type { IdleAlbum } from './IdleScreen';
import { setCovered, setIdle, useIsIdle } from './idleState';
import { motion } from './motion';
import { useIdleAlbum } from './useIdleAlbum';
import { useWakeLock } from './useWakeLock';

/**
The most a woken wall keeps its photos up for what is under them to be ready.
*/
const WAKE_WAITS_MS = 4000;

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
  // The wall was touched: the photos lift once nothing is being signed out or fetched under
  // them (a sign-out drops the page, and the next reader's answers take a moment), or at the
  // latest after WAKE_WAITS_MS, so a page that never settles does not keep them up.
  const [isWoken, setIsWoken] = useState<'no' | 'calm' | 'now'>('no');
  const isSignOutOn = useIsLeaving();
  const isSettling = useIsSettling();
  // A page whose first answers are still on their way: lifting the photos now shows empty tiles.
  const isLoading = useIsFirstLoad();
  // The server answered a touch and still has the parent signed in: the photos
  // stay, and say why.
  const [isSigningOut, setIsSigningOut] = useState(false);
  // A wall that was woken off Today is on its way there: the photos wait until Today is the page
  // (a lazy page may take a while to arrive), not lift over the page it left.
  const [isToToday, setIsToToday] = useState(false);
  const wakeNow = (isGivenUp = false) => {
    setIsSigningOut(false);
    setIsToToday(pathname !== '/today' && session?.deviceKind === 'wall');
    // The photos lift only when what is under them is ready (see below).
    setIsWoken(isGivenUp ? 'now' : 'calm');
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
      else wakeNow(outcome === 'away');
    })();
  };

  const isShown = isIdle && waits > 0;
  if (!isShown && isWoken !== 'no') setIsWoken('no');
  if (!isShown && isToToday) setIsToToday(false);
  useEffect(() => {
    if (isWoken === 'no') return;
    // One turn later, after the touch has been heard by everything that reads it (a sign-out
    // that is due starts, and a sign-in settling begins), then whenever it changes.
    const check = () => {
      // 'now' is a touch that found the server away: nothing under the photos is coming.
      if (
        isWoken === 'now' ||
        (!isLoading &&
          (!isToToday || pathname === '/today') &&
          !isSigningOutNow() &&
          !isSettlingNow(client))
      ) {
        setIdle(false);
      }
    };
    const first = setTimeout(check, 0);
    const limit = setTimeout(() => {
      setIdle(false);
    }, WAKE_WAITS_MS);
    return () => {
      clearTimeout(first);
      clearTimeout(limit);
    };
    // isSignOutOn and isSettling: told a turn after they change, they run it again.
  }, [isWoken, isSignOutOn, isSettling, isLoading, isToToday, pathname, client]);
  if (!isShown && isSigningOut) setIsSigningOut(false);
  // A wall draws nothing from a signed-in person's answer: the clock, until the wall's own album
  // (asked for once nobody is signed in) has come. Once the screen is up it stays the clock, never
  // blank, while that album is on its way.
  const isHeldBack =
    session?.deviceKind === 'wall' && (session.personId !== undefined || isSignOutOn);
  const asked = useIdleAlbum(isShown, isHeldBack);
  // Whether the idle screen has come on yet, or still waits unseen for its
  // pictures.
  const [isRevealed, setIsRevealed] = useState(false);
  if (!isShown && isRevealed) setIsRevealed(false);
  // A person was signed in when the idle screen came due and the session now says nobody (their
  // sign-in ran out as the wall went idle): the page under would show signed out and empty
  // until the clock is ready, so the dark ground goes up at once and the clock comes in on it.
  const isPerson = session?.personId !== undefined;
  const [wasPerson, setWasPerson] = useState(false);
  if (!isShown && wasPerson) setWasPerson(false);
  if (isShown && isPerson && !wasPerson) setWasPerson(true);
  const isGroundUp = isShown && !isRevealed && wasPerson && !isPerson;
  const album: IdleAlbum = isRevealed && asked.kind === 'loading' ? { kind: 'clock' } : asked;
  // A wall wakes on Today: it goes there once the photos cover the screen, so the page
  // under them is Today, drawn and ready, when they lift, and it never changes under a
  // screen that still shows the wall.
  const isWall = session?.deviceKind === 'wall';
  // What has to wait for the photos (a sign-out) hears when they cover the screen.
  useEffect(() => {
    if (!isShown || !isRevealed) return;
    // Told after the screen has been painted (two frames), so what the cover hides is hidden by then:
    // on a slow screen the sign-out would otherwise start before the clock is seen.
    let second = 0;
    const first = requestAnimationFrame(() => {
      second = requestAnimationFrame(() => {
        setCovered(true);
      });
    });
    return () => {
      cancelAnimationFrame(first);
      cancelAnimationFrame(second);
      setCovered(false);
    };
  }, [isShown, isRevealed]);
  const isPhotos = asked.kind === 'photos';
  useEffect(() => {
    if (!isShown || !isRevealed || !isWall || pathname === '/today') return;
    // Only once the photos cover the screen: they deal in one after another from the reveal, and
    // until the last has landed the page under them is seen, and the jump to Today with it.
    if (!isPhotos) {
      void navigate('/today');
      return;
    }
    const timer = setTimeout(
      () => {
        void navigate('/today');
      },
      slots.length * motion.dealStaggerMs + motion.dealMs,
    );
    return () => {
      clearTimeout(timer);
    };
  }, [isShown, isRevealed, isPhotos, isWall, pathname, navigate]);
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
  // the wall is no longer idle. Not under the dark ground: that takes the press itself (its wake
  // button, on the click) and the keys, as a screen that shows does.
  useEffect(() => {
    if (!isShown || isRevealed || isHeld || isGroundUp) return;
    const stop = () => {
      setIsWoken('calm');
    };
    document.addEventListener('pointerdown', stop, { capture: true, passive: true });
    document.addEventListener('keydown', stop, { capture: true, passive: true });
    return () => {
      document.removeEventListener('pointerdown', stop, { capture: true });
      document.removeEventListener('keydown', stop, { capture: true });
    };
  }, [isShown, isRevealed, isHeld, isGroundUp]);
  const wakeOnKey = useEffectEvent(wake);
  useEffect(() => {
    if (!isShown || !(isRevealed || isGroundUp)) return;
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
  }, [isShown, isRevealed, isGroundUp]);

  if (!isShown && !isLeaving) return null;
  return (
    <IdleScreen
      album={album}
      isLeaving={!isShown}
      isHeld={isHeld}
      isGroundUp={isGroundUp}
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
