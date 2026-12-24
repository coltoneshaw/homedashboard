import { useLayoutEffect, useRef } from 'react';
import type { RefObject } from 'react';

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
Whether the tile a list is in can grow to give it `asked` pixels: the tile,
with the list that tall, fits the board's page (the room, inside its edge).
Off a board there is no page to fit.
*/
function canHold(list: HTMLElement, asked: number, room: number): boolean {
  const page = list.closest<HTMLElement>('[data-board]');
  const tile = list.closest('[data-tile]');
  if (!page || !tile) return true;
  const style = getComputedStyle(page);
  const inside = page.clientHeight - pixels(style.paddingTop) - pixels(style.paddingBottom);
  const rest = tile.getBoundingClientRect().height - room;
  return rest + asked <= inside + 1;
}

/**
How tall the "+N more" line is: a finger.
*/
function lineHeight(list: HTMLElement): number {
  const probe = document.createElement('div');
  probe.style.setProperty('height', 'var(--wall-touch)');
  probe.style.setProperty('flex', 'none');
  list.append(probe);
  const height = probe.getBoundingClientRect().height;
  probe.remove();
  return height;
}

/**
Keeps the height of the list's first rows, measured while every row is
drawn, so it never shows fewer than its least: in a tile that grows, the
tile grows to hold `least.growing`. Where something fixes the tile's height the floor
is one row and its line, and none when the room cannot hold them: then the
list shows no row and the layout report says so. Set on the two boxes the
list owns, after each draw.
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
    if (isAllDrawn) {
      box.style.removeProperty('min-height');
      list.style.removeProperty('min-height');
      const room = list.getBoundingClientRect().height;
      const canGrow = isGrowing(list, room);
      const drawn = [...box.children];
      const top = box.getBoundingClientRect().top;
      const last = drawn.slice(0, canGrow ? least.growing : least.fixed).at(-1);
      const rows = last ? last.getBoundingClientRect().bottom - top : 0;
      // Cards side by side: a row of the floor can hold more than one.
      const within = drawn.filter((row) => row.getBoundingClientRect().bottom - top <= rows + 1);
      // Room for the line is kept whenever the floor cannot hold every row,
      // so the line never has to take a row back.
      const line =
        within.length < drawn.length ? pixels(getComputedStyle(list).rowGap) + lineHeight(list) : 0;
      // A growing tile on a fitted board (data-grows) takes more rows for
      // what it holds: the floor is what it asks for, so it is kept, where
      // the tile can grow to hold it (no tile is taller than a page).
      const isAsked = list.closest('[data-grows]') !== null && canHold(list, rows + line, room);
      const isRoomy = canGrow || isAsked || rows + line <= room + 1;
      floor.current = isRoomy ? { signature, rows, line } : { signature, rows: 0, line: 0 };
    }
    const { rows, line } =
      floor.current.signature === signature ? floor.current : { rows: 0, line: 0 };
    if (rows > 0) {
      box.style.setProperty('min-height', `${String(rows)}px`);
      list.style.setProperty('min-height', `${String(rows + line)}px`);
    } else {
      box.style.removeProperty('min-height');
      list.style.removeProperty('min-height');
    }
  }, [reference, isAllDrawn, signature, least.growing, least.fixed]);
}
