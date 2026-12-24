import { useLayoutEffect, useRef, useState } from 'react';
import type { RefObject } from 'react';
import { PageDots } from '@/shared/ds';
import { useIsIdle } from './idle/idleState';

/**
How long one turn of the wheel or one swipe of a trackpad moves one page:
the events of the same turn that come after are let go.
*/
const TURN_MS = 450;

/**
A length in pixels, as a style gives it.
*/
function lengthOf(value: string): number {
  return Number(value.replace(/px$/, '')) || 0;
}

/**
The page lines of a board's room, from page 1.
*/
function linesOf(room: HTMLElement): HTMLElement[] {
  return [...room.querySelectorAll<HTMLElement>(':scope [data-rest]')];
}

/**
Where the room's rows start on screen, under its padding.
*/
function topOf(room: HTMLElement): number {
  return room.getBoundingClientRect().top + lengthOf(getComputedStyle(room).paddingTop);
}

/**
The dots at the right edge of a board that is pages of whole rows. A dot,
the wheel, a swipe, or Page Up and Page Down on the dots move one page, and
the board always comes to rest on a page. It goes back to page 1 when the
wall goes idle, and a page left and opened again starts on page 1.
*/
export function BoardPages({
  room,
  count,
}: {
  room: RefObject<HTMLDivElement | null>;
  count: number;
}) {
  const [at, setAt] = useState(0);
  const now = useRef(0);
  const turned = useRef(-Infinity);
  const isIdle = useIsIdle();
  const go = (page: number, isSmooth = true) => {
    const box = room.current;
    const line = box ? linesOf(box)[page] : undefined;
    if (!box || !line) return;
    now.current = page;
    setAt(page);
    box.scrollTo({
      top: box.scrollTop + line.getBoundingClientRect().top - topOf(box),
      behavior: isSmooth ? 'smooth' : 'auto',
    });
  };
  useLayoutEffect(() => {
    const box = room.current;
    if (!box) return undefined;
    // The page showing: the last line at or above the top of the room.
    const read = () => {
      const top = topOf(box);
      const page = Math.max(
        0,
        linesOf(box).findLastIndex((line) => line.getBoundingClientRect().top <= top + 4),
      );
      now.current = page;
      setAt(page);
    };
    // One turn of the wheel is one page; the board does not slide between them.
    const wheel = (event: WheelEvent) => {
      if (box.dataset['arranging'] !== undefined || Math.abs(event.deltaY) < 4) return;
      event.preventDefault();
      const at = performance.now();
      if (at - turned.current < TURN_MS) return;
      turned.current = at;
      const lines = linesOf(box);
      const page = Math.min(lines.length - 1, Math.max(0, now.current + Math.sign(event.deltaY)));
      const line = lines[page];
      if (!line || page === now.current) return;
      now.current = page;
      setAt(page);
      box.scrollTo({
        top: box.scrollTop + line.getBoundingClientRect().top - topOf(box),
        behavior: 'smooth',
      });
    };
    read();
    box.addEventListener('scroll', read, { passive: true });
    box.addEventListener('wheel', wheel, { passive: false });
    return () => {
      box.removeEventListener('scroll', read);
      box.removeEventListener('wheel', wheel);
    };
  }, [room, count]);
  useLayoutEffect(() => {
    if (isIdle) room.current?.scrollTo({ top: 0 });
  }, [isIdle, room]);
  return (
    <PageDots
      count={count}
      at={Math.min(at, count - 1)}
      onGo={(page) => {
        go(page);
      }}
    />
  );
}
