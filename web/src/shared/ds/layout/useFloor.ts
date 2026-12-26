import { useLayoutEffect, useRef } from 'react';
import type { RefObject } from 'react';
import { measureInSteps } from './measureQueue';

/**
The least rows a list shows: where the tile grows to hold them, and where
something fixes the tile's height (all when there are fewer).
*/
export interface Least {
  growing: number;
  fixed: number;
}

/**
A list in a tile (FitList): three rows where the tile grows, one where it is fixed.
*/
const LIST_LEAST: Least = { growing: 3, fixed: 1 };

/**
How much more the list asks for to learn whether its tile grows.
*/
const TRY = 10_000;

const pixels = (value: string) => Number(value.replace('px', '')) || 0;

/**
Whether the tile grows with what is in it: the list asks for far more room
than it has and is given all of it. A row that stretches only so far (a
fitted board) does not count. Tried and put back in one layout pass, so
nothing is drawn.
*/
function isGrowing(list: HTMLElement, room: number): boolean {
  const holder = list.closest('[data-tile]') ?? list.parentElement ?? list;
  const before = holder.getBoundingClientRect().height;
  list.style.setProperty('min-height', `${String(room + TRY)}px`);
  const after = holder.getBoundingClientRect().height;
  list.style.removeProperty('min-height');
  return after - before >= TRY - 1;
}

/**
What one list read for its floor, and what it decided.
*/
interface Look {
  holder: Element;
  room: number;
  before: number;
  tops: number[];
  top: number;
  rowGap: number;
  tile: number;
  inside: number | null;
  probe: HTMLElement;
  finger: number;
  isGrowthSeen: boolean;
}

/**
Keeps the height of the list's first rows, measured while every row is
drawn, so it never shows fewer than its least: in a tile that grows, the
tile grows to hold `least.growing`. Where something fixes the tile's height the floor
is one row and its line, and none when the room cannot hold them: then the
list shows no row and the layout report says so. Set on the two boxes the
list owns, after each draw. Every list drawn in one commit is measured
together (`measureInSteps`), so the page is laid out a few times, not once
for each list.
*/
export function useFloor(
  reference: RefObject<HTMLElement | null>,
  isAllDrawn: boolean,
  signature: string,
  least: Least = LIST_LEAST,
) {
  const floor = useRef({ signature: '', rows: 0, line: 0 });
  useLayoutEffect(() => {
    const box = reference.current;
    const list = box?.parentElement;
    if (!box || !list) return;
    const apply = () => {
      const { rows, line } =
        floor.current.signature === signature ? floor.current : { rows: 0, line: 0 };
      if (rows > 0) {
        box.style.setProperty('min-height', `${String(rows)}px`);
        list.style.setProperty('min-height', `${String(rows + line)}px`);
      } else {
        box.style.removeProperty('min-height');
        list.style.removeProperty('min-height');
      }
    };
    if (!isAllDrawn) {
      apply();
      return;
    }
    let isStopped = false;
    const isLive = () => !isStopped && box.isConnected && list.isConnected;
    let look: Look | undefined;
    measureInSteps(
      // Write: the floors come off, so the rows are read as they are.
      () => {
        if (!isLive()) return;
        box.style.removeProperty('min-height');
        list.style.removeProperty('min-height');
      },
      // Read what is needed before anything is tried.
      () => {
        if (!isLive()) return;
        const holder = list.closest('[data-tile]') ?? list.parentElement ?? list;
        const page = list.closest<HTMLElement>('[data-board]');
        const tile = list.closest('[data-tile]');
        const room = list.getBoundingClientRect().height;
        const style = page ? getComputedStyle(page) : null;
        look = {
          holder,
          room,
          before: holder.getBoundingClientRect().height,
          tops: [...box.children].map((row) => row.getBoundingClientRect().bottom),
          top: box.getBoundingClientRect().top,
          rowGap: pixels(getComputedStyle(list).rowGap),
          tile: tile ? tile.getBoundingClientRect().height : 0,
          inside:
            page && tile && style
              ? page.clientHeight - pixels(style.paddingTop) - pixels(style.paddingBottom)
              : null,
          probe: document.createElement('div'),
          finger: 0,
          isGrowthSeen: false,
        };
      },
      // Write: ask for far more room, and put a finger-high probe in.
      () => {
        if (!look) return;
        look.probe.style.setProperty('height', 'var(--wall-touch)');
        look.probe.style.setProperty('flex', 'none');
        list.style.setProperty('min-height', `${String(look.room + TRY)}px`);
        list.append(look.probe);
      },
      // Read what the asking did.
      () => {
        if (!look) return;
        look.finger = look.probe.getBoundingClientRect().height;
        look.isGrowthSeen = look.holder.getBoundingClientRect().height - look.before >= TRY - 1;
      },
      // Write: put it back.
      () => {
        if (!look) return;
        list.style.removeProperty('min-height');
        look.probe.remove();
      },
      // A tile that grew may have been stretched by a neighbor asking in the
      // same row, so those are asked again, one by one. Then the floors are set.
      () => {
        if (!look) return;
        const { room, tops, top, rowGap, tile, inside } = look;
        const canGrow = look.isGrowthSeen && isGrowing(list, room);
        const last = tops.slice(0, canGrow ? least.growing : least.fixed).at(-1);
        const rows = last === undefined ? 0 : last - top;
        // Cards side by side: a row of the floor can hold more than one.
        const within = tops.filter((bottom) => bottom - top <= rows + 1);
        // Room for the line is kept whenever the floor cannot hold every row,
        // so the line never has to take a row back.
        const line = within.length < tops.length ? rowGap + look.finger : 0;
        // A growing tile on a fitted board (data-grows) takes more rows for
        // what it holds: the floor is what it asks for, so it is kept, where
        // the tile can grow to hold it (no tile is taller than a page).
        const isAsked =
          list.closest('[data-grows]') !== null &&
          (inside === null || tile - room + (rows + line) <= inside + 1);
        const isRoomy = canGrow || isAsked || rows + line <= room + 1;
        floor.current = isRoomy ? { signature, rows, line } : { signature, rows: 0, line: 0 };
        apply();
      },
    );
    return () => {
      isStopped = true;
    };
  }, [reference, isAllDrawn, signature, least.growing, least.fixed]);
}
