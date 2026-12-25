import { use, useLayoutEffect, useState, useSyncExternalStore } from 'react';
import { ThemedMantine } from '@/shared/ds';
import { StayContext } from '../useIdle';
import { useWallPreset } from '../useThemes';
import { IdleHost } from './IdleHost';
import { useIsIdle } from './idleState';

type Stay = 'long' | 'parent' | undefined;

/**
The pages that idle and how long each keeps whoever is here, newest last. Every
page draws its own shell, and a route change throws one away and draws the next
in the same commit: the list is never empty between them, so the idle screen,
which is drawn once above the routes, is never torn down by a page change, and
waits as long as the page it is over says.
*/
const seats: { stay: Stay }[] = [];
const listeners = new Set<() => void>();

function change() {
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
What the page on top says: 'none' when no page idles.
*/
function topStay(): Stay | 'none' {
  const top = seats.at(-1);
  return top === undefined ? 'none' : (top.stay ?? undefined);
}

/**
A page that idles says so: a shell draws this where it used to draw the idle
screen. It draws nothing itself; `IdleRoot` does, once, above the routes.
*/
export function IdleSeat() {
  const stay = use(StayContext);
  useLayoutEffect(() => {
    const seat = { stay };
    seats.push(seat);
    change();
    return () => {
      seats.splice(seats.indexOf(seat), 1);
      change();
    };
  }, [stay]);
  return null;
}

/**
The idle screen, drawn once above the routes while any page has a seat. A wall
that goes idle on one page and moves to Today under its photos keeps the same
photos, the same deal and the same fade: it is one screen, not one per page.
*/
export function IdleRoot() {
  const seated = useSyncExternalStore(subscribe, topStay, () => 'none' as const);
  const isIdle = useIsIdle();
  // The last page's word, for the moment no page is seated (a sign-out drops the page the screen
  // was on, and the next is not drawn yet): the photos stay up over that gap, never a blank.
  const [last, setLast] = useState<Stay | 'none'>('none');
  if (seated !== 'none' && seated !== last) setLast(seated);
  const stay = seated === 'none' && isIdle ? last : seated;
  const preset = useWallPreset();
  if (stay === 'none') return null;
  return (
    <ThemedMantine surface={preset}>
      <StayContext value={stay}>
        <IdleHost />
      </StayContext>
    </ThemedMantine>
  );
}
