import { useLayoutEffect, useRef } from 'react';
import type { RefObject } from 'react';
import { measureInSteps, readOnce } from './measureQueue';

/**
The least rows a list shows: where the tile grows to hold them, and where
something fixes the tile's height (all when there are fewer).
*/
interface Least {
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
The height of a fitted board's page inside its padding, where the list is: the
room the board has under what the screen takes (such as the leave bands). It
is the same whatever the list inside draws. Null when the list is not on a
fitted board.
*/
export function pageRoom(list: Element): number | null {
  const page = list.closest<HTMLElement>('[data-board]');
  if (!page) return null;
  const style = getComputedStyle(page);
  return page.clientHeight - pixels(style.paddingTop) - pixels(style.paddingBottom);
}

/**
The height of the rows on the tile's own page besides the ones the tile is on
(and the gap to them): what a tile that takes more rows must leave on that
page. A page runs from the last paging mark (`data-rest`) at or above the
tile's top to the next one; a board that does not page is one page. Tiles
marked off and the marks themselves are not counted.
*/
function restOfBoard(tile: Element | null): number {
  const grid = tile?.parentElement;
  if (!tile || !grid) return 0;
  // Every list on the board asks in the same step, so the grid is read once.
  const { marks, boxes, rowGap } = readOnce(grid, () => ({
    marks: [...grid.querySelectorAll(':scope > [data-rest]')].map(
      (mark) => mark.getBoundingClientRect().top,
    ),
    boxes: new Map(
      [...grid.children]
        .filter((child) => !child.matches('[data-off], [data-rest]'))
        .map((child) => [child, child.getBoundingClientRect()]),
    ),
    rowGap: pixels(getComputedStyle(grid).rowGap),
  }));
  const tileBox = boxes.get(tile) ?? tile.getBoundingClientRect();
  const start = Math.max(-Infinity, ...marks.filter((top) => top <= tileBox.top + 1));
  const end = Math.min(Infinity, ...marks.filter((top) => top > tileBox.top + 1));
  const near = [...boxes]
    .filter(
      ([child, box]) =>
        child !== tile && box.height > 0 && box.top >= start - 1 && box.top < end - 1,
    )
    .map(([, box]) => box);
  const tops = [tileBox.top, ...near.map((box) => box.top)];
  const bottoms = [tileBox.bottom, ...near.map((box) => box.bottom)];
  const rest = Math.max(...bottoms) - Math.min(...tops) - tileBox.height;
  return rest > 1 ? rest + rowGap : 0;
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
  /**
  The height the board's other rows take under or over this tile's rows, with the gap to them.
  */
  rest: number;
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
        const tile = list.closest('[data-tile]');
        const room = list.getBoundingClientRect().height;
        const inside = tile ? pageRoom(list) : null;
        look = {
          holder,
          room,
          before: holder.getBoundingClientRect().height,
          tops: [...box.children].map((row) => row.getBoundingClientRect().bottom),
          top: box.getBoundingClientRect().top,
          rowGap: pixels(getComputedStyle(list).rowGap),
          tile: tile ? tile.getBoundingClientRect().height : 0,
          inside,
          rest: restOfBoard(tile),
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
      // Nothing to read here: the labels' last read (Tile), so the floors
      // below are set after every label copy is read and put away.
      () => undefined,
      // A tile that grew may have been stretched by a neighbor asking in the
      // same row, so those are asked again, one by one. Then the floors are set.
      () => {
        if (!look) return;
        const { room, tops, top, rowGap, tile, inside, rest, finger } = look;
        const canGrow = look.isGrowthSeen && isGrowing(list, room);
        // The floor of the first `count` rows: its height, and the room kept for the line.
        const floorOf = (count: number) => {
          const last = tops.slice(0, count).at(-1);
          const rows = last === undefined ? 0 : last - top;
          // Cards side by side: a row of the floor can hold more than one.
          const within = tops.filter((bottom) => bottom - top <= rows + 1);
          // Room for the line is kept whenever the floor cannot hold every row,
          // so the line never has to take a row back.
          const line = within.length < tops.length ? rowGap + finger : 0;
          return { signature, rows, line };
        };
        // A growing tile on a fitted board (data-grows) takes more rows for
        // what it asks for: the floor is kept where the tile can grow to hold
        // it and the rest of its page still fits (no tile is taller than a
        // page, and none pushes another tile off the page).
        const isFitted = list.closest('[data-grows]') !== null;
        const isHeld = (floor: { rows: number; line: number }, more: number) =>
          inside === null || tile - room + (floor.rows + floor.line) + more <= inside + 1;
        const asked = floorOf(canGrow ? least.growing : least.fixed);
        const fixed = floorOf(least.fixed);
        const isRoomy = (floor: { rows: number; line: number }) =>
          canGrow || floor.rows + floor.line <= room + 1;
        // The first that fits: what is asked, with every other row of the
        // page; else one row and its line there; else one row with the tile
        // alone on the page. Never an empty tile.
        const chosen = [
          ...(isFitted
            ? [
                ...[asked, fixed].filter((floor) => isHeld(floor, rest)),
                ...[fixed].filter((floor) => isHeld(floor, 0)),
              ]
            : []),
          ...[asked, fixed].filter((floor) => isRoomy(floor)),
        ][0];
        floor.current = chosen ?? { signature, rows: 0, line: 0 };
        apply();
      },
    );
    return () => {
      isStopped = true;
    };
  }, [reference, isAllDrawn, signature, least.growing, least.fixed]);
}
